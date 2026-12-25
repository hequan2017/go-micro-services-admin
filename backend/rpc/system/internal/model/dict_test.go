package model

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
)

// 字典：类型和字典项的增删改查、唯一键、排序、启停过滤。
func TestDict(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	types := NewDictTypeModel(db)
	items := NewDictItemModel(db)
	enabled, disabled := StatusEnabled, StatusDisabled

	// 类型：编码唯一。状态要显式给：列上没有默认值，不给就是停用
	color := &DictType{Code: "test_color", Name: "颜色", Status: enabled, Remark: "测试用"}
	if err := types.Insert(ctx, color); err != nil {
		t.Fatalf("新增字典类型失败: %v", err)
	}
	if err := types.Insert(ctx, &DictType{Code: "test_color", Name: "重复的编码"}); !isCode(err, errorx.CodeAlreadyExists) {
		t.Errorf("重复的字典编码：err = %v，想要已存在", err)
	}
	hidden := &DictType{Code: "test_hidden", Name: "停用的字典", Status: disabled}
	if err := types.Insert(ctx, hidden); err != nil {
		t.Fatalf("新增停用的字典类型失败: %v", err)
	}
	if err := types.Insert(ctx, &DictType{Code: "test_other", Name: "另一个字典", Status: enabled}); err != nil {
		t.Fatalf("新增字典类型失败: %v", err)
	}

	// 字典项：同一个类型下键值唯一，不同类型之间可以重复
	add := func(typ, label, value string, sort int64, status uint32) *DictItem {
		t.Helper()
		item := &DictItem{TypeCode: typ, Label: label, Value: value, Sort: sort, Status: status}
		if err := items.Insert(ctx, item); err != nil {
			t.Fatalf("新增字典项失败: %v", err)
		}
		return item
	}
	red := add("test_color", "红", "red", 3, enabled)
	green := add("test_color", "绿", "green", 1, enabled)
	blue := add("test_color", "蓝", "blue", 2, enabled)
	add("test_hidden", "看不见", "x", 1, enabled)
	add("test_other", "另一种红", "red", 1, enabled)
	add("test_other", "看不见的", "y", 2, disabled)
	if err := items.Insert(ctx, &DictItem{TypeCode: "test_color", Label: "又一种红", Value: "red"}); !isCode(err, errorx.CodeAlreadyExists) {
		t.Errorf("同一个字典下重复的键值：err = %v，想要已存在", err)
	}

	// 类型列表：按创建先后排列，带字典项的数量
	got, total, err := types.List(ctx, DictTypeQuery{Limit: 10})
	if err != nil || total != 3 || len(got) != 3 {
		t.Fatalf("List = %d 条（total %d，err %v），想要 3", len(got), total, err)
	}
	wantCounts := map[string]int64{"test_color": 3, "test_hidden": 1, "test_other": 2}
	for i, typ := range got {
		if i > 0 && got[i-1].ID >= typ.ID {
			t.Errorf("字典类型没有按创建先后排列：%d 排在 %d 后面", typ.ID, got[i-1].ID)
		}
		if typ.ItemCount != wantCounts[typ.Code] {
			t.Errorf("%s 的字典项数量 = %d，想要 %d", typ.Code, typ.ItemCount, wantCounts[typ.Code])
		}
	}
	// 筛选和分页
	got, total, err = types.List(ctx, DictTypeQuery{Keyword: "颜色", Limit: 10})
	if err != nil || total != 1 || len(got) != 1 || got[0].Code != "test_color" {
		t.Errorf("按名称筛选 = %d 条（total %d，err %v），想要颜色那一条", len(got), total, err)
	}
	got, total, err = types.List(ctx, DictTypeQuery{Keyword: "hidden", Limit: 10})
	if err != nil || total != 1 || len(got) != 1 || got[0].Code != "test_hidden" {
		t.Errorf("按编码筛选 = %d 条（total %d，err %v），想要 test_hidden 那一条", len(got), total, err)
	}
	got, total, err = types.List(ctx, DictTypeQuery{Status: &disabled, Limit: 10})
	if err != nil || total != 1 || len(got) != 1 || got[0].Code != "test_hidden" {
		t.Errorf("只看停用 = %d 条（total %d，err %v），想要 test_hidden 那一条", len(got), total, err)
	}
	got, total, err = types.List(ctx, DictTypeQuery{Offset: 1, Limit: 2})
	if err != nil || total != 3 || len(got) != 2 || got[0].ID != hidden.ID {
		t.Errorf("分页 Offset 1 Limit 2 = %d 条（total %d，err %v，第一条 %d），想要 2 条、第一条是 %d",
			len(got), total, err, got[0].ID, hidden.ID)
	}

	// 字典项列表：按排序值升序
	list, err := items.List(ctx, "test_color")
	if err != nil || len(list) != 3 {
		t.Fatalf("test_color 的字典项 = %d 条（err %v），想要 3", len(list), err)
	}
	if got := []string{list[0].Value, list[1].Value, list[2].Value}; !slices.Equal(got, []string{"green", "blue", "red"}) {
		t.Errorf("字典项顺序 = %v，想要按排序值 [green blue red]", got)
	}
	if list, err = items.List(ctx, "no_such_dict"); err != nil || len(list) != 0 {
		t.Errorf("不存在的字典返回了 %d 条（err %v），想要 0", len(list), err)
	}

	// 页面取数据：停用的类型整体不返回，停用的字典项不返回，不认识的编码忽略，每个类型内部按排序值排
	data, err := items.FindEnabledByCodes(ctx, []string{"test_hidden", "no_such", "test_color", "test_other"})
	if err != nil {
		t.Fatalf("FindEnabledByCodes 失败: %v", err)
	}
	gotValues := map[string][]string{}
	for _, item := range data {
		gotValues[item.TypeCode] = append(gotValues[item.TypeCode], item.Value)
	}
	want := map[string][]string{"test_color": {"green", "blue", "red"}, "test_other": {"red"}}
	if len(data) != 4 || !slices.Equal(gotValues["test_color"], want["test_color"]) ||
		!slices.Equal(gotValues["test_other"], want["test_other"]) {
		t.Errorf("字典数据 = %v，想要 %v", gotValues, want)
	}
	if _, has := gotValues["test_hidden"]; has {
		t.Error("停用的字典类型不应该出现在字典数据里")
	}
	if data, err = items.FindEnabledByCodes(ctx, nil); err != nil || data != nil {
		t.Errorf("不传编码时 = %v（err %v），想要什么都没有", data, err)
	}

	// 修改字典项：名称、键值、样式、排序、状态都会保存，停用（状态是 0）也能存下来
	green.Label, green.Value, green.TagType, green.Sort, green.Status = "绿色", "green2", "success", 9, disabled
	if err := items.Update(ctx, green); err != nil {
		t.Fatalf("修改字典项失败: %v", err)
	}
	if stored, err := items.FindById(ctx, green.ID); err != nil || stored.Label != "绿色" || stored.Value != "green2" ||
		stored.TagType != "success" || stored.Sort != 9 || stored.Status != disabled {
		t.Errorf("修改后的字典项 = %+v（err %v），和写入的不一样", stored, err)
	}
	if err := items.Update(ctx, &DictItem{ID: blue.ID, TypeCode: blue.TypeCode, Label: "蓝", Value: "red", Status: enabled}); !isCode(err, errorx.CodeAlreadyExists) {
		t.Errorf("把键值改成已有的：err = %v，想要已存在", err)
	}
	// 停用的字典项不再返回
	if data, err = items.FindEnabledByCodes(ctx, []string{"test_color"}); err != nil || len(data) != 2 {
		t.Errorf("停用一个字典项之后返回 %d 条（err %v），想要 2", len(data), err)
	}

	// 修改类型：名称、状态、备注会保存，编码不会被改
	color.Name, color.Status, color.Remark, color.Code = "颜色改了", disabled, "改过了", "changed_code"
	if err := types.Update(ctx, color); err != nil {
		t.Fatalf("修改字典类型失败: %v", err)
	}
	if stored, err := types.FindById(ctx, color.ID); err != nil || stored.Code != "test_color" ||
		stored.Name != "颜色改了" || stored.Status != disabled || stored.Remark != "改过了" {
		t.Errorf("修改后的字典类型 = %+v（err %v），想要编码不变、其余都改了", stored, err)
	}
	// 停用的类型整体不返回
	if data, err = items.FindEnabledByCodes(ctx, []string{"test_color"}); err != nil || len(data) != 0 {
		t.Errorf("停用一个字典之后返回 %d 条（err %v），想要 0", len(data), err)
	}

	// 判重：按编码、按键值，都能排除自己
	if ok, err := types.ExistsByCode(ctx, "test_color", 0); err != nil || !ok {
		t.Errorf("ExistsByCode = %v（err %v），想要 true", ok, err)
	}
	if ok, err := types.ExistsByCode(ctx, "test_color", color.ID); err != nil || ok {
		t.Errorf("ExistsByCode 排除自己 = %v（err %v），想要 false", ok, err)
	}
	if ok, err := items.ExistsValue(ctx, "test_color", "blue", 0); err != nil || !ok {
		t.Errorf("ExistsValue = %v（err %v），想要 true", ok, err)
	}
	if ok, err := items.ExistsValue(ctx, "test_color", "blue", blue.ID); err != nil || ok {
		t.Errorf("ExistsValue 排除自己 = %v（err %v），想要 false", ok, err)
	}
	if ok, err := items.ExistsValue(ctx, "test_other", "blue", 0); err != nil || ok {
		t.Errorf("别的字典里的键值 = %v（err %v），想要 false", ok, err)
	}

	// 删除
	if err := items.Delete(ctx, red.ID); err != nil {
		t.Fatalf("删除字典项失败: %v", err)
	}
	if _, err := items.FindById(ctx, red.ID); !errors.Is(err, errorx.ErrNotFound) {
		t.Errorf("删除之后再查：err = %v，想要不存在", err)
	}
	if err := types.Delete(ctx, color.ID); err != nil {
		t.Fatalf("删除字典类型失败: %v", err)
	}
	if _, err := types.FindById(ctx, color.ID); !errors.Is(err, errorx.ErrNotFound) {
		t.Errorf("删除之后再查：err = %v，想要不存在", err)
	}
	if _, err := types.FindByCode(ctx, "test_color"); !errors.Is(err, errorx.ErrNotFound) {
		t.Errorf("按编码查已经删除的字典：err = %v，想要不存在", err)
	}
}
