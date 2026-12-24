package role

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除角色
func NewRoleDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleDeleteLogic {
	return &RoleDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RoleDelete 删除没有分配给任何用户的角色。
func (l *RoleDeleteLogic) RoleDelete(req *types.RoleIdReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.RoleDelete); err != nil {
		return err
	}

	_, err := l.svcCtx.System.RoleDelete(l.ctx, &system.RoleDeleteReq{Id: req.Id})
	return err
}
