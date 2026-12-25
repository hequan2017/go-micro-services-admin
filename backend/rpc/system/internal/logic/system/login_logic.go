package systemlogic

import (
	"context"
	"errors"
	"strings"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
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
//
// 一个用户名在一段时间内失败太多次会被暂时锁定（见 auth.LoginThrottle），所以每次失败都要记一笔。
// 被锁定的用户名和密码错误的返回码不同：对已经被挡在门外的人，没必要再瞒"账号是否存在"。
func (l *LoginLogic) Login(in *pb.LoginReq) (*pb.LoginResp, error) {
	username := strings.TrimSpace(in.Username)
	// 用户名格式不合法的账号不可能存在，不用查库，也不计入失败次数：没有账号可以被猜。
	// 同样做一次密码比较，保持耗时一致
	if !usernamePattern.MatchString(username) {
		model.VerifyPassword("", in.Password)
		return nil, errorx.ErrLoginFailed
	}

	blocked, err := l.svcCtx.Throttle.Blocked(l.ctx, username)
	if err != nil {
		return nil, err
	}
	if blocked {
		return nil, auth.ErrLoginLocked
	}

	user, err := l.svcCtx.Users.FindByUsername(l.ctx, username)
	if errors.Is(err, errorx.ErrNotFound) {
		// 用户不存在时也做一次同样耗时的密码比较，避免从响应时间看出用户名是否存在
		model.VerifyPassword("", in.Password)
		if err := l.svcCtx.Throttle.Fail(l.ctx, username); err != nil {
			return nil, err
		}
		return nil, errorx.ErrLoginFailed
	}
	if err != nil {
		return nil, err
	}
	if !model.VerifyPassword(user.Password, in.Password) {
		if err := l.svcCtx.Throttle.Fail(l.ctx, username); err != nil {
			return nil, err
		}
		return nil, errorx.ErrLoginFailed
	}
	if user.Status != model.StatusEnabled {
		return nil, errorx.New(errorx.CodeUserDisabled, "账号已被禁用")
	}
	if err := l.svcCtx.Throttle.Reset(l.ctx, username); err != nil {
		return nil, err
	}

	return &pb.LoginResp{
		UserId:   user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
	}, nil
}
