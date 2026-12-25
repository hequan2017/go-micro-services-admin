package auth

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改自己的密码
func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ChangePassword 修改当前登录用户自己的密码。校验旧密码、保存新密码都在 system.rpc 里做，
// 当前是哪个用户通过 gRPC 的 metadata 传过去。
//
// 改完之后这个用户的全部登录都会作废（包括发这个请求的会话），前端收到成功响应后要回到登录页。
func (l *ChangePasswordLogic) ChangePassword(req *types.ChangePasswordReq) error {
	_, err := l.svcCtx.System.ChangePassword(l.ctx, &system.ChangePasswordReq{
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	})
	return err
}
