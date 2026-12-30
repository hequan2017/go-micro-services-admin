package oplog

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// serve 用日志中间件包住 handler，处理一个请求，等日志全部送达之后返回收到的条目。
func serve(t *testing.T, handler http.HandlerFunc, method, path string, body []byte, cfg Config) []*Entry {
	t.Helper()

	sink := &fakeSink{}
	recorder := newRecorder(sink, queueSize, 10*time.Millisecond, maxBatch)
	var request *http.Request
	if body != nil {
		request = httptest.NewRequest(method, path, bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
	} else {
		request = httptest.NewRequest(method, path, nil)
	}
	request.Header.Set("User-Agent", "unit-test-agent")

	Middleware(recorder, cfg)(handler).ServeHTTP(httptest.NewRecorder(), request)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := recorder.Close(ctx); err != nil {
		t.Fatalf("等待日志送达失败: %v", err)
	}
	return sink.all()
}

// asUser 模拟 Auth 中间件：请求到达处理函数之前，操作人已经填在日志条目上
func asUser(userID uint64, username string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if entry := FromContext(r.Context()); entry != nil {
			entry.UserID, entry.Username = userID, username
		}
		next(w, r)
	}
}

func okHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"id":1}}`))
}

func TestMiddlewareRecordsEntry(t *testing.T) {
	var received int
	handler := func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received = len(body)
		okHandler(w, r)
	}
	body := []byte(`{"username":"smoke","password":"Secret@2026","roleIds":[2],"nested":{"newPassword":"x"}}`)
	entries := serve(t, asUser(1, "admin", handler), http.MethodPost, "/api/v1/users", body, Config{})

	if len(entries) != 1 {
		t.Fatalf("收到 %d 条日志，想要 1 条", len(entries))
	}
	entry := entries[0]
	if entry.UserID != 1 || entry.Username != "admin" {
		t.Errorf("操作人 = %d / %q，想要 1 / admin", entry.UserID, entry.Username)
	}
	if entry.Module != "user" || entry.Name != "新增用户" {
		t.Errorf("模块和名称 = %q, %q，想要 user, 新增用户", entry.Module, entry.Name)
	}
	if entry.Method != http.MethodPost || entry.Path != "/api/v1/users" {
		t.Errorf("请求 = %s %s，想要 POST /api/v1/users", entry.Method, entry.Path)
	}
	for _, want := range []string{`"password":"***"`, `"newPassword":"***"`, `"username":"smoke"`, `"roleIds":[2]`} {
		if !strings.Contains(entry.Params, want) {
			t.Errorf("参数里缺少 %s：%s", want, entry.Params)
		}
	}
	if strings.Contains(entry.Params, "Secret@2026") {
		t.Errorf("明文密码进了日志：%s", entry.Params)
	}
	if entry.HTTPStatus != http.StatusOK || entry.Code != 0 || entry.Message != "ok" {
		t.Errorf("结果 = HTTP %d code %d msg %q，想要 200 0 ok", entry.HTTPStatus, entry.Code, entry.Message)
	}
	if entry.ClientIP == "" || entry.UserAgent != "unit-test-agent" {
		t.Errorf("客户端信息 = %q / %q", entry.ClientIP, entry.UserAgent)
	}
	if entry.Duration < 0 {
		t.Errorf("耗时是负数：%s", entry.Duration)
	}
	// 读参数不能影响后面的处理：处理函数拿到的请求体必须是完整的
	if received != len(body) {
		t.Errorf("处理函数读到的请求体是 %d 字节，想要 %d", received, len(body))
	}
}

func TestMiddlewareFillsOperator(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		// Auth 中间件和登录的处理函数就是这样填操作人的
		if entry := FromContext(r.Context()); entry != nil {
			entry.UserID, entry.Username = 7, "alice"
		}
		okHandler(w, r)
	}
	entries := serve(t, handler, http.MethodPut, "/api/v1/users/12", nil, Config{})
	if len(entries) != 1 || entries[0].UserID != 7 || entries[0].Username != "alice" {
		t.Fatalf("操作人没有被记下来：%+v", entries)
	}
	// 处理函数也能读到中间件填好的字段
	if entries[0].Name != "修改用户" {
		t.Errorf("名称 = %q，想要 修改用户", entries[0].Name)
	}
}

func TestMiddlewareRecordsFailure(t *testing.T) {
	handler := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":40300,"msg":"没有操作权限"}`))
	}
	entries := serve(t, asUser(7, "alice", handler), http.MethodDelete, "/api/v1/users/1", nil, Config{})
	if len(entries) != 1 {
		t.Fatalf("收到 %d 条日志，想要 1 条", len(entries))
	}
	entry := entries[0]
	if entry.HTTPStatus != http.StatusForbidden || entry.Code != 40300 || entry.Message != "没有操作权限" {
		t.Errorf("失败的结果 = HTTP %d code %d msg %q，想要 403 40300 没有操作权限",
			entry.HTTPStatus, entry.Code, entry.Message)
	}
	if entry.Name != "删除用户" {
		t.Errorf("名称 = %q，想要 删除用户", entry.Name)
	}
}

