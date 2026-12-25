// Package oplog 记录操作日志：谁在什么时候做了什么、结果如何。
//
// admin-api 用 Middleware 把每一个会改动数据的请求收集成一条 Entry，交给 Recorder 在后台攒成一批，
// 再通过 Sink 发出去（实际由 system.rpc 落库）。整个过程是异步的：记日志出了问题只打一条错误日志，
// 不影响业务请求。
package oplog

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"
)

// Entry 是一条操作日志。
type Entry struct {
	Time time.Time
	// UserID 为 0 表示这次请求没有登录态，比如登录失败
	UserID   uint64
	Username string
	// Module 是模块编码（user、role、auth…），Name 是这个操作的中文名称，都由 Config.Describe 给出
	Module string
	Name   string
	Method string
	Path   string
	// Params 是脱敏后的请求参数（JSON 文本）。没有参数、或者不是 JSON 时为空
	Params string
	// HTTPStatus 是响应的 HTTP 状态码；Code 和 Message 是响应体里的业务码和提示，Code 为 0 表示成功
	HTTPStatus int
	Code       int
	Message    string
	ClientIP   string
	UserAgent  string
	Duration   time.Duration
}

type ctxKey struct{}

// WithEntry 把当前请求的日志条目放进 ctx。条目按指针传递，后面的中间件和处理函数可以直接往上面填字段。
func WithEntry(ctx context.Context, entry *Entry) context.Context {
	return context.WithValue(ctx, ctxKey{}, entry)
}

// FromContext 取当前请求的日志条目。没有装日志中间件时返回 nil，调用方要判空。
func FromContext(ctx context.Context) *Entry {
	entry, _ := ctx.Value(ctxKey{}).(*Entry)
	return entry
}

// 各个字段的长度上限，和表结构的列宽一致，按字符数计算
const (
	MaxUsernameLength  = 64
	MaxModuleLength    = 32
	MaxNameLength      = 64
	MaxMethodLength    = 16
	MaxPathLength      = 255
	MaxMessageLength   = 255
	MaxClientIPLength  = 64
	MaxUserAgentLength = 255
	// MaxParamsLength 是保存下来的请求参数的最大长度，按字节算（列类型是 text）
	MaxParamsLength = 4000
)

// Truncate 把字符串截到最多 max 个字符，超出的部分换成省略号。
// 按字符而不是按字节截，不会把一个汉字切成两半再存进库。
func Truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max-1]) + "…"
}

// truncateMark 加在被截断的参数末尾
const truncateMark = "…(已截断)"

// TruncateParams 把请求参数截到最多 max 个字节，在字符边界上截断。
func TruncateParams(s string, max int) string {
	if len(s) <= max {
		return s
	}
	room := max - len(truncateMark)
	end := 0
	for end < len(s) {
		_, size := utf8.DecodeRuneInString(s[end:])
		if size > room {
			break
		}
		end += size
		room -= size
	}
	return s[:end] + truncateMark
}

// placeholder 用来替换敏感字段的值
const placeholder = "***"

// sensitiveWords 是字段名里一旦出现就不记录原值的词：密码、令牌这类东西不能进日志
var sensitiveWords = []string{"password", "passwd", "secret", "token", "authorization", "credential"}

func isSensitive(key string) bool {
	key = strings.ToLower(key)
	for _, word := range sensitiveWords {
		if strings.Contains(key, word) {
			return true
		}
	}
	return false
}

// SanitizeJSON 把一段 JSON 里的敏感字段换成 ***，返回压缩后的文本。不是 JSON 对象或数组时返回空串。
func SanitizeJSON(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	// 保留数字的原始写法
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return ""
	}
	switch value.(type) {
	case map[string]any, []any:
	default:
		return ""
	}
	return marshalSanitized(value)
}

// marshalSanitized 脱敏后序列化成 JSON 文本，失败时返回空串。
func marshalSanitized(value any) string {
	encoded, err := json.Marshal(sanitize(value))
	if err != nil {
		return ""
	}
	return string(encoded)
}

// sanitize 递归处理 JSON 解析出来的值：敏感字段的值换成 ***，其余原样返回。
func sanitize(value any) any {
	switch value := value.(type) {
	case map[string]any:
		for key, item := range value {
			if isSensitive(key) {
				value[key] = placeholder
				continue
			}
			value[key] = sanitize(item)
		}
		return value
	case []any:
		for i := range value {
			value[i] = sanitize(value[i])
		}
		return value
	}
	return value
}
