package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserCreateLogic {
	return &UserCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UserCreate 新增用户并绑定角色，返回新用户的 ID。
func (l *UserCreateLogic) UserCreate(in *pb.UserCreateReq) (*pb.UserCreateResp, error) {
	if err := validateUsername(in.Username); err != nil {
		return nil, err
	}
	if err := validatePassword(in.Password); err != nil {
		return nil, err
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
	remark, err := validateOptionalText(in.Remark, "备注", maxRemarkLength)
	if err != nil {
		return nil, err
	}
	roles, err := loadRoles(l.ctx, l.svcCtx, in.RoleIds)
	if err != nil {
		return nil, err
	}
	// 超级管理员角色只能由超级管理员来分配
	if err := requireSuperAdmin(l.ctx, l.svcCtx, hasRole(roles, auth.SuperAdminRole)); err != nil {
		return nil, err
	}

	exists, err := l.svcCtx.Users.ExistsByUsername(l.ctx, in.Username, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorx.New(errorx.CodeAlreadyExists, "用户名已存在")
	}

	password, err := model.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: in.Username,
		Password: password,
		Nickname: nickname,
		Email:    email,
		Mobile:   mobile,
		Avatar:   avatar,
		Status:   normalizeStatus(in.Status),
		Remark:   remark,
	}
	if err := l.svcCtx.Users.Insert(l.ctx, user, roles); err != nil {
		return nil, err
	}
	return &pb.UserCreateResp{Id: user.ID}, nil
}
