package model

import (
	"context"
	"errors"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// Role 是角色表。用户通过角色拿到菜单和权限码。
type Role struct {
	ID   uint64 `gorm:"primaryKey" json:"id"`
	Name string `gorm:"type:varchar(64);not null" json:"name"`
	// 角色编码，唯一；admin 是内置的超级管理员
	Code string `gorm:"type:varchar(64);uniqueIndex;not null" json:"code"`
	// 1 启用，0 禁用。不加 default:1 的原因见 User.Status
	Status uint32 `gorm:"type:tinyint unsigned;not null" json:"status"`
	Sort   int64  `gorm:"type:bigint;not null;default:0" json:"sort"`
	Remark string `gorm:"type:varchar(255);not null;default:''" json:"remark"`
	// 多对多，中间表 role_menus(role_id, menu_id)。需要时用 Preload("Menus") 加载
	Menus []Menu `gorm:"many2many:role_menus;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"menus,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Role) TableName() string {
	return "roles"
}

// RoleModel 封装 Role 表的读写。方法返回的错误都是 *errorx.CodeError，
// 找不到记录时返回 errorx.ErrNotFound，上层可以直接透传给调用方。
type RoleModel struct {
	db *gorm.DB
}

// NewRoleModel 创建数据访问对象。
func NewRoleModel(db *gorm.DB) *RoleModel {
	return &RoleModel{db: db}
}

// RoleQuery 是列表查询条件，Offset / Limit 用 database.Pagination 计算。
type RoleQuery struct {
	// 角色名称 / 编码模糊匹配
	Keyword string
	Offset  int
	Limit   int
}

// List 分页查询角色，按 sort、id 升序。
func (m *RoleModel) List(ctx context.Context, q RoleQuery) (roles []*Role, total int64, err error) {
	db := m.db.WithContext(ctx).Model(&Role{})
	if q.Keyword != "" {
		pattern := "%" + q.Keyword + "%"
		db = db.Where("name LIKE ? OR code LIKE ?", pattern, pattern)
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	err = db.Order("sort ASC, id ASC").Offset(q.Offset).Limit(q.Limit).Find(&roles).Error
	if err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	return roles, total, nil
}

// FindById 按 ID 查询，不存在时返回 errorx.ErrNotFound。
func (m *RoleModel) FindById(ctx context.Context, id uint64) (*Role, error) {
	var role Role
	err := m.db.WithContext(ctx).First(&role, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorx.ErrNotFound
	}
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	return &role, nil
}

// FindByIds 按 ID 批量查询，结果数可能少于入参数量（有不存在的 ID）。
func (m *RoleModel) FindByIds(ctx context.Context, ids []uint64) ([]*Role, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var roles []*Role
	err := m.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&roles, "id IN ?", ids).Error
	return roles, errorx.Wrap(err)
}

// ExistsByCode 判断角色编码是否已被占用，excludeID 大于 0 时排除这个 ID（用于修改时判重）。
func (m *RoleModel) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := m.db.WithContext(ctx).Model(&Role{}).Where("code = ?", code)
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	return exists(db)
}

// Count 返回角色总数，首页统计用。
func (m *RoleModel) Count(ctx context.Context) (int64, error) {
	var count int64
	err := m.db.WithContext(ctx).Model(&Role{}).Count(&count).Error
	return count, errorx.Wrap(err)
}

// Insert 新增角色并绑定菜单，ID 写回 role.ID。
func (m *RoleModel) Insert(ctx context.Context, role *Role, menus []Menu) error {
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(role).Error; err != nil {
			return err
		}
		if len(menus) == 0 {
			return nil
		}
		return tx.Model(role).Association("Menus").Replace(&menus)
	})
	if database.IsDuplicateKey(err) {
		return errorx.New(errorx.CodeAlreadyExists, "角色编码已存在")
	}
	return errorx.Wrap(err)
}

// Update 修改名称、编码、状态、排序、备注。
func (m *RoleModel) Update(ctx context.Context, role *Role) error {
	err := m.db.WithContext(ctx).Model(&Role{}).Where("id = ?", role.ID).
		Select("name", "code", "status", "sort", "remark").
		Updates(role).Error
	if database.IsDuplicateKey(err) {
		return errorx.New(errorx.CodeAlreadyExists, "角色编码已存在")
	}
	return errorx.Wrap(err)
}

// FindMenuIDs 返回角色绑定的全部菜单 ID。
func (m *RoleModel) FindMenuIDs(ctx context.Context, roleID uint64) ([]uint64, error) {
	var ids []uint64
	err := m.db.WithContext(ctx).
		Table("role_menus").
		Where("role_id = ?", roleID).
		Order("menu_id ASC").
		Pluck("menu_id", &ids).Error
	return ids, errorx.Wrap(err)
}

// SetMenus 整体替换角色的菜单绑定。
func (m *RoleModel) SetMenus(ctx context.Context, role *Role, menus []Menu) error {
	return errorx.Wrap(setMenus(m.db.WithContext(ctx), role, menus))
}

// Delete 删除角色。Select("Menus") 让 GORM 同时清掉 role_menus 里的关联。
func (m *RoleModel) Delete(ctx context.Context, id uint64) error {
	err := m.db.WithContext(ctx).Select("Menus").Delete(&Role{}, id).Error
	return errorx.Wrap(err)
}

// setMenus 替换角色的菜单关联。多对多的 Replace 只增删中间表 role_menus 的记录，不会动 menus 表。
func setMenus(db *gorm.DB, role *Role, menus []Menu) error {
	return db.Model(role).Association("Menus").Replace(&menus)
}

// menusFromIDs 把菜单 ID 列表转成只带 ID 的 Menu 对象，用于绑定关联。
func menusFromIDs(ids []uint64) []Menu {
	menus := make([]Menu, 0, len(ids))
	for _, id := range ids {
		menus = append(menus, Menu{ID: id})
	}
	return menus
}
