package role

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改角色
func NewRoleUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleUpdateLogic {
	return &RoleUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RoleUpdate 修改角色的名称、编码、状态、排序、备注。
func (l *RoleUpdateLogic) RoleUpdate(req *types.RoleUpdateReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.RoleUpdate); err != nil {
		return err
	}

	_, err := l.svcCtx.System.RoleUpdate(l.ctx, &system.RoleUpdateReq{
		Id:     req.Id,
		Name:   req.Name,
		Code:   req.Code,
		Status: req.Status,
		Sort:   req.Sort,
		Remark: req.Remark,
	})
	return err
}
