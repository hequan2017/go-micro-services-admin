package oplog

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

// fakeSink 收下每一批日志，不带任何依赖。
type fakeSink struct {
	mu      sync.Mutex
	batches [][]*Entry
	// gate 不为 nil 时，Write 会等它关闭之后才返回，用来模拟接收方很慢
	gate chan struct{}
}

func (s *fakeSink) Write(_ context.Context, entries []*Entry) error {
	if s.gate != nil {
		<-s.gate
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches = append(s.batches, slices.Clone(entries))
	return nil
}

func (s *fakeSink) all() []*Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	var entries []*Entry
	for _, batch := range s.batches {
		entries = append(entries, batch...)
	}
	return entries
}

func (s *fakeSink) sizes() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	sizes := make([]int, 0, len(s.batches))
	for _, batch := range s.batches {
		sizes = append(sizes, len(batch))
	}
	return sizes
}

func TestSanitizeJSON(t *testing.T) {
	raw := `{"username":"a","password":"123456","nested":{"oldPassword":"x","ok":"y"},` +
		`"list":[{"new_password":"p"},1,true,null],"roleIds":[1,2]}`
	got := SanitizeJSON([]byte(raw))
	for _, want := range []string{`"password":"***"`, `"oldPassword":"***"`, `"new_password":"***"`,
		`"ok":"y"`, `"username":"a"`, `"roleIds":[1,2]`, `"list":[{"new_password":"***"},1,true,null]`} {
		if !strings.Contains(got, want) {
			t.Errorf("结果里缺少 %s：\n%s", want, got)
		}
	}
	if strings.Contains(got, "123456") || strings.Contains(got, `"x"`) {
		t.Errorf("敏感字段的值没有被抹掉：\n%s", got)
	}

	// 不是 JSON、或者只是一个标量，都不当参数保存
	for _, input := range []string{``, `not json`, `"abc"`, `123`} {
		if got := SanitizeJSON([]byte(input)); got != "" {
			t.Errorf("SanitizeJSON(%q) = %q，想要空串", input, got)
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("abc", 3); got != "abc" {
		t.Errorf("没超长也被改了：%q", got)
	}
	if got := Truncate("abcdef", 3); got != "ab…" {
		t.Errorf("Truncate = %q，想要 ab…", got)
	}
	// 按字符截，不会切坏汉字
	got := Truncate("操作日志操作日志", 5)
	if got != "操作日志…" || !utf8.ValidString(got) {
		t.Errorf("Truncate = %q，想要 操作日志…", got)
	}
}

func TestTruncateParams(t *testing.T) {
	if got := TruncateParams(`{"a":1}`, MaxParamsLength); got != `{"a":1}` {
		t.Errorf("没超长也被改了：%q", got)
	}
	// 全是汉字，每个 3 个字节：截断之后不能超出上限，也不能切在汉字中间
	long := strings.Repeat("汉", MaxParamsLength/2)
	got := TruncateParams(long, MaxParamsLength)
	if len(got) > MaxParamsLength || !utf8.ValidString(got) {
		t.Errorf("截断后的参数长度 = %d（上限 %d），是否是合法 UTF-8 = %t", len(got), MaxParamsLength, utf8.ValidString(got))
	}
	if !strings.HasSuffix(got, truncateMark) {
		t.Errorf("被截断的参数末尾没有标记：%q", got[len(got)-len(truncateMark)-6:])
	}
}

func TestDescribe(t *testing.T) {
	cfg := Config{}
	cases := []struct {
		method, path, module, name string
	}{
		{"PUT", "/api/v1/users/12/status", "user", "启停用户"},
		{"POST", "/api/v1/auth/login", "auth", "登录"},
		{"DELETE", "/api/v1/articles/7", "article", "删除文章"},
		// 没登记过的接口：模块取第一段，名称是方法和路径，ID 照样归一
		{"POST", "/api/v1/orders/9/cancel", "orders", "POST /orders/:id/cancel"},
		// 不在业务前缀下
		{"POST", "/healthz", "", ""},
		{"POST", "/api/v1x/users", "", ""},
	}
	for _, c := range cases {
		module, name := cfg.Describe(c.method, c.path)
		if module != c.module || name != c.name {
			t.Errorf("Describe(%s %s) = %q, %q，想要 %q, %q", c.method, c.path, module, name, c.module, c.name)
		}
	}
}

func TestShouldRecord(t *testing.T) {
	cfg := Config{}
	yes := []struct{ method, path string }{
		{"POST", "/api/v1/auth/login"},
		{"PUT", "/api/v1/users/1"},
		{"DELETE", "/api/v1/logs"},
	}
	no := []struct{ method, path string }{
		{"GET", "/api/v1/users"},
		{"HEAD", "/api/v1/users"},
		{"OPTIONS", "/api/v1/users"},
		{"POST", "/healthz"},
	}
	for _, c := range yes {
		if !cfg.shouldRecord(c.method, c.path) {
			t.Errorf("%s %s 应该被记录", c.method, c.path)
		}
	}
	for _, c := range no {
		if cfg.shouldRecord(c.method, c.path) {
			t.Errorf("%s %s 不应该被记录", c.method, c.path)
		}
	}
}

func TestRecorderBatches(t *testing.T) {
	// 一批最多 2 条
	sink := &fakeSink{}
	recorder := newRecorder(sink, queueSize, time.Hour, 2)
	for i := 0; i < 5; i++ {
		recorder.Record(&Entry{Method: "POST", Path: "/api/v1/a"})
	}
	// 关闭时把不满一批的也发出去
	if err := recorder.Close(context.Background()); err != nil {
		t.Fatalf("Close 返回错误: %v", err)
	}
	if sizes := sink.sizes(); !slices.Equal(sizes, []int{2, 2, 1}) {
		t.Errorf("分批结果是 %v，想要 [2 2 1]", sizes)
	}
	if got := len(sink.all()); got != 5 {
		t.Errorf("一共收到 %d 条，想要 5", got)
	}
	// 关闭之后不再接收
	recorder.Record(&Entry{})
	if got := len(sink.all()); got != 5 {
		t.Errorf("关闭之后又收进了日志：%d 条", got)
	}
}

func TestRecorderFlushesOnInterval(t *testing.T) {
	sink := &fakeSink{}
	// 一批要 10 条才发，但每 10 毫秒都会把攒下的发出去
	recorder := newRecorder(sink, queueSize, 10*time.Millisecond, 10)
	recorder.Record(&Entry{Method: "POST", Path: "/api/v1/a"})
	deadline := time.Now().Add(2 * time.Second)
	for len(sink.all()) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := len(sink.all()); got != 1 {
		t.Fatalf("等到超时才收到 %d 条，想要不等关闭就发出 1 条", got)
	}
	recorder.Close(context.Background())
}

func TestRecorderNeverBlocks(t *testing.T) {
	// 接收方卡住、队列只有 1 个位置：后面进来的日志必须马上被丢掉，不能把调用方堵住
	gate := make(chan struct{})
	sink := &fakeSink{gate: gate}
	recorder := newRecorder(sink, 1, time.Hour, 100)

	const total = 50
	started := time.Now()
	for i := 0; i < total; i++ {
		recorder.Record(&Entry{Method: "POST", Path: "/api/v1/a"})
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("Record 被堵住了：%s", elapsed)
	}
	close(gate)
	if err := recorder.Close(context.Background()); err != nil {
		t.Fatalf("Close 返回错误: %v", err)
	}
	received := int64(len(sink.all()))
	dropped := recorder.dropped.Load()
	if received+dropped != total || received == 0 || dropped == 0 {
		t.Errorf("收到 %d 条，丢弃 %d 条，加起来应该是 %d，并且两边都不为 0", received, dropped, total)
	}
}

func TestRecorderWithoutSink(t *testing.T) {
	// 没有 sink 时是一个空壳：不报错，也不积累任何东西
	recorder := NewRecorder(nil)
	recorder.Record(&Entry{})
	if err := recorder.Close(context.Background()); err != nil {
		t.Errorf("Close 返回错误: %v", err)
	}
}
