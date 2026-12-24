// Package logmask 把日志里的敏感内容替换掉，再交给真正的 writer。
//
// go-zero 默认会把请求内容写进日志：接口返回 5xx 时转储整个请求（含 Authorization 头和请求体），
// RPC 调用失败或很慢时打印 proto 请求（形如 password:"123456"）。登录、改密码这类接口
// 因此会把明文密码落到日志文件里。
//
// 在 main 里创建 server 之后调用一次 Install() 即可生效。
package logmask

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/zeromicro/go-zero/core/logx"
)

// 脱敏后写在原位置的文字。不含 $，可以直接放进正则的替换串
const placeholder = "***"

// 字段名里带这些词的，值一律当作敏感信息：password、newPassword、accessToken、Authorization……
const sensitiveKey = `[\w.]*(?:password|passwd|secret|token|authorization|credential)[\w.]*`

// 键值对里用的字段名：关键字后面只允许跟大写字母开头的续写（Token、Secret）。
// 不这样限制的话，Redis 键 goms:auth:tokens:1 里的 tokens 也会被当成 token 字段，把用户 ID 一起抹掉
const kvKey = `[\w.]*?(?i:password|passwd|secret|token|authorization|credential)(?:[A-Z][A-Za-z0-9]*)?`

var patterns = []struct {
	pattern *regexp.Regexp
	// 替换串里的 ${1} 保留敏感内容前面的部分（字段名、协议名等）
	replacement string
}{
	// 不带引号的 JWT。go-zero 的 Redis 慢调用日志会把整条命令打出来，里面有用户的会话 token：
	// sismember goms:auth:tokens:1 eyJhbGciOi....
	{
		pattern:     regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`),
		replacement: placeholder,
	},
	// 带账号的地址： mysql://user:pass@host、nacos://user:pass@host、redis://:pass@host
	{
		pattern:     regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://)[^/\s]*@`),
		replacement: `${1}` + placeholder + `@`,
	},
	// HTTP 头，出现在 go-zero 的请求转储里： Authorization: Bearer xxx、Cookie: a=b
	{
		pattern:     regexp.MustCompile(`(?im)(^[ \t]*(?:authorization|cookie|set-cookie)[ \t]*:[ \t]*)[^\r\n]*`),
		replacement: `${1}` + placeholder,
	},
	// JSON： "password":"123456"、"token":123。值是对象或数组时整个值不处理，里面的字段各自匹配
	{
		pattern:     regexp.MustCompile(`(?i)("` + sensitiveKey + `"\s*:\s*)(?:"(?:[^"\\]|\\.)*"|[^,}\]\s{[]+)`),
		replacement: `${1}"` + placeholder + `"`,
	},
	// 值带引号的键值对： proto 文本 password:"123456"、password='123456'
	{
		pattern:     regexp.MustCompile(`(\b` + kvKey + `\s*[=:]\s*)(?:"(?:[^"\\]|\\.)*"|'[^']*')`),
		replacement: `${1}"` + placeholder + `"`,
	},
	// 值不带引号的键值对： 表单 password=123456、password: 123456、token:abc
	{
		pattern:     regexp.MustCompile(`(\b` + kvKey + `\s*[=:]\s*)[^\s,;&\]"']+`),
		replacement: `${1}` + placeholder,
	},
}

// Mask 把一段日志文本里的敏感内容替换成 ***。
func Mask(text string) string {
	for _, item := range patterns {
		text = item.pattern.ReplaceAllString(text, item.replacement)
	}
	return text
}

// New 返回一个包着 inner 的 writer，写出的每条日志都先经过 Mask。
func New(inner logx.Writer) logx.Writer {
	return maskingWriter{inner: inner}
}

// Install 把 logx 当前的 writer 换成带脱敏的。
// 要在 rest / zrpc 的 MustNewServer 之后调用：那之后日志才初始化完。
func Install() {
	current := logx.Reset()
	if current == nil {
		// 日志还没初始化，没有可以包的 writer
		return
	}
	logx.SetWriter(New(current))
}

type maskingWriter struct {
	inner logx.Writer
}

// 编译期保证 maskingWriter 实现了 logx.Writer 的全部方法
var _ logx.Writer = maskingWriter{}

func (w maskingWriter) Alert(v any) {
	w.inner.Alert(maskValue(v))
}

func (w maskingWriter) Close() error {
	return w.inner.Close()
}

func (w maskingWriter) Debug(v any, fields ...logx.LogField) {
	w.inner.Debug(maskValue(v), maskFields(fields)...)
}

func (w maskingWriter) Error(v any, fields ...logx.LogField) {
	w.inner.Error(maskValue(v), maskFields(fields)...)
}

func (w maskingWriter) Info(v any, fields ...logx.LogField) {
	w.inner.Info(maskValue(v), maskFields(fields)...)
}

func (w maskingWriter) Severe(v any) {
	w.inner.Severe(maskValue(v))
}

func (w maskingWriter) Slow(v any, fields ...logx.LogField) {
	w.inner.Slow(maskValue(v), maskFields(fields)...)
}

func (w maskingWriter) Stack(v any) {
	w.inner.Stack(maskValue(v))
}

func (w maskingWriter) Stat(v any, fields ...logx.LogField) {
	w.inner.Stat(maskValue(v), maskFields(fields)...)
}

// maskValue 按 logx 取字的方式（string、error、Stringer，其它转 JSON）先变成字符串再脱敏。
func maskValue(v any) any {
	switch value := v.(type) {
	case string:
		return Mask(value)
	case error:
		return Mask(value.Error())
	case fmt.Stringer:
		return Mask(value.String())
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return v
		}
		return Mask(string(encoded))
	}
}

func maskFields(fields []logx.LogField) []logx.LogField {
	if len(fields) == 0 {
		return nil
	}

	masked := make([]logx.LogField, 0, len(fields))
	for _, field := range fields {
		if text, ok := field.Value.(string); ok {
			field.Value = Mask(text)
		}
		masked = append(masked, field)
	}
	return masked
}
