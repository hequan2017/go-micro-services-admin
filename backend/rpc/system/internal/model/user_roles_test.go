package model

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// roleCodes 返回用户的角色编码，按返回的顺序。
func roleCodes(user *User) []string {
	codes := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		codes = append(codes, role.Code)
	}
	return codes
}

// countQueries 从现在开始统计执行的查询语句条数。
// 数据库和应用不在同一个网络时每条 SQL 都是一次往返，所以这里把条数固定下来，防止以后又改回多条查询的写法。
func countQueries(t *testing.T, db *gorm.DB) *int {
	t.Helper()
	n := 0
	err := db.Callback().Query().After("gorm:query").Register("test:count_queries", func(*gorm.DB) { n++ })
	if err != nil {
		t.Fatalf("注册查询计数回调失败: %v", err)
	}
	return &n
}

// 查询用户时带上的角色：排序要稳定，各用户只能拿到自己的角色，并且只多用一条 SQL。
func TestUserRolesLoadedWithUsers(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	roleModel, userModel := NewRoleModel(db), NewUserModel(db)

	// 排序值和创建顺序相反；中间两个排序值相同，靠 ID 分先后
	roles := []Role{
		{Name: "排序靠后", Code: "r_late", Status: StatusEnabled, Sort: 9},
		{Name: "排序靠前", Code: "r_early", Status: StatusEnabled, Sort: 1},
		{Name: "并列甲", Code: "r_twin_a", Status: StatusEnabled, Sort: 5},
		{Name: "并列乙", Code: "r_twin_b", Status: StatusDisabled, Sort: 5},
	}
	for i := range roles {
		if err := roleModel.Insert(ctx, &roles[i], nil); err != nil {
			t.Fatalf("新增角色失败: %v", err)
		}
	}

	users := []*User{
		{Username: "none", Password: "x", Status: StatusEnabled},
		{Username: "one", Password: "x", Status: StatusEnabled},
		{Username: "many", Password: "x", Status: StatusEnabled},
	}
	// 分别：没有角色、一个角色、四个角色（含一个被禁用的，照旧带出来，由调用方决定要不要过滤）
	bindings := [][]Role{nil, {roles[0]}, roles}
	for i, user := range users {
		if err := userModel.Insert(ctx, user, bindings[i]); err != nil {
			t.Fatalf("新增用户 %s 失败: %v", user.Username, err)
		}
	}

	queries := countQueries(t, db)

	// ---- FindById ----
	got, err := userModel.FindById(ctx, users[2].ID)
	if err != nil {
		t.Fatalf("FindById 失败: %v", err)
	}
	if want := []string{"r_early", "r_twin_a", "r_twin_b", "r_late"}; !slices.Equal(roleCodes(got), want) {
		t.Errorf("FindById 的角色顺序 = %v，想要 %v", roleCodes(got), want)
	}
	if *queries != 2 {
		t.Errorf("FindById 执行了 %d 条查询，想要 2 条（用户一条、角色一条）", *queries)
	}

	// 没有角色的用户得到空列表，不是 nil
	none, err := userModel.FindById(ctx, users[0].ID)
	if err != nil {
		t.Fatalf("FindById（没有角色的用户）失败: %v", err)
	}
	if none.Roles == nil || len(none.Roles) != 0 {
		t.Errorf("没有角色的用户 Roles = %#v，想要空的非 nil 列表", none.Roles)
	}

	// 不存在的 ID
	if _, err := userModel.FindById(ctx, 1<<40); !errors.Is(err, errorx.ErrNotFound) {
		t.Errorf("查一个不存在的用户，错误 = %v，想要记录不存在", err)
	}

	// ---- List：列表是 ID 倒序，每个用户只带自己的角色 ----
	*queries = 0
	list, total, err := userModel.List(ctx, UserQuery{Limit: 10})
	if err != nil || total != 3 || len(list) != 3 {
		t.Fatalf("List = %d 条 / 共 %d（err = %v），想要 3 条", len(list), total, err)
	}
	if *queries != 3 {
		t.Errorf("List 执行了 %d 条查询，想要 3 条（总数、当前页、角色各一条）", *queries)
	}
	want := map[string][]string{
		"none": {},
		"one":  {"r_late"},
		"many": {"r_early", "r_twin_a", "r_twin_b", "r_late"},
	}
	for _, user := range list {
		if !slices.Equal(roleCodes(user), want[user.Username]) {
			t.Errorf("List 里 %s 的角色 = %v，想要 %v", user.Username, roleCodes(user), want[user.Username])
		}
	}

	// ---- 翻页：角色不会串到别的页 ----
	*queries = 0
	page, _, err := userModel.List(ctx, UserQuery{Offset: 1, Limit: 1})
	if err != nil || len(page) != 1 {
		t.Fatalf("第二页 = %d 条（err = %v），想要 1 条", len(page), err)
	}
	if page[0].Username != "one" || !slices.Equal(roleCodes(page[0]), []string{"r_late"}) {
		t.Errorf("第二页的用户 = %s，角色 = %v，想要 one带着 r_late", page[0].Username, roleCodes(page[0]))
	}
	if *queries != 3 {
		t.Errorf("翻页时 List 执行了 %d 条查询，想要 3 条", *queries)
	}
}
