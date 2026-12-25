package model

import (
	"errors"
	"strings"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// DefaultPassword 是种子账号的初始密码，正式环境请登录后修改。
const DefaultPassword = "123456"

// seedLockName 是写种子数据时用的 MySQL 命名锁，多个实例同时启动时只让一个来初始化。
const seedLockName = "goms:seed:system"

// Seed 写入初始数据：两个角色、菜单和按钮权限、超级管理员 admin、只有查看权限的 demo，以及内置字典。
// 可以每次启动都调用：表里已经有用户时账号、角色、菜单都原样沿用，不会重复插入，也不会改动已有的数据。
// 之后再要加菜单或字典，直接在界面上操作即可。
//
// 字典是例外，它和账号分开初始化：字典表为空就写入内置字典。已有部署升级到带字典的版本时，
// 第一次启动会自动补上，各个页面才能按字典显示名称和样式。
func Seed(db *gorm.DB) error {
	return database.WithNamedLock(db, seedLockName, 30*time.Second, func() error {
		return seed(db)
	})
}

func seed(db *gorm.DB) error {
	if err := db.Transaction(seedDicts); err != nil {
		return err
	}

	var userCount int64
	if err := db.Model(&User{}).Count(&userCount).Error; err != nil {
		return errorx.Wrap(err)
	}
	// 有用户说明初始化过了，什么都不做：在界面上删掉的演示账号不会在重启后又回来
	if userCount > 0 {
		return nil
	}

	// 用户表是空的，但角色和菜单可能还在（比如手工清过表）。这两张表按原样沿用：
	// 角色编码有唯一索引，重复插入会直接失败；菜单没有唯一键，重复插入会得到两棵一样的树。
	return db.Transaction(func(tx *gorm.DB) error {
		adminRole := &Role{Name: "超级管理员", Code: auth.SuperAdminRole, Status: StatusEnabled, Sort: 1,
			Remark: "内置角色，拥有全部权限"}
		viewerRole := &Role{Name: "访客", Code: "viewer", Status: StatusEnabled, Sort: 2,
			Remark: "演示用，只能查看，不能修改"}
		adminCreated, err := ensureRole(tx, adminRole)
		if err != nil {
			return err
		}
		viewerCreated, err := ensureRole(tx, viewerRole)
		if err != nil {
			return err
		}

		// all 是全部菜单（含按钮），navigable 只有目录和菜单
		var all, navigable []Menu
		var menuCount int64
		if err := tx.Model(&Menu{}).Count(&menuCount).Error; err != nil {
			return err
		}
		if menuCount == 0 {
			for i, top := range menuTree {
				if err := insertMenuSeed(tx, top, 0, int64(i+1), &all, &navigable); err != nil {
					return err
				}
			}
		} else if err := tx.Order("sort ASC, id ASC").Find(&all).Error; err != nil {
			return err
		} else {
			for i := range all {
				if isOpenToViewer(&all[i]) {
					navigable = append(navigable, all[i])
				}
			}
		}

		password, err := HashPassword(DefaultPassword)
		if err != nil {
			return err
		}
		admin := User{Username: "admin", Password: password, Nickname: "超级管理员",
			Status: StatusEnabled, Remark: "内置的超级管理员"}
		demo := User{Username: "demo", Password: password, Nickname: "演示账号",
			Status: StatusEnabled, Remark: "只有查看权限，用来演示按钮级权限"}
		if err := tx.Create(&admin).Error; err != nil {
			return err
		}
		if err := tx.Create(&demo).Error; err != nil {
			return err
		}
		adminRoles, viewerRoles := []Role{*adminRole}, []Role{*viewerRole}
		if err := tx.Model(&admin).Association("Roles").Append(&adminRoles); err != nil {
			return err
		}
		if err := tx.Model(&demo).Association("Roles").Append(&viewerRoles); err != nil {
			return err
		}

		// 超级管理员绑定全部菜单，访客只绑定目录和菜单，没有按钮，也不包括只有管理员才看的页面。
		// 只给这次新建的角色绑定，表里原有的角色保留它自己的菜单配置。
		if adminCreated {
			if err := tx.Model(adminRole).Association("Menus").Replace(&all); err != nil {
				return err
			}
		}
		if viewerCreated {
			if err := tx.Model(viewerRole).Association("Menus").Replace(&navigable); err != nil {
				return err
			}
		}
		return nil
	})
}

// ensureRole 按编码找到角色，找不到才创建，返回这个角色是不是这次新建的。
// 不用 FirstOrCreate：它会把结构体里所有非零字段都当成查询条件。
func ensureRole(tx *gorm.DB, role *Role) (bool, error) {
	err := tx.Where("code = ?", role.Code).First(role).Error
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	return true, tx.Create(role).Error
}

// menuSeed 描述一个菜单节点、它下面的按钮权限和子菜单。
type menuSeed struct {
	menu Menu
	// buttons 是挂在这个菜单下的按钮：显示名称、权限码
	buttons [][2]string
	// children 是子菜单
	children []*menuSeed
}

// adminOnlyPermissions 列出只有管理员才该看到的页面：权限码以这些开头的菜单不会分给访客角色。
// 例如操作日志，里面有所有用户的操作记录和登录 IP；字典管理改的是全局配置。
//
// 按权限码判断，而不是在下面的种子数据上打标记：菜单已经在表里时，初始化拿不到种子数据上的标记。
var adminOnlyPermissions = []string{"system:log:", "system:dict:"}

// isOpenToViewer 判断一个菜单要不要分给访客角色：目录和菜单才算，按钮不算，只有管理员才看的页面也不算。
func isOpenToViewer(menu *Menu) bool {
	if menu.Type == MenuTypeButton {
		return false
	}
	for _, prefix := range adminOnlyPermissions {
		if strings.HasPrefix(menu.Permission, prefix) {
			return false
		}
	}
	return true
}

// menuTree 是初始菜单。顶级菜单的 path 是绝对路径（如 /system），
// 子菜单的 path 是相对路径（如 user），前端拼成 /system/user；
// component 是前端 src/views 下的组件路径，不带后缀。
var menuTree = []*menuSeed{
	{
		menu: Menu{Name: "首页", Path: "/dashboard", Component: "dashboard/index", Type: MenuTypeMenu, Icon: "HomeFilled"},
	},
	{
		menu: Menu{Name: "系统管理", Path: "/system", Type: MenuTypeDir, Icon: "Setting"},
		children: []*menuSeed{
			{
				menu: Menu{Name: "用户管理", Path: "user", Component: "system/user/index", Type: MenuTypeMenu,
					Permission: "system:user:list", Icon: "User"},
				buttons: [][2]string{
					{"新增用户", "system:user:create"},
					{"编辑用户", "system:user:update"},
					{"删除用户", "system:user:delete"},
					{"启用禁用", "system:user:status"},
					{"重置密码", "system:user:password"},
				},
			},
			{
				menu: Menu{Name: "角色管理", Path: "role", Component: "system/role/index", Type: MenuTypeMenu,
					Permission: "system:role:list", Icon: "UserFilled"},
				buttons: [][2]string{
					{"新增角色", "system:role:create"},
					{"编辑角色", "system:role:update"},
					{"删除角色", "system:role:delete"},
				},
			},
			{
				menu: Menu{Name: "菜单管理", Path: "menu", Component: "system/menu/index", Type: MenuTypeMenu,
					Permission: "system:menu:list", Icon: "Menu"},
				buttons: [][2]string{
					{"新增菜单", "system:menu:create"},
					{"编辑菜单", "system:menu:update"},
					{"删除菜单", "system:menu:delete"},
				},
			},
			{
				// 改的是全局配置，只给管理员看，见 adminOnlyPermissions
				menu: Menu{Name: "字典管理", Path: "dict", Component: "system/dict/index", Type: MenuTypeMenu,
					Permission: "system:dict:list", Icon: "Collection"},
				buttons: [][2]string{
					{"新增字典", "system:dict:create"},
					{"编辑字典", "system:dict:update"},
					{"删除字典", "system:dict:delete"},
				},
			},
			{
				// 日志里有所有用户的操作记录和登录 IP，只给管理员看，见 adminOnlyPermissions
				menu: Menu{Name: "操作日志", Path: "log", Component: "system/log/index", Type: MenuTypeMenu,
					Permission: "system:log:list", Icon: "List"},
				buttons: [][2]string{
					{"清理日志", "system:log:clear"},
				},
			},
		},
	},
	{
		menu: Menu{Name: "示例", Path: "/example", Type: MenuTypeDir, Icon: "Document"},
		children: []*menuSeed{
			{
				menu: Menu{Name: "文章管理", Path: "article", Component: "example/article/index", Type: MenuTypeMenu,
					Permission: "example:article:list", Icon: "Tickets"},
				buttons: [][2]string{
					{"新增文章", "example:article:create"},
					{"编辑文章", "example:article:update"},
					{"删除文章", "example:article:delete"},
				},
			},
		},
	},
}

// insertMenuSeed 递归插入菜单节点：先插入自己拿到自增 ID，再插入按钮和子菜单。
// 排序值取同级里的顺序。
func insertMenuSeed(tx *gorm.DB, seed *menuSeed, parentID uint64, sort int64, all, navigable *[]Menu) error {
	menu := seed.menu
	menu.ParentID = parentID
	menu.Sort = sort
	menu.Status = StatusEnabled
	if err := tx.Create(&menu).Error; err != nil {
		return err
	}
	*all = append(*all, menu)
	if isOpenToViewer(&menu) {
		*navigable = append(*navigable, menu)
	}

	for i, button := range seed.buttons {
		row := Menu{
			ParentID:   menu.ID,
			Name:       button[0],
			Type:       MenuTypeButton,
			Permission: button[1],
			Sort:       int64(i + 1),
			Status:     StatusEnabled,
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		*all = append(*all, row)
	}

	for i, child := range seed.children {
		if err := insertMenuSeed(tx, child, menu.ID, int64(i+1), all, navigable); err != nil {
			return err
		}
	}
	return nil
}

// dictSeed 描述一个字典类型和它下面的字典项。
type dictSeed struct {
	typ DictType
	// items 是字典项：显示名称、键值、标签样式
	items [][3]string
}

// dictSeeds 是内置的字典。前端页面按编码取用（见 frontend/src/types/index.ts 的 DICT_CODE），
// 所以编码定下之后不要改；显示名称和标签样式可以在界面上随时调整，各个页面会跟着变。
// 页面在字典缺失时有写死的文案兜底，所以已有部署升级上来时这些字典不存在也不会出问题。
var dictSeeds = []dictSeed{
	{
		typ:   DictType{Code: "sys_normal_disable", Name: "通用启停", Remark: "各个管理页通用的启用 / 停用状态"},
		items: [][3]string{{"启用", "1", "success"}, {"禁用", "0", "info"}},
	},
	{
		typ:   DictType{Code: "sys_user_status", Name: "用户状态"},
		items: [][3]string{{"启用", "1", "success"}, {"禁用", "0", "danger"}},
	},
	{
		typ:   DictType{Code: "sys_menu_type", Name: "菜单类型"},
		items: [][3]string{{"目录", "1", "primary"}, {"菜单", "2", "success"}, {"按钮", "3", "info"}},
	},
	{
		typ:   DictType{Code: "sys_operation_result", Name: "操作结果"},
		items: [][3]string{{"成功", "1", "success"}, {"失败", "2", "danger"}},
	},
	{
		typ:   DictType{Code: "sys_article_status", Name: "文章状态"},
		items: [][3]string{{"已发布", "1", "success"}, {"草稿", "0", "info"}},
	},
}

// seedDicts 在字典表为空时写入内置字典，排序值取书写顺序。
// 表里已经有字典时什么都不做：在界面上增删改过的字典不会被覆盖。
func seedDicts(tx *gorm.DB) error {
	var count int64
	if err := tx.Model(&DictType{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	for _, seed := range dictSeeds {
		typ := seed.typ
		typ.Status = StatusEnabled
		if err := tx.Create(&typ).Error; err != nil {
			return err
		}
		for i, item := range seed.items {
			row := DictItem{TypeCode: typ.Code, Label: item[0], Value: item[1], TagType: item[2],
				Sort: int64(i + 1), Status: StatusEnabled}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// seedDictCounts 数出内置字典一共有多少个类型、多少个字典项。
func seedDictCounts() (types, items int) {
	types = len(dictSeeds)
	for _, seed := range dictSeeds {
		items += len(seed.items)
	}
	return types, items
}
