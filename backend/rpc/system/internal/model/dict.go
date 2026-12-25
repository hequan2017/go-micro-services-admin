package model

import (
	"context"
	"errors"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// DictType 是字典类型：一组取值的集合，例如"用户状态"。页面按编码取用，编码创建后不能再改。
type DictType struct {
	ID   uint64 `gorm:"primaryKey" json:"id"`
	Code string `gorm:"type:varchar(64);uniqueIndex;not null" json:"code"`
	Name string `gorm:"type:varchar(64);not null" json:"name"`
	// 1 启用，0 禁用。停用之后取字典数据的接口不再返回它。不加 default:1 的原因见 User.Status
	Status uint32 `gorm:"type:tinyint unsigned;not null" json:"status"`
	Remark string `gorm:"type:varchar(255);not null;default:''" json:"remark"`
	// ItemCount 是这个类型下字典项的数量，查列表时填上，不存库
	ItemCount int64 `gorm:"-" json:"itemCount"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (DictType) TableName() string {
	return "dict_types"
}

// DictItem 是字典项：某个字典类型下的一个取值。
type DictItem struct {
	ID       uint64 `gorm:"primaryKey" json:"id"`
	TypeCode string `gorm:"type:varchar(64);not null;uniqueIndex:uk_dict_item" json:"typeCode"`
	// 显示的名称和实际存下来的值，例如显示"启用"，数据里存的是 1
	Label string `gorm:"type:varchar(64);not null" json:"label"`
	Value string `gorm:"type:varchar(64);not null;uniqueIndex:uk_dict_item" json:"value"`
	// 标签样式：primary、success、info、warning、danger；空表示显示成普通文字
	TagType string `gorm:"type:varchar(16);not null;default:''" json:"tagType"`
	Sort    int64  `gorm:"type:bigint;not null;default:0" json:"sort"`
	// 1 启用，0 禁用
	Status uint32 `gorm:"type:tinyint unsigned;not null" json:"status"`
	Remark string `gorm:"type:varchar(255);not null;default:''" json:"remark"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (DictItem) TableName() string {
	return "dict_items"
}

// DictTypeModel 封装 DictType 表的读写。方法返回的错误都是 *errorx.CodeError，
// 找不到记录时返回 errorx.ErrNotFound，上层可以直接透传给调用方。
type DictTypeModel struct {
	db *gorm.DB
}

// NewDictTypeModel 创建数据访问对象。
func NewDictTypeModel(db *gorm.DB) *DictTypeModel {
	return &DictTypeModel{db: db}
}

// DictTypeQuery 是列表查询条件，Offset / Limit 用 database.Pagination 计算。
type DictTypeQuery struct {
	// 字典名称 / 编码模糊匹配
	Keyword string
	// nil 表示不限状态
	Status *uint32
	Offset int
	Limit  int
}

// List 分页查询字典类型，按创建先后（ID 升序），并填上每个类型下字典项的数量。
func (m *DictTypeModel) List(ctx context.Context, q DictTypeQuery) (types []*DictType, total int64, err error) {
	db := m.db.WithContext(ctx).Model(&DictType{})
	if q.Keyword != "" {
		pattern := "%" + q.Keyword + "%"
		db = db.Where("name LIKE ? OR code LIKE ?", pattern, pattern)
	}
	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	err = db.Order("id ASC").Offset(q.Offset).Limit(q.Limit).Find(&types).Error
	if err != nil {
		return nil, 0, errorx.Wrap(err)
	}

	codes := make([]string, 0, len(types))
	for _, typ := range types {
		codes = append(codes, typ.Code)
	}
	counts, err := m.CountItems(ctx, codes)
	if err != nil {
		return nil, 0, err
	}
	for _, typ := range types {
		typ.ItemCount = counts[typ.Code]
	}
	return types, total, nil
}

// CountItems 统计一批字典类型下各有几个字典项，返回编码到数量的映射。没有字典项的类型不在结果里。
func (m *DictTypeModel) CountItems(ctx context.Context, codes []string) (map[string]int64, error) {
	counts := make(map[string]int64, len(codes))
	if len(codes) == 0 {
		return counts, nil
	}
	var rows []struct {
		TypeCode string
		Total    int64
	}
	err := m.db.WithContext(ctx).Model(&DictItem{}).
		Select("type_code, COUNT(*) AS total").
		Where("type_code IN ?", codes).
		Group("type_code").
		Scan(&rows).Error
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	for _, row := range rows {
		counts[row.TypeCode] = row.Total
	}
	return counts, nil
}

// FindById 按 ID 查询，不存在时返回 errorx.ErrNotFound。
func (m *DictTypeModel) FindById(ctx context.Context, id uint64) (*DictType, error) {
	var typ DictType
	err := m.db.WithContext(ctx).First(&typ, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorx.ErrNotFound
	}
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	return &typ, nil
}

// FindByCode 按编码查询，不存在时返回 errorx.ErrNotFound。
func (m *DictTypeModel) FindByCode(ctx context.Context, code string) (*DictType, error) {
	var typ DictType
	err := m.db.WithContext(ctx).Where("code = ?", code).First(&typ).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorx.ErrNotFound
	}
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	return &typ, nil
}

// ExistsByCode 判断字典编码是否已被占用，excludeID 大于 0 时排除这个 ID（用于修改时判重）。
func (m *DictTypeModel) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := m.db.WithContext(ctx).Model(&DictType{}).Where("code = ?", code)
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	return exists(db)
}

