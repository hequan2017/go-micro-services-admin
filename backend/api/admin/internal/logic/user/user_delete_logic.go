package user

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除用户
func NewUserDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDeleteLogic {
	return &UserDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserDelete 删除用户，并让它已登录的会话失效。
func (l *UserDeleteLogic) UserDelete(req *types.UserIdReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.UserDelete); err != nil {
		return err
	}

	_, err := l.svcCtx.System.UserDelete(l.ctx, &system.UserDeleteReq{Id: req.Id})
	return err
}
