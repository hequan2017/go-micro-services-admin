// Package convert 把 RPC 服务的 gRPC 消息转成 API 的响应类型。
package convert

import (
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	example "github.com/hequan2017/go-micro-services-admin/rpc/example/client/example"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"
)

// User 转换用户。
func User(user *system.User) types.User {
	return types.User{
		Id:        user.Id,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Email:     user.Email,
		Mobile:    user.Mobile,
		Avatar:    user.Avatar,
		Status:    user.Status,
		Remark:    user.Remark,
		RoleIds:   NonNil(user.RoleIds),
		RoleNames: NonNil(user.RoleNames),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// Users 转换用户列表。
func Users(users []*system.User) []types.User {
	result := make([]types.User, 0, len(users))
	for _, user := range users {
		result = append(result, User(user))
	}
	return result
}

// Role 转换角色。
func Role(role *system.Role) types.Role {
	return types.Role{
		Id:        role.Id,
		Name:      role.Name,
		Code:      role.Code,
		Status:    role.Status,
		Sort:      role.Sort,
		Remark:    role.Remark,
		CreatedAt: role.CreatedAt,
		UpdatedAt: role.UpdatedAt,
	}
}

// Roles 转换角色列表。
func Roles(roles []*system.Role) []types.Role {
	result := make([]types.Role, 0, len(roles))
	for _, role := range roles {
		result = append(result, Role(role))
	}
	return result
}

// Menus 递归转换菜单树。
func Menus(menus []*system.Menu) []types.Menu {
	result := make([]types.Menu, 0, len(menus))
	for _, menu := range menus {
		result = append(result, types.Menu{
			Id:         menu.Id,
			ParentId:   menu.ParentId,
			Name:       menu.Name,
			Path:       menu.Path,
			Component:  menu.Component,
			Type:       menu.Type,
			Permission: menu.Permission,
			Icon:       menu.Icon,
			Sort:       menu.Sort,
			Status:     menu.Status,
			CreatedAt:  menu.CreatedAt,
			UpdatedAt:  menu.UpdatedAt,
			Children:   Menus(menu.Children),
		})
	}
	return result
}

// Article 转换文章。
func Article(article *example.Article) types.Article {
	return types.Article{
		Id:        article.Id,
		Title:     article.Title,
		Content:   article.Content,
		Status:    article.Status,
		CreatedAt: article.CreatedAt,
		UpdatedAt: article.UpdatedAt,
	}
}

// Articles 转换文章列表。
func Articles(articles []*example.Article) []types.Article {
	result := make([]types.Article, 0, len(articles))
	for _, article := range articles {
		result = append(result, Article(article))
	}
	return result
}

// StatusFilter 把接口上的状态筛选值转成 RPC 的可选参数：
// 接口里用 -1 表示"不限"，RPC 里用 nil 表示"不限"。
func StatusFilter(status int32) *uint32 {
	if status < 0 {
		return nil
	}
	value := uint32(status)
	return &value
}

// NonNil 把 nil 切片换成空切片：gRPC 里没有内容的切片是 nil，
// 直接序列化会变成 null，前端拿到 [] 用起来更方便。
func NonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}
	return values
}
