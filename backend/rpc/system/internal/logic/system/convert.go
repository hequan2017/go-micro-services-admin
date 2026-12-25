package systemlogic

import (
	"cmp"
	"context"
	"slices"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"
)

// maxPageSize 是单页条数上限，防止一次查太多。
const maxPageSize = 100

// toPBUser 把用户转成 gRPC 消息，角色只带 ID 和名称。
func toPBUser(user *model.User) *pb.User {
	roleIds := make([]uint64, 0, len(user.Roles))
	roleNames := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roleIds = append(roleIds, role.ID)
		roleNames = append(roleNames, role.Name)
	}

	return &pb.User{
		Id:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Email:     user.Email,
		Mobile:    user.Mobile,
		Avatar:    user.Avatar,
		Status:    user.Status,
		Remark:    user.Remark,
		RoleIds:   roleIds,
		RoleNames: roleNames,
		CreatedAt: user.CreatedAt.Unix(),
		UpdatedAt: user.UpdatedAt.Unix(),
	}
}

// toPBRole 把角色转成 gRPC 消息。
func toPBRole(role *model.Role) *pb.Role {
	return &pb.Role{
		Id:        role.ID,
		Name:      role.Name,
		Code:      role.Code,
		Status:    role.Status,
		Sort:      role.Sort,
		Remark:    role.Remark,
		CreatedAt: role.CreatedAt.Unix(),
		UpdatedAt: role.UpdatedAt.Unix(),
	}
}

// toPBMenu 把菜单转成 gRPC 消息，不含子节点；子节点由 buildMenuTree 填充。
func toPBMenu(menu *model.Menu) *pb.Menu {
	return &pb.Menu{
		Id:         menu.ID,
		ParentId:   menu.ParentID,
		Name:       menu.Name,
		Path:       menu.Path,
		Component:  menu.Component,
		Type:       menu.Type,
		Permission: menu.Permission,
		Icon:       menu.Icon,
		Sort:       menu.Sort,
		Status:     menu.Status,
		CreatedAt:  menu.CreatedAt.Unix(),
		UpdatedAt:  menu.UpdatedAt.Unix(),
	}
}

// toPBDictType 把字典类型转成 gRPC 消息。
func toPBDictType(typ *model.DictType) *pb.DictType {
	return &pb.DictType{
		Id:        typ.ID,
		Code:      typ.Code,
		Name:      typ.Name,
		Status:    typ.Status,
		Remark:    typ.Remark,
		ItemCount: typ.ItemCount,
		CreatedAt: typ.CreatedAt.Unix(),
		UpdatedAt: typ.UpdatedAt.Unix(),
	}
}

// toPBDictItem 把字典项转成 gRPC 消息。
func toPBDictItem(item *model.DictItem) *pb.DictItem {
	return &pb.DictItem{
		Id:        item.ID,
		TypeCode:  item.TypeCode,
		Label:     item.Label,
		Value:     item.Value,
		TagType:   item.TagType,
		Sort:      item.Sort,
		Status:    item.Status,
		Remark:    item.Remark,
		CreatedAt: item.CreatedAt.Unix(),
		UpdatedAt: item.UpdatedAt.Unix(),
	}
}

// hasRole 判断角色列表里有没有指定编码的角色。
func hasRole(roles []model.Role, code string) bool {
	return slices.ContainsFunc(roles, func(role model.Role) bool {
		return role.Code == code
	})
}

// isSuperAdmin 判断用户是否拥有超级管理员角色。
func isSuperAdmin(user *model.User) bool {
	return hasRole(user.Roles, auth.SuperAdminRole)
}

// loadPerms 返回用户的全部权限码和是否超级管理员。
func loadPerms(ctx context.Context, svcCtx *svc.ServiceContext, user *model.User) ([]string, bool, error) {
	perms, err := svcCtx.Users.FindPermissions(ctx, user.ID)
	if err != nil {
		return nil, false, err
	}
	if perms == nil {
		perms = []string{}
	}
	return perms, isSuperAdmin(user), nil
}

// loadRoles 把角色 ID 去重并校验后查出来：至少要有一个角色，任何一个不存在都返回参数错误。
func loadRoles(ctx context.Context, svcCtx *svc.ServiceContext, ids []uint64) ([]model.Role, error) {
	if len(ids) == 0 {
		return nil, errorx.New(errorx.CodeInvalidParam, "请给用户选择至少一个角色")
	}
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	found, err := svcCtx.Roles.FindByIds(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(found) != len(ids) {
		return nil, errorx.New(errorx.CodeInvalidParam, "角色不存在，请刷新后重试")
	}

	roles := make([]model.Role, 0, len(found))
	for _, role := range found {
		roles = append(roles, *role)
	}
	return roles, nil
}

// loadMenus 把菜单 ID 去重后查出来，任何一个不存在都返回参数错误。
func loadMenus(ctx context.Context, svcCtx *svc.ServiceContext, ids []uint64) ([]model.Menu, error) {
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	found, err := svcCtx.Menus.FindByIds(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(found) != len(ids) {
		return nil, errorx.New(errorx.CodeInvalidParam, "菜单不存在，请刷新后重试")
	}

	menus := make([]model.Menu, 0, len(found))
	for _, menu := range found {
		menus = append(menus, *menu)
	}
	return menus, nil
}

// buildMenuTree 把平铺的菜单组成树。keep 返回 false 的节点（例如按钮）会被丢掉；
// 上级不在结果里的节点当作根节点。
func buildMenuTree(menus []*model.Menu, keep func(*model.Menu) bool) []*pb.Menu {
	slices.SortStableFunc(menus, func(a, b *model.Menu) int {
		if c := cmp.Compare(a.Sort, b.Sort); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	nodes := make(map[uint64]*pb.Menu, len(menus))
	for _, menu := range menus {
		if keep(menu) {
			nodes[menu.ID] = toPBMenu(menu)
		}
	}

	roots := make([]*pb.Menu, 0)
	for _, menu := range menus {
		node, ok := nodes[menu.ID]
		if !ok {
			continue
		}
		if parent, hasParent := nodes[menu.ParentID]; hasParent {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	return roots
}