func TestMiddlewareParsesLongSuccessResponse(t *testing.T) {
	handler := func(w http.ResponseWriter, _ *http.Request) {
		// 成功的列表可能很长，中间件只留了响应体开头的一段
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"list":["` + strings.Repeat("x", 8192) + `"]}}`))
	}
	entries := serve(t, asUser(7, "alice", handler), http.MethodPut, "/api/v1/users/12", nil, Config{})
	if len(entries) != 1 || entries[0].Code != 0 || entries[0].HTTPStatus != http.StatusOK {
		t.Fatalf("长响应被当成了失败：%+v", entries)
	}
}

func TestMiddlewareSkipsUnauthorized(t *testing.T) {
	handler := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":40100,"msg":"未登录"}`))
	}
	if entries := serve(t, handler, http.MethodPost, "/api/v1/users", []byte(`{"a":1}`), Config{}); len(entries) != 0 {
		t.Errorf("没通过登录校验的请求记了 %d 条日志，想要 0 条", len(entries))
	}
}

func TestMiddlewareSkipsAnonymousAndLockedLogins(t *testing.T) {
	// 登录接口不需要登录态，下面两种请求谁都能发，记下来只会让人不登录就能往日志表里灌数据
	badRequest := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":40000,"msg":"参数错误"}`))
	}
	if entries := serve(t, badRequest, http.MethodPost, "/api/v1/auth/login", []byte(`{"password":"x"}`), Config{}); len(entries) != 0 {
		t.Errorf("没带用户名的登录请求记了 %d 条日志，想要 0 条", len(entries))
	}

	locked := func(w http.ResponseWriter, r *http.Request) {
		FromContext(r.Context()).Username = "alice"
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":42900,"msg":"登录失败次数过多"}`))
	}
	entries := serve(t, locked, http.MethodPost, "/api/v1/auth/login", []byte(`{"username":"alice","password":"x"}`), Config{})
	if len(entries) != 0 {
		t.Errorf("账号锁定之后的尝试记了 %d 条日志，想要 0 条", len(entries))
	}

	// 锁定之前的失败要记：这是排查"谁在猜密码"的依据
	failed := func(w http.ResponseWriter, r *http.Request) {
		FromContext(r.Context()).Username = "alice"
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":40001,"msg":"用户名或密码错误"}`))
	}
	entries = serve(t, failed, http.MethodPost, "/api/v1/auth/login", []byte(`{"username":"alice","password":"x"}`), Config{})
	if len(entries) != 1 || entries[0].UserID != 0 || entries[0].Username != "alice" || entries[0].Code != 40001 {
		t.Errorf("登录失败应该记一条：%+v", entries)
	}
}

