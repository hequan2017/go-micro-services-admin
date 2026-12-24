package role

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 角色详情
func NewRoleDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleDetailLogic {
	return &RoleDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RoleDetail 返回角色信息和绑定的菜单 ID，编辑表单用它回显。
func (l *RoleDetailLogic) RoleDetail(req *types.RoleIdReq) (resp *types.RoleDetailResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.RoleList); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.RoleDetail(l.ctx, &system.RoleDetailReq{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &types.RoleDetailResp{
		Role:    convert.Role(result.Role),
		MenuIds: convert.NonNil(result.MenuIds),
	}, nil
}
