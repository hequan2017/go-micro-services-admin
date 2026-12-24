package logmask

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zeromicro/go-zero/core/logx"
)

func TestMask(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "JSON 请求体",
			input: `{"username":"admin","password":"123456"}`,
			want:  `{"username":"admin","password":"***"}`,
		},
		{
			name:  "JSON 里不是字符串的值、转义的引号、嵌套",
			input: `{"accessToken":123,"token":"a\"b","nested":{"clientSecret":"s3cr3t","page":1}}`,
			want:  `{"accessToken":"***","token":"***","nested":{"clientSecret":"***","page":1}}`,
		},
		{
			name:  "proto 请求",
			input: `fail - system.System/Login - username:"admin" password:"123456" - timeout`,
			want:  `fail - system.System/Login - username:"admin" password:"***" - timeout`,
		},
		{
			name:  "表单",
			input: `username=admin&password=123456`,
			want:  `username=admin&password=***`,
		},
		{
			name:  "带引号和不带引号的键值对",
			input: `password="123456" oldPassword='abc' password: 123456 token:abc nextToken:"x-y"`,
			want:  `password="***" oldPassword="***" password: *** token:*** nextToken:"***"`,
		},
		{
			name: "请求转储里的请求头和请求体",
			input: "POST /api/v1/auth/login HTTP/1.1\r\nHost: 127.0.0.1:8888\r\nAuthorization: Bearer eyJhbGci.payload.sig\r\n" +
				"Content-Type: application/json\r\nCookie: sid=abc; theme=dark\r\n\r\n{\"username\":\"admin\",\"password\":\"123456\"}",
			want: "POST /api/v1/auth/login HTTP/1.1\r\nHost: 127.0.0.1:8888\r\nAuthorization: ***\r\n" +
				"Content-Type: application/json\r\nCookie: ***\r\n\r\n{\"username\":\"admin\",\"password\":\"***\"}",
		},
		{
			name:  "带账号密码的地址",
			input: `dial mysql://root:Root123456@127.0.0.1:3306/db and redis://:Redis123456@127.0.0.1:6379`,
			want:  `dial mysql://***@127.0.0.1:3306/db and redis://***@127.0.0.1:6379`,
		},
		{
			name:  "密码里有 @ 的地址",
			input: `nacos://nacos:p@ss@192.168.112.138:8848/system.rpc`,
			want:  `nacos://***@192.168.112.138:8848/system.rpc`,
		},
		{
			name:  "Redis 慢调用日志里的会话 token",
			input: `[REDIS] slowcall on executing: sismember goms:auth:tokens:1 eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJVc2VySUQiOjF9.abc-DEF_123-x`,
			want:  `[REDIS] slowcall on executing: sismember goms:auth:tokens:1 ***`,
		},
		{
			name:  "普通内容不动",
			input: `[HTTP] 200 - GET /api/v1/users?page=1&pageSize=10 sort:"asc" time:"12:00" http://127.0.0.1:8848/nacos`,
			want:  `[HTTP] 200 - GET /api/v1/users?page=1&pageSize=10 sort:"asc" time:"12:00" http://127.0.0.1:8848/nacos`,
		},
		{
			name:  "空字符串",
			input: ``,
			want:  ``,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Mask(tt.input))
		})
	}
}

func TestMaskValue(t *testing.T) {
	assert.Equal(t, `password="***"`, maskValue(`password="123456"`))
	assert.Equal(t, `login failed: password=***`, maskValue(errors.New(`login failed: password=123456`)))
	assert.Equal(t, `{"Password":"***","Username":"admin"}`, maskValue(
		struct {
			Password string
			Username string
		}{Password: "123456", Username: "admin"},
	))
	// 其它类型先转成 JSON 再脱敏，所以结果是字符串
	assert.Equal(t, "42", maskValue(42))
	assert.Equal(t, "null", maskValue(nil))
}

func TestMaskingWriterDelegatesEveryMethod(t *testing.T) {
	recorder := &recordingWriter{}
	var writer logx.Writer = New(recorder)

	writer.Alert("token:abc")
	writer.Debug(`{"password":"1"}`, logx.Field("detail", `password=1`))
	writer.Error(`{"password":"2"}`)
	writer.Info(`{"password":"3"}`)
	writer.Severe(`{"password":"4"}`)
	writer.Slow(`{"password":"5"}`)
	writer.Stack(`{"password":"6"}`)
	writer.Stat(`{"password":"7"}`)
	assert.NoError(t, writer.Close())

	assert.Equal(t, []string{
		`token:***`,
		`{"password":"***"} detail=password=***`,
		`{"password":"***"}`,
		`{"password":"***"}`,
		`{"password":"***"}`,
		`{"password":"***"}`,
		`{"password":"***"}`,
		`{"password":"***"}`,
	}, recorder.entries)
	assert.True(t, recorder.closed)
}

// recordingWriter 把每个方法收到的内容按顺序记下来
type recordingWriter struct {
	entries []string
	closed  bool
}

func (w *recordingWriter) record(v any, fields []logx.LogField) {
	text := fmt.Sprint(v)
	for _, field := range fields {
		text += fmt.Sprintf(" %s=%v", field.Key, field.Value)
	}
	w.entries = append(w.entries, text)
}

func (w *recordingWriter) Alert(v any) {
	w.record(v, nil)
}

func (w *recordingWriter) Close() error {
	w.closed = true
	return nil
}

func (w *recordingWriter) Debug(v any, fields ...logx.LogField) {
	w.record(v, fields)
}

func (w *recordingWriter) Error(v any, fields ...logx.LogField) {
	w.record(v, fields)
}

func (w *recordingWriter) Info(v any, fields ...logx.LogField) {
	w.record(v, fields)
}

func (w *recordingWriter) Severe(v any) {
	w.record(v, nil)
}

func (w *recordingWriter) Slow(v any, fields ...logx.LogField) {
	w.record(v, fields)
}

func (w *recordingWriter) Stack(v any) {
	w.record(v, nil)
}

func (w *recordingWriter) Stat(v any, fields ...logx.LogField) {
	w.record(v, fields)
}
