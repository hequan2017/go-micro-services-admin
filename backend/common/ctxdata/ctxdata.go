// Package ctxdata 在 context 里传递当前请求的用户身份。
//
// API 服务由 Auth 中间件写入，再通过 gRPC metadata 传给 RPC 服务（见 common/interceptor）。
package ctxdata

import (
	"context"
	"strconv"
)

type ctxKey int

const (
	ctxKeyUserID ctxKey = iota
	ctxKeyUsername
	ctxKeyToken
)

// WithUser 把用户身份写进 ctx。
func WithUser(ctx context.Context, userID uint64, username string) context.Context {
	ctx = context.WithValue(ctx, ctxKeyUserID, userID)
	return context.WithValue(ctx, ctxKeyUsername, username)
}

// UserID 取用户 ID，0 表示未知（内部调用或未登录）。
func UserID(ctx context.Context) uint64 {
	if v, ok := ctx.Value(ctxKeyUserID).(uint64); ok {
		return v
	}
	return 0
}

// Username 取用户名，没有则为空串。
func Username(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKeyUsername).(string); ok {
		return v
	}
	return ""
}

// WithToken 把当前请求的 access token 写进 ctx，登出时要用它清理会话。
func WithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, ctxKeyToken, token)
}

// Token 取当前请求的 access token，没有则为空串。
func Token(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKeyToken).(string); ok {
		return v
	}
	return ""
}

// ParseUserID 解析字符串形式的用户 ID，非法值返回 0。
func ParseUserID(s string) uint64 {
	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return id
}
