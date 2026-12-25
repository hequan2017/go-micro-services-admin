package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserResetPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserResetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserResetPasswordLogic {
	return &UserResetPasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UserResetPassword 由管理员重置用户的密码，重置后该用户的登录立即失效。
func (l *UserResetPasswordLogic) UserResetPassword(in *pb.UserResetPasswordReq) (*pb.UserResetPasswordResp, error) {
	if err := validatePassword(in.Password); err != nil {
		return nil, err
	}
	user, err := l.svcCtx.Users.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	// 重置超级管理员的密码等于接管这个账号，只能由超级管理员来做
	if err := requireSuperAdmin(l.ctx, l.svcCtx, isSuperAdmin(user)); err != nil {
		return nil, err
	}

	password, err := model.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.Users.UpdatePassword(l.ctx, in.Id, password); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Session.KickOut(l.ctx, in.Id); err != nil {
		return nil, err
	}
	return &pb.UserResetPasswordResp{}, nil
}
