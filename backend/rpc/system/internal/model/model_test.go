package model

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	gosqlmysql "github.com/go-sql-driver/mysql"
	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"gorm.io/gorm"
)

// 这一层的测试需要真实的 MySQL：种子数据、事务里的加锁复查、关联查询都不是单测能模拟的。
// 默认跳过；要跑的话把 GOMS_TEST_DSN 指向一个可以随便写的库：
//
//	GOMS_TEST_DSN='root:pass@tcp(127.0.0.1:3306)/goms_test_system' go test ./rpc/system/internal/model/...
//
// 库不存在会自动创建。测试会清空里面的表，所以库名必须以 goms_test_ 开头。

// newTestDB 连接测试库并清空全部表。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("GOMS_TEST_DSN")
	if dsn == "" {
		t.Skip("没有设置 GOMS_TEST_DSN，跳过需要 MySQL 的测试")
	}
	cfg, err := gosqlmysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("GOMS_TEST_DSN 不是合法的 DSN: %v", err)
	}
	if !strings.HasPrefix(cfg.DBName, "goms_test_") {
		t.Fatalf("为了防止误删数据，GOMS_TEST_DSN 里的库名必须以 goms_test_ 开头，现在是 %q", cfg.DBName)
	}

	db := database.MustConnect(database.DatabaseConf{DataSource: dsn}, &Role{}, &Menu{}, &User{}, &OperationLog{})
	// 先用种子数据把表都建出来，再清空
	mustSeed(t, db)
	if err := db.Exec("DROP TABLE IF EXISTS user_roles, role_menus, users, roles, menus, operation_logs").Error; err != nil {
		t.Fatalf("清空测试库失败: %v", err)
	}
	// 先迁移被引用的表（roles、menus），再迁移带关联表的 users
	if err := db.AutoMigrate(&Role{}, &Menu{}, &User{}, &OperationLog{}); err != nil {
		t.Fatalf("重建表结构失败: %v", err)
	}
	// 每个测试都自己开一个连接池，用完就关，免得连接越积越多
	t.Cleanup(func() {
		if pool, err := db.DB(); err == nil {
			pool.Close()
		}
	})
	return db
}

func mustSeed(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := Seed(db); err != nil {
		t.Fatalf("Seed 返回错误: %v", err)
	}
}

// seedMenuCounts 数出种子数据里一共有多少菜单、其中多少是目录和菜单、多少会分给访客角色
// （只有管理员才看的页面不分给访客）。
func seedMenuCounts() (all, navigable, viewer int) {
	var walk func(seeds []*menuSeed)
	walk = func(seeds []*menuSeed) {
		for _, seed := range seeds {
			all++
			if seed.menu.Type != MenuTypeButton {
				navigable++
			}
			if isOpenToViewer(&seed.menu) {
				viewer++
			}
			all += len(seed.buttons)
			walk(seed.children)
		}
	}
	walk(menuTree)
	return all, navigable, viewer
}

func countRows(t *testing.T, db *gorm.DB, value any) int64 {
	t.Helper()
	var count int64
	if err := db.Model(value).Count(&count).Error; err != nil {
		t.Fatalf("统计 %T 失败: %v", value, err)
	}
	return count
}

func countEnabledSuperAdmins(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	count, err := NewUserModel(db).CountEnabledByRoleCode(context.Background(), auth.SuperAdminRole, 0)
	if err != nil {
		t.Fatalf("统计超级管理员失败: %v", err)
	}
	return count
}

