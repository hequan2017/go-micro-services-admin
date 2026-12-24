package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserUpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserUpdateLogic {
	return &UserUpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UserUpdate 修改用户的资料和角色。用户名和密码不在这里改。
func (l *UserUpdateLogic) UserUpdate(in *pb.UserUpdateReq) (*pb.UserUpdateResp, error) {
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
	remark, err := validateOptionalText(in.Remark, "备注", maxRemarkLength)
	if err != nil {
		return nil, err
	}

	user, err := l.svcCtx.Users.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	roles, err := loadRoles(l.ctx, l.svcCtx, in.RoleIds)
	if err != nil {
		return nil, err
	}
	// 改一个超级管理员，或者要把别人提成超级管理员，都只能由超级管理员来做
	if err := requireSuperAdmin(l.ctx, l.svcCtx,
		isSuperAdmin(user) || hasRole(roles, auth.SuperAdminRole)); err != nil {
		return nil, err
	}

	// 改完之后不再是超级管理员时，要保证还有人顶着
	if err := protectLastSuperAdmin(l.ctx, l.svcCtx, user, !hasRole(roles, auth.SuperAdminRole)); err != nil {
		return nil, err
	}

	user.Nickname = nickname
	user.Email = email
	user.Mobile = mobile
	user.Avatar = avatar
	user.Remark = remark
	if err := l.svcCtx.Users.Update(l.ctx, user, roles); err != nil {
		return nil, err
	}

	// 角色可能变了，这个用户的权限缓存要重新加载
	return &pb.UserUpdateResp{}, auth.InvalidatePerms(l.ctx, l.svcCtx.Redis, in.Id)
}
