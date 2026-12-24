package user

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserResetPasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 重置密码
func NewUserResetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserResetPasswordLogic {
	return &UserResetPasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserResetPassword 由管理员重置用户的密码，重置后该用户会立即下线。
func (l *UserResetPasswordLogic) UserResetPassword(req *types.UserResetPasswordReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.ResetPassword); err != nil {
		return err
	}

	_, err := l.svcCtx.System.UserResetPassword(l.ctx, &system.UserResetPasswordReq{
		Id:       req.Id,
		Password: req.Password,
	})
	return err
}
