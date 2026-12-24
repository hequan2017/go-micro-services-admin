package auth

import (
	"context"
	"slices"
	"strings"

	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
)

// SuperAdminRole 是超级管理员的角色编码，拥有这个角色的用户不受权限码限制。
const SuperAdminRole = "admin"

// Authorizer 做接口级权限校验。权限码来自角色绑定的"按钮"类型菜单，
// 例如 system:user:create，前后端使用同一套。
type Authorizer struct {
	Cache *PermCache
}

// NewAuthorizer 创建权限校验器。
func NewAuthorizer(cache *PermCache) *Authorizer {
	return &Authorizer{Cache: cache}
}

// Assert 校验当前用户是否拥有权限码 perm，没有则返回 403。
func (a *Authorizer) Assert(ctx context.Context, perm string) error {
	userID := ctxdata.UserID(ctx)
	if userID == 0 {
		return errorx.ErrUnauthorized
	}

	data, err := a.Cache.Get(ctx, userID)
	if err != nil {
		return err
	}
	if data.IsSuperAdmin || slices.Contains(data.Perms, perm) {
		return nil
	}
	return errorx.Newf(errorx.CodeForbidden, "没有操作权限：%s", perm)
}

// AssertAny 与 Assert 类似，但拥有其中任意一个权限码即可通过。
func (a *Authorizer) AssertAny(ctx context.Context, perms ...string) error {
	userID := ctxdata.UserID(ctx)
	if userID == 0 {
		return errorx.ErrUnauthorized
	}

	data, err := a.Cache.Get(ctx, userID)
	if err != nil {
		return err
	}
	granted := data.IsSuperAdmin || slices.ContainsFunc(data.Perms, func(owned string) bool {
		return slices.Contains(perms, owned)
	})
	if granted {
		return nil
	}
	return errorx.Newf(errorx.CodeForbidden, "没有操作权限：%s", strings.Join(perms, " | "))
}
