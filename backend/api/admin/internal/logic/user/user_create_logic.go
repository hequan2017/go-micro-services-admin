package user

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增用户
func NewUserCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserCreateLogic {
	return &UserCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserCreate 新增用户，返回新用户的 ID。
func (l *UserCreateLogic) UserCreate(req *types.UserCreateReq) (resp *types.UserCreateResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.UserCreate); err != nil {
		return nil, err
	}

	// 字段的取值校验（用户名格式、密码长度、角色是否存在等）统一放在 system.rpc 里做
	result, err := l.svcCtx.System.UserCreate(l.ctx, &system.UserCreateReq{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
		Email:    req.Email,
		Mobile:   req.Mobile,
		Avatar:   req.Avatar,
		Status:   req.Status,
		Remark:   req.Remark,
		RoleIds:  req.RoleIds,
	})
	if err != nil {
		return nil, err
	}
	return &types.UserCreateResp{Id: result.Id}, nil
}
