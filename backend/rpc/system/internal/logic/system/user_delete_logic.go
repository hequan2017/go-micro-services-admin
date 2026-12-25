package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserDeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDeleteLogic {
	return &UserDeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UserDelete 删除用户，同时让它已登录的会话失效。
func (l *UserDeleteLogic) UserDelete(in *pb.UserDeleteReq) (*pb.UserDeleteResp, error) {
	if ctxdata.UserID(l.ctx) == in.Id {
		return nil, errorx.New(errorx.CodeInvalidParam, "不能删除当前登录的账号")
	}

	user, err := l.svcCtx.Users.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	// 删除超级管理员只能由超级管理员来做
	if err := requireSuperAdmin(l.ctx, l.svcCtx, isSuperAdmin(user)); err != nil {
		return nil, err
	}
	if err := protectLastSuperAdmin(l.ctx, l.svcCtx, user, true); err != nil {
		return nil, err
	}

	if err := l.svcCtx.Users.Delete(l.ctx, in.Id); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Session.KickOut(l.ctx, in.Id); err != nil {
		return nil, err
	}
	return &pb.UserDeleteResp{}, auth.InvalidatePerms(l.ctx, l.svcCtx.Redis, in.Id)
}
