package systemlogic

import (
	"context"
	"errors"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Login 校验用户名和密码。这里只验证身份，token 由调用方（admin-api）签发。
func (l *LoginLogic) Login(in *pb.LoginReq) (*pb.LoginResp, error) {
	user, err := l.svcCtx.Users.FindByUsername(l.ctx, in.Username)
	if errors.Is(err, errorx.ErrNotFound) {
		// 用户不存在时也做一次同样耗时的密码比较，避免从响应时间看出用户名是否存在
		model.VerifyPassword("", in.Password)
		return nil, errorx.ErrLoginFailed
	}
	if err != nil {
		return nil, err
	}
	if !model.VerifyPassword(user.Password, in.Password) {
		return nil, errorx.ErrLoginFailed
	}
	if user.Status != model.StatusEnabled {
		return nil, errorx.New(errorx.CodeUserDisabled, "账号已被禁用")
	}

	return &pb.LoginResp{
		UserId:   user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
	}, nil
}
