// Package middleware 提供 API 服务的 HTTP 中间件。
package middleware

import (
	"net/http"
	"strings"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/common/jwtx"
	"github.com/hequan2017/go-micro-services-admin/common/oplog"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// Auth 校验 Bearer token 和登录状态，并把当前用户写进 ctx。
// 在 .api 里用 @server(middleware: Auth) 声明，由 svc 注入实例。
type Auth struct {
	Token   jwtx.Config
	Session *auth.Session
}

// NewAuth 创建认证中间件。
func NewAuth(token jwtx.Config, session *auth.Session) *Auth {
	return &Auth{Token: token, Session: session}
}

// Handle 是 go-zero 约定的中间件签名。
func (m *Auth) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := BearerToken(r)
		claims, err := m.Token.Parse(token)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.ErrUnauthorized.WithCause(err))
			return
		}

		exists, err := m.Session.Exists(r.Context(), claims.UserID, token)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if !exists {
			httpx.ErrorCtx(r.Context(), w, errorx.ErrUnauthorized)
			return
		}

		ctx := ctxdata.WithUser(r.Context(), claims.UserID, claims.Username)
		ctx = ctxdata.WithToken(ctx, token)
		// 操作日志要记下这一条是谁做的。没有装日志中间件时取到的是 nil
		if entry := oplog.FromContext(ctx); entry != nil {
			entry.UserID, entry.Username = claims.UserID, claims.Username
		}
		next(w, r.WithContext(ctx))
	}
}

// BearerToken 从 Authorization: Bearer xxx 里取出 token，没有则返回空串。
func BearerToken(r *http.Request) string {
	const prefix = "Bearer "
	value := r.Header.Get("Authorization")
	if len(value) <= len(prefix) || !strings.EqualFold(value[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(value[len(prefix):])
}
