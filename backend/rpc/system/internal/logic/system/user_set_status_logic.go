package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserSetStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserSetStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserSetStatusLogic {
	return &UserSetStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UserSetStatus 启用或禁用用户。禁用后该用户的登录立即失效。
func (l *UserSetStatusLogic) UserSetStatus(in *pb.UserSetStatusReq) (*pb.UserSetStatusResp, error) {
	if in.Status != model.StatusEnabled && in.Status != model.StatusDisabled {
		return nil, errorx.Newf(errorx.CodeInvalidParam, "非法的状态值：%d", in.Status)
	}
	disabling := in.Status == model.StatusDisabled
	if disabling && ctxdata.UserID(l.ctx) == in.Id {
		return nil, errorx.New(errorx.CodeInvalidParam, "不能禁用当前登录的账号")
	}

	user, err := l.svcCtx.Users.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	// 启用或禁用超级管理员只能由超级管理员来做
	if err := requireSuperAdmin(l.ctx, l.svcCtx, isSuperAdmin(user)); err != nil {
		return nil, err
	}
	if err := protectLastSuperAdmin(l.ctx, l.svcCtx, user, disabling); err != nil {
		return nil, err
	}

	if err := l.svcCtx.Users.UpdateStatus(l.ctx, in.Id, in.Status); err != nil {
		return nil, err
	}
	if disabling {
		// 禁用后立即下线，token 没过期也不能再用
		if err := l.svcCtx.Session.KickOut(l.ctx, in.Id); err != nil {
			return nil, err
		}
	}
	return &pb.UserSetStatusResp{}, nil
}