func TestSeedRepeatable(t *testing.T) {
	db := newTestDB(t)
	wantMenus, wantNavigable, wantViewer := seedMenuCounts()

	expectCounts := func(step string) {
		t.Helper()
		users := countRows(t, db, &User{})
		roles := countRows(t, db, &Role{})
		menus := countRows(t, db, &Menu{})
		if users != 2 || roles != 2 || menus != int64(wantMenus) {
			t.Fatalf("%s之后：用户 %d、角色 %d、菜单 %d，想要 2、2、%d", step, users, roles, menus, wantMenus)
		}
	}

	mustSeed(t, db)
	expectCounts("空库初始化")

	// 再执行一次什么都不变
	mustSeed(t, db)
	expectCounts("重复执行")

	// 只清空用户表：角色还在，以前会因为角色编码重复而启动失败
	if err := db.Exec("DELETE FROM users").Error; err != nil {
		t.Fatalf("清空用户表失败: %v", err)
	}
	mustSeed(t, db)
	expectCounts("清空用户表之后")

	// 改过的密码不会被种子数据覆盖
	if err := db.Exec("UPDATE users SET password = 'changed' WHERE username = 'admin'").Error; err != nil {
		t.Fatalf("修改密码失败: %v", err)
	}
	mustSeed(t, db)
	var password string
	if err := db.Model(&User{}).Where("username = ?", "admin").Pluck("password", &password).Error; err != nil {
		t.Fatalf("读取密码失败: %v", err)
	}
	if password != "changed" {
		t.Error("已经有用户时 Seed 不应该改动已有的账号")
	}

	// 用户和角色都清空、菜单还在：菜单没有唯一键，以前会插入两份
	if err := db.Exec("DELETE FROM users").Error; err != nil {
		t.Fatalf("清空用户表失败: %v", err)
	}
	if err := db.Exec("DELETE FROM roles").Error; err != nil {
		t.Fatalf("清空角色表失败: %v", err)
	}
	mustSeed(t, db)
	expectCounts("清空用户和角色之后")

	// 新建的角色沿用表里已有的菜单
	var adminMenus, viewerMenus int64
	countRoleMenus := func(code string) int64 {
		var count int64
		err := db.Table("role_menus AS rm").
			Joins("JOIN roles AS r ON r.id = rm.role_id").
			Where("r.code = ?", code).
			Count(&count).Error
		if err != nil {
			t.Fatalf("统计 %s 的菜单失败: %v", code, err)
		}
		return count
	}
	adminMenus, viewerMenus = countRoleMenus(auth.SuperAdminRole), countRoleMenus("viewer")
	// 访客拿到的比目录和菜单的总数少一个：操作日志只给管理员
	if adminMenus != int64(wantMenus) || viewerMenus != int64(wantViewer) || wantViewer != wantNavigable-1 {
		t.Errorf("超级管理员绑定 %d 个菜单（想要 %d），访客绑定 %d 个（想要 %d）",
			adminMenus, wantMenus, viewerMenus, wantViewer)
	}
}

