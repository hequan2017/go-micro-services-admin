package model

import (
	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// DefaultPassword 是种子账号的初始密码，正式环境请登录后修改。
const DefaultPassword = "123456"

// Seed 在用户表为空时写入初始数据：两个角色、菜单和按钮权限、超级管理员 admin、只有查看权限的 demo。
// 幂等，可以每次启动都调用。之后再要加菜单，直接在界面上操作即可。
func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&User{}).Count(&count).Error; err != nil {
		return errorx.Wrap(err)
	}
	if count > 0 {
		return nil
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		roles := []Role{
			{Name: "超级管理员", Code: auth.SuperAdminRole, Status: StatusEnabled, Sort: 1, Remark: "内置角色，拥有全部权限"},
			{Name: "访客", Code: "viewer", Status: StatusEnabled, Sort: 2, Remark: "演示用，只能查看，不能修改"},
		}
		if err := tx.Create(&roles).Error; err != nil {
			return err
		}

		// all 是全部菜单（含按钮），navigable 只有目录和菜单
		var all, navigable []Menu
		for i, top := range menuTree {
			if err := insertMenuSeed(tx, top, 0, int64(i+1), &all, &navigable); err != nil {
				return err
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

		superAdmins, viewers := roles[:1], roles[1:]
		if err := tx.Model(&admin).Association("Roles").Append(&superAdmins); err != nil {
			return err
		}
		if err := tx.Model(&demo).Association("Roles").Append(&viewers); err != nil {
			return err
		}
		// 超级管理员绑定全部菜单，访客只绑定目录和菜单，没有按钮
		if err := tx.Model(&roles[0]).Association("Menus").Replace(&all); err != nil {
			return err
		}
		return tx.Model(&roles[1]).Association("Menus").Replace(&navigable)
	})
	return errorx.Wrap(err)
}

// menuSeed 描述一个菜单节点、它下面的按钮权限和子菜单。
type menuSeed struct {
	menu Menu
	// buttons 是挂在这个菜单下的按钮：显示名称、权限码
	buttons [][2]string
	// children 是子菜单
	children []*menuSeed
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
	if menu.Type != MenuTypeButton {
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
