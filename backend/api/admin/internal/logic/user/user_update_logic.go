package user

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改用户
func NewUserUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserUpdateLogic {
	return &UserUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserUpdate 修改用户的资料和角色。
func (l *UserUpdateLogic) UserUpdate(req *types.UserUpdateReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.UserUpdate); err != nil {
		return err
	}

	_, err := l.svcCtx.System.UserUpdate(l.ctx, &system.UserUpdateReq{
		Id:       req.Id,
		Nickname: req.Nickname,
		Email:    req.Email,
		Mobile:   req.Mobile,
		Avatar:   req.Avatar,
		Remark:   req.Remark,
		RoleIds:  req.RoleIds,
	})
	return err
}
