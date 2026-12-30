package model

import (
	"context"
	"slices"
	"testing"
)

// menuIDs 返回菜单的 ID，排好序，方便整体比较。
func menuIDs(menus []*Menu) []uint64 {
	ids := make([]uint64, 0, len(menus))
	for _, menu := range menus {
		ids = append(ids, menu.ID)
	}
	slices.Sort(ids)
	return ids
}

// insertMenu 新增一个菜单。上级目录要先新增过，它的 ID 才有值，所以逐个来。
func insertMenu(t *testing.T, ctx context.Context, menus *MenuModel, menu *Menu) {
	t.Helper()
	if err := menus.Insert(ctx, menu); err != nil {
		t.Fatalf("新增菜单 %s 失败: %v", menu.Name, err)
	}
}

// 用户的菜单是角色绑定的菜单加上它们的上级目录。上级目录一层一层往上补，每层一条 SQL，没有绑定的菜单不在结果里。
func TestFindByUserFillsAncestors(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	roles, users, menus := NewRoleModel(db), NewUserModel(db), NewMenuModel(db)

	// 三层：根目录 → 子目录 → 页面。角色只绑定最底下的页面
	root := &Menu{Name: "根目录", Path: "/root", Type: MenuTypeDir, Status: StatusEnabled}
	insertMenu(t, ctx, menus, root)
	dir := &Menu{ParentID: root.ID, Name: "子目录", Path: "dir", Type: MenuTypeDir, Status: StatusEnabled}
	insertMenu(t, ctx, menus, dir)
	page := &Menu{ParentID: dir.ID, Name: "页面", Path: "page", Component: "page/index", Type: MenuTypeMenu,
		Permission: "page:list", Status: StatusEnabled}
	insertMenu(t, ctx, menus, page)
	bare := &Menu{Name: "没绑定给任何角色", Path: "/bare", Component: "bare/index", Type: MenuTypeMenu,
		Permission: "bare:list", Status: StatusEnabled}
	insertMenu(t, ctx, menus, bare)

	role := &Role{Name: "菜单测试角色", Code: "r_menu_test", Status: StatusEnabled}
	if err := roles.Insert(ctx, role, []Menu{*page}); err != nil {
		t.Fatalf("新增角色失败: %v", err)
	}
	user := &User{Username: "menu_tester", Password: "x", Status: StatusEnabled}
	if err := users.Insert(ctx, user, []Role{*role}); err != nil {
		t.Fatalf("新增用户失败: %v", err)
	}

	queries := countQueries(t, db)
	got, err := menus.FindByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("FindByUser 失败: %v", err)
	}
	// 页面本身加两层上级目录；没绑定的那个不在
	if want := []uint64{root.ID, dir.ID, page.ID}; !slices.Equal(menuIDs(got), want) {
		t.Errorf("FindByUser 的菜单 ID = %v，想要 %v", menuIDs(got), want)
	}
	// 一条查绑定的菜单，两条逐层往上补目录
	if *queries != 3 {
		t.Errorf("FindByUser 执行了 %d 条查询，想要 3", *queries)
	}
}

// 上级目录被隐藏（status = 0）时查不到它。以前每一轮都会把它再查一遍，要空转到 maxMenuDepth 才停，
// 每次拉用户信息都多跑三十多条一样的 SQL；现在问过一次、没问到就不再问。
func TestFindByUserStopsAtHiddenAncestor(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	roles, users, menus := NewRoleModel(db), NewUserModel(db), NewMenuModel(db)

	hidden := &Menu{Name: "被隐藏的目录", Path: "/hidden", Type: MenuTypeDir, Status: StatusDisabled}
	insertMenu(t, ctx, menus, hidden)
	// 两个页面的父目录是同一个，要去查的 ID 不该重复
	pageA := &Menu{ParentID: hidden.ID, Name: "页面甲", Path: "a", Component: "a/index", Type: MenuTypeMenu,
		Permission: "a:list", Status: StatusEnabled}
	insertMenu(t, ctx, menus, pageA)
	pageB := &Menu{ParentID: hidden.ID, Name: "页面乙", Path: "b", Component: "b/index", Type: MenuTypeMenu,
		Permission: "b:list", Status: StatusEnabled}
	insertMenu(t, ctx, menus, pageB)

	role := &Role{Name: "隐藏目录测试角色", Code: "r_hidden_test", Status: StatusEnabled}
	if err := roles.Insert(ctx, role, []Menu{*pageA, *pageB}); err != nil {
		t.Fatalf("新增角色失败: %v", err)
	}
	user := &User{Username: "hidden_tester", Password: "x", Status: StatusEnabled}
	if err := users.Insert(ctx, user, []Role{*role}); err != nil {
		t.Fatalf("新增用户失败: %v", err)
	}

	queries := countQueries(t, db)
	got, err := menus.FindByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("FindByUser 失败: %v", err)
	}
	// 被隐藏的目录不在结果里，它下面的两个页面照常返回
	if want := []uint64{pageA.ID, pageB.ID}; !slices.Equal(menuIDs(got), want) {
		t.Errorf("FindByUser 的菜单 ID = %v，想要 %v", menuIDs(got), want)
	}
	// 一条查绑定的菜单，一条去问那个被隐藏的目录，问不到就停
	if *queries != 2 {
		t.Errorf("FindByUser 执行了 %d 条查询，想要 2", *queries)
	}
}
