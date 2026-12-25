// Package perm 列出 admin-api 用到的接口级权限码。
//
// 权限码定义在"按钮"类型的菜单上，种子数据见 rpc/system/internal/model/seed.go；
// 前端用同一套权限码控制按钮显示。新增接口时，这三处要一起加。
package perm

// 用户管理
const (
	UserList      = "system:user:list"
	UserCreate    = "system:user:create"
	UserUpdate    = "system:user:update"
	UserDelete    = "system:user:delete"
	UserSetStatus = "system:user:status"
	ResetPassword = "system:user:password"
)

// 角色管理
const (
	RoleList   = "system:role:list"
	RoleCreate = "system:role:create"
	RoleUpdate = "system:role:update"
	RoleDelete = "system:role:delete"
)

// 菜单管理
const (
	MenuList   = "system:menu:list"
	MenuCreate = "system:menu:create"
	MenuUpdate = "system:menu:update"
	MenuDelete = "system:menu:delete"
)

// 操作日志
const (
	OperationLogList  = "system:log:list"
	OperationLogClear = "system:log:clear"
)

// 字典管理。字典类型和字典项共用这几组权限码；取字典数据（/dict/data）所有登录用户都可以，不在这里
const (
	DictList   = "system:dict:list"
	DictCreate = "system:dict:create"
	DictUpdate = "system:dict:update"
	DictDelete = "system:dict:delete"
)

// 示例：文章管理
const (
	ArticleList   = "example:article:list"
	ArticleCreate = "example:article:create"
	ArticleUpdate = "example:article:update"
	ArticleDelete = "example:article:delete"
)
