package convert

import (
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"
)

// DictType 转换字典类型。
func DictType(typ *system.DictType) types.DictType {
	return types.DictType{
		Id:        typ.Id,
		Code:      typ.Code,
		Name:      typ.Name,
		Status:    typ.Status,
		Remark:    typ.Remark,
		ItemCount: typ.ItemCount,
		CreatedAt: typ.CreatedAt,
		UpdatedAt: typ.UpdatedAt,
	}
}

// DictTypes 转换字典类型列表。
func DictTypes(list []*system.DictType) []types.DictType {
	result := make([]types.DictType, 0, len(list))
	for _, typ := range list {
		result = append(result, DictType(typ))
	}
	return result
}

// DictItem 转换字典项。
func DictItem(item *system.DictItem) types.DictItem {
	return types.DictItem{
		Id:        item.Id,
		TypeCode:  item.TypeCode,
		Label:     item.Label,
		Value:     item.Value,
		TagType:   item.TagType,
		Sort:      item.Sort,
		Status:    item.Status,
		Remark:    item.Remark,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

// DictItems 转换字典项列表。没有字典项时是空列表，不是 null。
func DictItems(items []*system.DictItem) []types.DictItem {
	result := make([]types.DictItem, 0, len(items))
	for _, item := range items {
		result = append(result, DictItem(item))
	}
	return result
}

// DictData 转换字典数据：字典编码到字典项列表的映射。没有数据时是空对象，不是 null。
func DictData(data map[string]*system.DictItems) map[string]types.DictItemList {
	result := make(map[string]types.DictItemList, len(data))
	for code, group := range data {
		result[code] = types.DictItemList{List: DictItems(group.GetList())}
	}
	return result
}