func TestSuperAdminGuard(t *testing.T) {
	db := newTestDB(t)
	mustSeed(t, db)
	ctx := context.Background()
	users := NewUserModel(db)

	var adminRole, viewerRole Role
	if err := db.Where("code = ?", auth.SuperAdminRole).First(&adminRole).Error; err != nil {
		t.Fatalf("找不到超级管理员角色: %v", err)
	}
	if err := db.Where("code = ?", "viewer").First(&viewerRole).Error; err != nil {
		t.Fatalf("找不到访客角色: %v", err)
	}
	admin, err := users.FindByUsername(ctx, "admin")
	if err != nil {
		t.Fatalf("找不到 admin: %v", err)
	}

	// admin 是唯一的超级管理员：不能禁用、删除、降级
	if err := users.UpdateStatus(ctx, admin.ID, StatusDisabled); !errors.Is(err, ErrLastSuperAdmin) {
		t.Errorf("禁用最后一个超级管理员：err = %v，想要 ErrLastSuperAdmin", err)
	}
	if err := users.Delete(ctx, admin.ID); !errors.Is(err, ErrLastSuperAdmin) {
		t.Errorf("删除最后一个超级管理员：err = %v，想要 ErrLastSuperAdmin", err)
	}
	if err := users.Update(ctx, admin, []Role{viewerRole}); !errors.Is(err, ErrLastSuperAdmin) {
		t.Errorf("降级最后一个超级管理员：err = %v，想要 ErrLastSuperAdmin", err)
	}
	// 事务都回滚了，admin 原样保留
	if got := countEnabledSuperAdmins(t, db); got != 1 {
		t.Errorf("被拦下的操作不应该生效：启用的超级管理员 = %d，想要 1", got)
	}

	// 再来一个超级管理员 second，先把它禁用。之后它可以被降级、删除：
	// 以前会把它误判成"最后一个"，明明 admin 还启着，却怎么也清理不掉
	second := &User{Username: "second", Password: "x", Nickname: "第二个超级管理员", Status: StatusEnabled}
	if err := users.Insert(ctx, second, []Role{adminRole}); err != nil {
		t.Fatalf("新增用户失败: %v", err)
	}
	if err := users.UpdateStatus(ctx, second.ID, StatusDisabled); err != nil {
		t.Fatalf("禁用 second 失败: %v", err)
	}
	if err := users.Update(ctx, second, []Role{viewerRole}); err != nil {
		t.Errorf("降级一个已经禁用的超级管理员：err = %v，想要 nil", err)
	}
	if err := users.Delete(ctx, second.ID); err != nil {
		t.Errorf("删除一个已经禁用的超级管理员：err = %v，想要 nil", err)
	}

	// 普通用户不受影响
	plain := &User{Username: "plain", Password: "x", Nickname: "普通用户", Status: StatusEnabled}
	if err := users.Insert(ctx, plain, []Role{viewerRole}); err != nil {
		t.Fatalf("新增用户失败: %v", err)
	}
	if err := users.UpdateStatus(ctx, plain.ID, StatusDisabled); err != nil {
		t.Errorf("禁用普通用户：err = %v，想要 nil", err)
	}
	if err := users.Delete(ctx, plain.ID); err != nil {
		t.Errorf("删除普通用户：err = %v，想要 nil", err)
	}
}

// 两个超级管理员同时互相禁用：写入前的检查两边都能通过，靠事务里的加锁复查兜底。
func TestSuperAdminGuardConcurrent(t *testing.T) {
	db := newTestDB(t)
	mustSeed(t, db)
	ctx := context.Background()
	users := NewUserModel(db)

	var adminRole Role
	if err := db.Where("code = ?", auth.SuperAdminRole).First(&adminRole).Error; err != nil {
		t.Fatalf("找不到超级管理员角色: %v", err)
	}
	// 让这两个成为系统里仅有的启用的超级管理员
	builtIn, err := users.FindByUsername(ctx, "admin")
	if err != nil {
		t.Fatalf("找不到 admin: %v", err)
	}
	first := &User{Username: "first", Password: "x", Nickname: "第一个", Status: StatusEnabled}
	second := &User{Username: "second", Password: "x", Nickname: "第二个", Status: StatusEnabled}
	for _, user := range []*User{first, second} {
		if err := users.Insert(ctx, user, []Role{adminRole}); err != nil {
			t.Fatalf("新增用户失败: %v", err)
		}
	}
	if err := users.UpdateStatus(ctx, builtIn.ID, StatusDisabled); err != nil {
		t.Fatalf("禁用 admin 失败: %v", err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, id := range []uint64{first.ID, second.ID} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = users.UpdateStatus(ctx, id, StatusDisabled)
		}()
	}
	wg.Wait()

	if got := countEnabledSuperAdmins(t, db); got != 1 {
		t.Errorf("并发禁用之后启用的超级管理员 = %d，想要 1（errs = %v / %v）", got, errs[0], errs[1])
	}
	// 被挡下的那一个拿到的是清楚的提示，不是服务器内部错误
	for _, err := range errs {
		if err != nil && !errors.Is(err, ErrLastSuperAdmin) {
			t.Errorf("并发禁用的错误 = %v，想要 nil 或 ErrLastSuperAdmin", err)
		}
	}
}

