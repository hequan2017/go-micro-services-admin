package auth

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 登出
func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Logout 把当前 token 从会话里移除，之后这个 token 就不能再用了。
func (l *LogoutLogic) Logout() error {
	return l.svcCtx.Session.Logout(l.ctx, ctxdata.UserID(l.ctx), ctxdata.Token(l.ctx))
}
