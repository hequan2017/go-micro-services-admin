package model

import (
	"context"
	"testing"
)

// 超级管理员的侧边栏走 FindEnabled：不看角色绑定，只排除被隐藏的菜单。
func TestFindEnabled(t *testing.T) {
	db := newTestDB(t)
	mustSeed(t, db)
	ctx := context.Background()
	menus := NewMenuModel(db)
	wantAll, _, _ := seedMenuCounts()

	all, err := menus.FindEnabled(ctx)
	if err != nil || len(all) != wantAll {
		t.Fatalf("种子数据之后 FindEnabled = %d 条（err = %v），想要 %d", len(all), err, wantAll)
	}

	// 隐藏一个页面，它就不在结果里了；没有绑定任何角色的菜单也照常返回
	if err := db.Model(&Menu{}).Where("id = ?", 3).Update("status", StatusDisabled).Error; err != nil {
		t.Fatalf("隐藏菜单失败: %v", err)
	}
	unbound := &Menu{ParentID: 2, Name: "没分配给任何角色", Path: "unbound", Component: "system/unbound/index",
		Type: MenuTypeMenu, Permission: "system:unbound:list", Status: StatusEnabled}
	if err := menus.Insert(ctx, unbound); err != nil {
		t.Fatalf("新增菜单失败: %v", err)
	}

	got, err := menus.FindEnabled(ctx)
	if err != nil || len(got) != wantAll {
		t.Errorf("隐藏一个、新增一个之后 FindEnabled = %d 条（err = %v），想要 %d", len(got), err, wantAll)
	}
	for _, menu := range got {
		if menu.ID == 3 {
			t.Errorf("被隐藏的菜单出现在结果里：%d", menu.ID)
		}
		if menu.Status != StatusEnabled {
			t.Errorf("结果里有不是显示状态的菜单：%d（status = %d）", menu.ID, menu.Status)
		}
	}
}
