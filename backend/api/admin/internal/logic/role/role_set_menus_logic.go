package role

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleSetMenusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分配菜单权限
func NewRoleSetMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleSetMenusLogic {
	return &RoleSetMenusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// RoleSetMenus 整体替换角色的菜单绑定。分配权限算作编辑角色，所以用的是 RoleUpdate 权限码。
func (l *RoleSetMenusLogic) RoleSetMenus(req *types.RoleSetMenusReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.RoleUpdate); err != nil {
		return err
	}

	_, err := l.svcCtx.System.RoleSetMenus(l.ctx, &system.RoleSetMenusReq{
		Id:      req.Id,
		MenuIds: req.MenuIds,
	})
	return err
}
