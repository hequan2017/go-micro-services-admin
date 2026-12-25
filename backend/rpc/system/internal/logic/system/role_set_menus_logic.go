package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleSetMenusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRoleSetMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleSetMenusLogic {
	return &RoleSetMenusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RoleSetMenus 整体替换角色的菜单绑定。
func (l *RoleSetMenusLogic) RoleSetMenus(in *pb.RoleSetMenusReq) (*pb.RoleSetMenusResp, error) {
	role, err := l.svcCtx.Roles.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	// 改内置的超级管理员角色的菜单，等于改动所有超级管理员能看到的东西
	if err := requireSuperAdmin(l.ctx, l.svcCtx, role.Code == auth.SuperAdminRole); err != nil {
		return nil, err
	}
	menus, err := loadMenus(l.ctx, l.svcCtx, in.MenuIds)
	if err != nil {
		return nil, err
	}

	if err := l.svcCtx.Roles.SetMenus(l.ctx, role, menus); err != nil {
		return nil, err
	}
	// 影响到所有拥有这个角色的用户，全量失效最简单
	return &pb.RoleSetMenusResp{}, auth.InvalidateAllPerms(l.ctx, l.svcCtx.Redis)
}
