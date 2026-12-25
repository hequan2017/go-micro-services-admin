package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UpdateProfile 修改当前登录用户自己的资料：昵称、邮箱、手机、头像。
// 角色和状态只能由管理员改，不在这个接口里。
func (l *UpdateProfileLogic) UpdateProfile(in *pb.UpdateProfileReq) (*pb.UpdateProfileResp, error) {
	userID := ctxdata.UserID(l.ctx)
	if userID == 0 {
		return nil, errorx.ErrUnauthorized
	}
	nickname, err := validateName(in.Nickname, "昵称")
	if err != nil {
		return nil, err
	}
	email, err := validateEmail(in.Email)
	if err != nil {
		return nil, err
	}
	mobile, err := validateMobile(in.Mobile)
	if err != nil {
		return nil, err
	}
	avatar, err := validateOptionalText(in.Avatar, "头像", maxAvatarLength)
	if err != nil {
		return nil, err
	}

	// 先查一次，确认用户还在（没有被删除）
	user, err := l.svcCtx.Users.FindById(l.ctx, userID)
	if err != nil {
		return nil, err
	}
	user.Nickname, user.Email, user.Mobile, user.Avatar = nickname, email, mobile, avatar
	if err := l.svcCtx.Users.UpdateProfile(l.ctx, user); err != nil {
		return nil, err
	}
	return &pb.UpdateProfileResp{}, nil
}
