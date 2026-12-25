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

type ChangePasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ChangePassword 修改当前登录用户自己的密码，需要提供旧密码。
// 改完之后它的全部登录都会作废（包括当前这一个），得用新密码重新登录：
// 这样丢了手机的旧会话、被别人用到一半的登录都会一起失效。
func (l *ChangePasswordLogic) ChangePassword(in *pb.ChangePasswordReq) (*pb.ChangePasswordResp, error) {
	userID := ctxdata.UserID(l.ctx)
	if userID == 0 {
		return nil, errorx.ErrUnauthorized
	}
	if err := validatePassword(in.NewPassword); err != nil {
		return nil, err
	}
	if in.NewPassword == in.OldPassword {
		return nil, errorx.New(errorx.CodeInvalidParam, "新密码不能和旧密码相同")
	}

	user, err := l.svcCtx.Users.FindById(l.ctx, userID)
	if err != nil {
		return nil, err
	}
	if !model.VerifyPassword(user.Password, in.OldPassword) {
		return nil, errorx.New(errorx.CodeInvalidParam, "旧密码不正确")
	}

	password, err := model.HashPassword(in.NewPassword)
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.Users.UpdatePassword(l.ctx, userID, password); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Session.KickOut(l.ctx, userID); err != nil {
		return nil, err
	}
	return &pb.ChangePasswordResp{}, nil
}
