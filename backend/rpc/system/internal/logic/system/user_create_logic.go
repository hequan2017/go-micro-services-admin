package systemlogic

import (
	"context"
	"strings"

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
	roles, err := loadRoles(l.ctx, l.svcCtx, in.RoleIds)
	if err != nil {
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
		Email:    strings.TrimSpace(in.Email),
		Mobile:   strings.TrimSpace(in.Mobile),
		Avatar:   in.Avatar,
		Status:   normalizeStatus(in.Status),
		Remark:   strings.TrimSpace(in.Remark),
	}
	if err := l.svcCtx.Users.Insert(l.ctx, user, roles); err != nil {
		return nil, err
	}
	return &pb.UserCreateResp{Id: user.ID}, nil
}
