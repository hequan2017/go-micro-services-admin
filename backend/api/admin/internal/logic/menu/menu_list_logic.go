package menu

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 菜单树（管理用，包含全部菜单）
func NewMenuListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuListLogic {
	return &MenuListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// MenuList 返回完整的菜单树（含按钮）。菜单管理页面用它增删改，
// 角色表单用它勾选权限，所以有这两类权限中的任意一个就能访问。
func (l *MenuListLogic) MenuList() (resp *types.MenuListResp, err error) {
	if err := l.svcCtx.Checker.AssertAny(l.ctx, perm.MenuList, perm.RoleCreate, perm.RoleUpdate); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.MenuList(l.ctx, &system.MenuListReq{})
	if err != nil {
		return nil, err
	}
	return &types.MenuListResp{List: convert.Menus(result.List)}, nil
}
