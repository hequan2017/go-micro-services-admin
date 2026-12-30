package oplog

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const (
	// maxCaptureBody 是最多读多少字节的请求体来找参数。再大的（比如带长正文的文章）就不记参数了，
	// 读过的部分会接回请求体，不影响后面的处理
	maxCaptureBody = 64 << 10
	// maxCaptureResponse 是最多留存多少字节的响应体，业务码和提示从这里取
	maxCaptureResponse = 1024
)

// Middleware 记录每一个会改动数据的请求。
//
// 用 server.Use 注册成全局中间件：登录接口没有登录态，也要记下是哪个用户名在尝试。
// 这一条是谁做的，由 Auth 中间件和登录的处理函数填到条目上（见 FromContext），这里只收集请求本身的信息。
func Middleware(recorder *Recorder, cfg Config) rest.Middleware {
	cfg = cfg.withDefaults()
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !cfg.shouldRecord(r.Method, r.URL.Path) {
				next(w, r)
				return
			}

			started := time.Now()
			entry := &Entry{
				Time:      started,
				Method:    r.Method,
				Path:      r.URL.Path,
				ClientIP:  httpx.GetRemoteAddr(r),
				UserAgent: r.UserAgent(),
			}
			entry.Module, entry.Name = cfg.Describe(r.Method, r.URL.Path)
			entry.Params = captureParams(r)

			response := &responseCapture{ResponseWriter: w}
			next(response, r.WithContext(WithEntry(r.Context(), entry)))

			entry.Duration = time.Since(started)
			entry.HTTPStatus, entry.Code, entry.Message = response.result()

			// 下面几种请求不记。否则登录接口就成了一个不用登录也能往日志表里写数据的口子：
			//   - 没通过登录校验的（401），以及连用户名都没带的登录请求：它们不是任何一个用户的操作
			//   - 账号锁定之后的登录尝试（429，没有用户 ID）：锁定前的那几次失败已经记下了，后面被挡掉的每一次再来一行只会刷屏
			// 429 还有另一个来源：已登录用户的写操作和别的请求撞上了锁。那是一次没有做成的操作，要照常记下来
			anonymous := entry.UserID == 0 && entry.Username == ""
			lockedLogin := entry.UserID == 0 && entry.HTTPStatus == http.StatusTooManyRequests
			if anonymous || lockedLogin {
				return
			}
			recorder.Record(entry)
		}
	}
}

// captureParams 取出请求参数，敏感字段已经脱敏。JSON 请求体只读前 maxCaptureBody 字节，读出来的会接回去。
// 没有 JSON 请求体时退而取查询参数。
func captureParams(r *http.Request) string {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") && r.Body != nil && r.Body != http.NoBody {
		// 只读前面一段，剩下的还在原来的 Body 里，接回去之后对后面的处理没有影响
		head, err := io.ReadAll(io.LimitReader(r.Body, maxCaptureBody+1))
		r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(head), r.Body))
		if err != nil || len(head) > maxCaptureBody {
			return ""
		}
		return TruncateParams(SanitizeJSON(head), MaxParamsLength)
	}
	query := r.URL.Query()
	if len(query) == 0 {
		return ""
	}
	values := make(map[string]any, len(query))
	for key, items := range query {
		if len(items) == 1 {
			values[key] = items[0]
		} else {
			values[key] = items
		}
	}
	return TruncateParams(marshalSanitized(values), MaxParamsLength)
}

// responseCapture 记下响应的状态码和响应体开头的一段
type responseCapture struct {
	http.ResponseWriter
	status int
	head   []byte
}

func (c *responseCapture) WriteHeader(status int) {
	if c.status == 0 {
		c.status = status
	}
	c.ResponseWriter.WriteHeader(status)
}

func (c *responseCapture) Write(data []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	if room := maxCaptureResponse - len(c.head); room > 0 {
		c.head = append(c.head, data[:min(room, len(data))]...)
	}
	return c.ResponseWriter.Write(data)
}

// Flush 交给内层的 ResponseWriter，否则流式响应会卡住
func (c *responseCapture) Flush() {
	if flusher, ok := c.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap 让需要原始 ResponseWriter 的代码（比如劫持连接）能拿到它
func (c *responseCapture) Unwrap() http.ResponseWriter {
	return c.ResponseWriter
}

// codePattern 在响应体只留了开头、不是完整 JSON 时，用来捞出业务码
var codePattern = regexp.MustCompile(`"code":\s*(-?\d+)`)

// result 返回 HTTP 状态码、业务码和提示。业务码和提示取不到时按成功处理
func (c *responseCapture) result() (status, code int, message string) {
	status = c.status
	if status == 0 {
		status = http.StatusOK
	}
	var body struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if json.Unmarshal(c.head, &body) == nil {
		return status, body.Code, body.Msg
	}
	// 成功的响应可能很长（比如列表），只留了开头解析不了，这时业务码一定在最前面
	if match := codePattern.FindSubmatch(c.head); match != nil {
		code, _ = strconv.Atoi(string(match[1]))
	}
	return status, code, ""
}