// Insert 新增字典类型，ID 写回 typ.ID。
func (m *DictTypeModel) Insert(ctx context.Context, typ *DictType) error {
	err := m.db.WithContext(ctx).Create(typ).Error
	if database.IsDuplicateKey(err) {
		return errorx.New(errorx.CodeAlreadyExists, "字典编码已存在")
	}
	return errorx.Wrap(err)
}

// Update 修改名称、状态、备注。编码不能改：页面靠它取字典数据。
func (m *DictTypeModel) Update(ctx context.Context, typ *DictType) error {
	err := m.db.WithContext(ctx).Model(&DictType{}).Where("id = ?", typ.ID).
		Select("name", "status", "remark").
		Updates(typ).Error
	return errorx.Wrap(err)
}

// Delete 删除字典类型。它下面的字典项要由调用方先删干净，这里不做级联。
func (m *DictTypeModel) Delete(ctx context.Context, id uint64) error {
	return errorx.Wrap(m.db.WithContext(ctx).Delete(&DictType{}, id).Error)
}

// DictItemModel 封装 DictItem 表的读写。
type DictItemModel struct {
	db *gorm.DB
}

// NewDictItemModel 创建数据访问对象。
func NewDictItemModel(db *gorm.DB) *DictItemModel {
	return &DictItemModel{db: db}
}

// List 返回一个字典类型下的全部字典项，按排序值升序。字典项一般不多，一次全部返回。
func (m *DictItemModel) List(ctx context.Context, typeCode string) ([]*DictItem, error) {
	var items []*DictItem
	err := m.db.WithContext(ctx).
		Where("type_code = ?", typeCode).
		Order("sort ASC, id ASC").
		Find(&items).Error
	return items, errorx.Wrap(err)
}

// FindById 按 ID 查询，不存在时返回 errorx.ErrNotFound。
func (m *DictItemModel) FindById(ctx context.Context, id uint64) (*DictItem, error) {
	var item DictItem
	err := m.db.WithContext(ctx).First(&item, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorx.ErrNotFound
	}
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	return &item, nil
}

// FindEnabledByCodes 返回一批字典类型下启用的字典项（停用的类型整体不返回），按类型、排序值升序。
// 页面渲染时用它，一次把用到的字典都取回来。
func (m *DictItemModel) FindEnabledByCodes(ctx context.Context, codes []string) ([]*DictItem, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var items []*DictItem
	err := m.db.WithContext(ctx).
		Joins("JOIN dict_types ON dict_types.code = dict_items.type_code").
		Where("dict_items.type_code IN ?", codes).
		Where("dict_items.status = ?", StatusEnabled).
		Where("dict_types.status = ?", StatusEnabled).
		Order("dict_items.sort ASC, dict_items.id ASC").
		Find(&items).Error
	return items, errorx.Wrap(err)
}

// ExistsValue 判断同一个字典下键值是否已被占用，excludeID 大于 0 时排除这个 ID（用于修改时判重）。
func (m *DictItemModel) ExistsValue(ctx context.Context, typeCode, value string, excludeID uint64) (bool, error) {
	db := m.db.WithContext(ctx).Model(&DictItem{}).Where("type_code = ? AND value = ?", typeCode, value)
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	return exists(db)
}

// Insert 新增字典项，ID 写回 item.ID。
func (m *DictItemModel) Insert(ctx context.Context, item *DictItem) error {
	err := m.db.WithContext(ctx).Create(item).Error
	if database.IsDuplicateKey(err) {
		return errorx.New(errorx.CodeAlreadyExists, "同一个字典下键值不能重复")
	}
	return errorx.Wrap(err)
}

// Update 修改显示名称、键值、标签样式、排序、状态、备注。所属的字典类型不能改。
func (m *DictItemModel) Update(ctx context.Context, item *DictItem) error {
	err := m.db.WithContext(ctx).Model(&DictItem{}).Where("id = ?", item.ID).
		Select("label", "value", "tag_type", "sort", "status", "remark").
		Updates(item).Error
	if database.IsDuplicateKey(err) {
		return errorx.New(errorx.CodeAlreadyExists, "同一个字典下键值不能重复")
	}
	return errorx.Wrap(err)
}

// Delete 删除字典项。
func (m *DictItemModel) Delete(ctx context.Context, id uint64) error {
	return errorx.Wrap(m.db.WithContext(ctx).Delete(&DictItem{}, id).Error)
}
