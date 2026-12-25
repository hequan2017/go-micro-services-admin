package model

import (
	"context"
	"slices"
	"testing"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
)

// 首页统计用到三个 Count，个人中心用到 UpdateProfile。
func TestCountAndSelfProfile(t *testing.T) {
	db := newTestDB(t)
	mustSeed(t, db)
	ctx := context.Background()
	users, roles, menus := NewUserModel(db), NewRoleModel(db), NewMenuModel(db)

	// 种子数据是 2 个用户、2 个角色
	wantMenus, _, _ := seedMenuCounts()
	if got, err := users.Count(ctx); err != nil || got != 2 {
		t.Errorf("用户数 = %d, %v，想要 2, <nil>", got, err)
	}
	if got, err := roles.Count(ctx); err != nil || got != 2 {
		t.Errorf("角色数 = %d, %v，想要 2, <nil>", got, err)
	}
	if got, err := menus.Count(ctx); err != nil || got != int64(wantMenus) {
		t.Errorf("菜单数 = %d, %v，想要 %d, <nil>", got, err, wantMenus)
	}

	admin, err := users.FindByUsername(ctx, "admin")
	if err != nil {
		t.Fatalf("找不到 admin: %v", err)
	}
	// 种子里 admin 自带备注，记下原值用来对比
	password, remark := admin.Password, admin.Remark

	// 在结构体上把不该由本人修改的字段也改掉，确认它们不会被写进去
	admin.Nickname, admin.Email = "自己改的", "me@example.com"
	admin.Mobile, admin.Avatar = "13800000000", "/avatar.png"
	admin.Status, admin.Remark, admin.Password = StatusDisabled, "不该被保存", "not-a-hash"
	if err := users.UpdateProfile(ctx, admin); err != nil {
		t.Fatalf("UpdateProfile 返回错误: %v", err)
	}

	got, err := users.FindById(ctx, admin.ID)
	if err != nil {
		t.Fatalf("读取用户失败: %v", err)
	}
	if got.Nickname != "自己改的" || got.Email != "me@example.com" ||
		got.Mobile != "13800000000" || got.Avatar != "/avatar.png" {
		t.Errorf("资料没有保存：昵称 %q，邮箱 %q，手机 %q，头像 %q",
			got.Nickname, got.Email, got.Mobile, got.Avatar)
	}
	if got.Status != StatusEnabled || got.Remark != remark || got.Password != password {
		t.Errorf("UpdateProfile 改动了不该改的字段：status = %d，备注是否被改 = %t，密码是否被改 = %t",
			got.Status, got.Remark != remark, got.Password != password)
	}
	codes := make([]string, 0, len(got.Roles))
	for _, role := range got.Roles {
		codes = append(codes, role.Code)
	}
	if !slices.Contains(codes, auth.SuperAdminRole) {
		t.Errorf("UpdateProfile 之后角色变了：%v", codes)
	}
}
