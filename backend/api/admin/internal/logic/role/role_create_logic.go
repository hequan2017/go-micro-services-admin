package role

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增角色
func NewRoleCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleCreateLogic {
	return &RoleCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RoleCreate 新增角色并绑定菜单，返回新角色的 ID。
func (l *RoleCreateLogic) RoleCreate(req *types.RoleCreateReq) (resp *types.RoleCreateResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.RoleCreate); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.RoleCreate(l.ctx, &system.RoleCreateReq{
		Name:    req.Name,
		Code:    req.Code,
		Status:  req.Status,
		Sort:    req.Sort,
		Remark:  req.Remark,
		MenuIds: req.MenuIds,
	})
	if err != nil {
		return nil, err
	}
	return &types.RoleCreateResp{Id: result.Id}, nil
}