// GORM 新增记录时会把带默认值的零值换成默认值，所以状态字段不能带列默认值：
// 否则"新增一个禁用的用户/角色"存下来是启用的，"新增一个隐藏的目录"存下来是显示的。
func TestInsertKeepsDisabledStatus(t *testing.T) {
	db := newTestDB(t)
	mustSeed(t, db)
	ctx := context.Background()
	users, roles, menus := NewUserModel(db), NewRoleModel(db), NewMenuModel(db)

	var viewerRole Role
	if err := db.Where("code = ?", "viewer").First(&viewerRole).Error; err != nil {
		t.Fatalf("找不到访客角色: %v", err)
	}

	user := &User{Username: "disabled_user", Password: "x", Nickname: "禁用的用户", Status: StatusDisabled}
	if err := users.Insert(ctx, user, []Role{viewerRole}); err != nil {
		t.Fatalf("新增用户失败: %v", err)
	}
	if got, err := users.FindById(ctx, user.ID); err != nil {
		t.Fatalf("读取用户失败: %v", err)
	} else if got.Status != StatusDisabled {
		t.Errorf("新增的禁用用户：status = %d，想要 %d", got.Status, StatusDisabled)
	}

	role := &Role{Name: "停用的角色", Code: "disabled_role", Status: StatusDisabled}
	if err := roles.Insert(ctx, role, nil); err != nil {
		t.Fatalf("新增角色失败: %v", err)
	}
	if got, err := roles.FindById(ctx, role.ID); err != nil {
		t.Fatalf("读取角色失败: %v", err)
	} else if got.Status != StatusDisabled {
		t.Errorf("新增的禁用角色：status = %d，想要 %d", got.Status, StatusDisabled)
	}

	menu := &Menu{Name: "隐藏的目录", Path: "/hidden", Type: MenuTypeDir, Status: StatusDisabled}
	if err := menus.Insert(ctx, menu); err != nil {
		t.Fatalf("新增菜单失败: %v", err)
	}
	if got, err := menus.FindById(ctx, menu.ID); err != nil {
		t.Fatalf("读取菜单失败: %v", err)
	} else if got.Status != StatusDisabled {
		t.Errorf("新增的隐藏菜单：status = %d，想要 %d", got.Status, StatusDisabled)
	}
}

func TestFindPermissionsSkipsDisabledButtons(t *testing.T) {
	db := newTestDB(t)
	mustSeed(t, db)
	ctx := context.Background()
	users, roles, menus := NewUserModel(db), NewRoleModel(db), NewMenuModel(db)

	// 一个只绑定了"用户管理"和它下面"新增用户"的角色
	var page, button Menu
	if err := db.Where("permission = ?", "system:user:list").First(&page).Error; err != nil {
		t.Fatalf("找不到用户管理菜单: %v", err)
	}
	if err := db.Where("permission = ?", "system:user:create").First(&button).Error; err != nil {
		t.Fatalf("找不到新增用户按钮: %v", err)
	}
	role := &Role{Name: "运营", Code: "ops", Status: StatusEnabled}
	if err := roles.Insert(ctx, role, []Menu{page, button}); err != nil {
		t.Fatalf("新增角色失败: %v", err)
	}
	user := &User{Username: "ops_user", Password: "x", Nickname: "运营", Status: StatusEnabled}
	if err := users.Insert(ctx, user, []Role{*role}); err != nil {
		t.Fatalf("新增用户失败: %v", err)
	}

	permsOf := func() []string {
		t.Helper()
		perms, err := users.FindPermissions(ctx, user.ID)
		if err != nil {
			t.Fatalf("FindPermissions 返回错误: %v", err)
		}
		slices.Sort(perms)
		return perms
	}
	if got, want := permsOf(), []string{"system:user:create", "system:user:list"}; !slices.Equal(got, want) {
		t.Fatalf("权限 = %v，想要 %v", got, want)
	}

	// 禁用按钮之后，它代表的权限不再授予
	button.Status = StatusDisabled
	if err := menus.Update(ctx, &button); err != nil {
		t.Fatalf("禁用按钮失败: %v", err)
	}
	if got, want := permsOf(), []string{"system:user:list"}; !slices.Equal(got, want) {
		t.Errorf("禁用按钮之后权限 = %v，想要 %v", got, want)
	}
}