// 429 还有一个来源：已登录用户的写操作和别的请求撞上了锁。这是一次没有做成的操作，要照常记下来
func TestMiddlewareRecordsLockContention(t *testing.T) {
	handler := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":42900,"msg":"操作和其它请求冲突了，请重试"}`))
	}
	body := []byte(`{"nickname":"x"}`)
	entries := serve(t, asUser(1, "admin", handler), http.MethodPut, "/api/v1/users/2", body, Config{})

	if len(entries) != 1 {
		t.Fatalf("撞锁的写请求记了 %d 条日志，想要 1 条", len(entries))
	}
	if entry := entries[0]; entry.UserID != 1 || entry.HTTPStatus != http.StatusTooManyRequests || entry.Code != 42900 {
		t.Errorf("撞锁的日志内容不对：%+v", entry)
	}
}

func TestMiddlewareSkipsRequestsOutsideRules(t *testing.T) {
	called := 0
	handler := func(w http.ResponseWriter, _ *http.Request) {
		called++
		okHandler(w, nil)
	}
	for _, req := range [][2]string{
		{http.MethodGet, "/api/v1/users"},
		{http.MethodOptions, "/api/v1/users"},
		{http.MethodPost, "/healthz"},
		{http.MethodPost, "/readyz"},
	} {
		if entries := serve(t, handler, req[0], req[1], nil, Config{}); len(entries) != 0 {
			t.Errorf("%s %s 记了 %d 条日志，想要 0 条", req[0], req[1], len(entries))
		}
	}
	if called != 4 {
		t.Errorf("有 %d 个请求到了处理函数，想要 4 个", called)
	}
}

func TestMiddlewareHandlesBigBody(t *testing.T) {
	var received int
	handler := func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received = len(body)
		okHandler(w, r)
	}
	// 带长正文的文章：超过上限就不记参数，但请求体必须完整地交给处理函数
	body := []byte(`{"title":"a","content":"` + strings.Repeat("长", 40000) + `"}`)
	entries := serve(t, asUser(7, "alice", handler), http.MethodPost, "/api/v1/articles", body, Config{})
	if len(entries) != 1 || entries[0].Params != "" {
		t.Fatalf("超大请求体的参数应该不记：%+v", entries)
	}
	if received != len(body) {
		t.Errorf("处理函数读到的请求体是 %d 字节，想要 %d", received, len(body))
	}
}

func TestMiddlewareTruncatesParams(t *testing.T) {
	handler := func(w http.ResponseWriter, _ *http.Request) { okHandler(w, nil) }
	body := []byte(`{"remark":"` + strings.Repeat("要", 3000) + `"}`)
	entries := serve(t, asUser(7, "alice", handler), http.MethodPut, "/api/v1/users/12", body, Config{})
	if len(entries) != 1 {
		t.Fatalf("收到 %d 条日志，想要 1 条", len(entries))
	}
	if params := entries[0].Params; len(params) > MaxParamsLength || !strings.HasSuffix(params, truncateMark) {
		t.Errorf("参数没有被截断：长度 %d", len(params))
	}
}

func TestMiddlewareRecordsQueryParams(t *testing.T) {
	// 没有 JSON 请求体时记查询参数，敏感的照样脱敏
	entries := serve(t, asUser(7, "alice", okHandler), http.MethodDelete, "/api/v1/logs?before=1&token=abc", nil, Config{})
	if len(entries) != 1 || entries[0].Params != `{"before":"1","token":"***"}` {
		t.Fatalf("查询参数 = %+v", entries)
	}
}

func TestContextWithoutEntry(t *testing.T) {
	// 没有装日志中间件时取到的是 nil，调用方判空后照常工作
	if entry := FromContext(context.Background()); entry != nil {
		t.Errorf("没有装中间件时取到了 %+v，想要 nil", entry)
	}
	if entry := FromContext(WithEntry(context.Background(), &Entry{Name: "x"})); entry == nil || entry.Name != "x" {
		t.Errorf("放进去的条目取不回来：%+v", entry)
	}
}
