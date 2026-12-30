package model

import (
	"context"
	"errors"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// 菜单类型
const (
	// MenuTypeDir 目录：只用来组织菜单，对应前端的路由分组
	MenuTypeDir uint32 = 1
	// MenuTypeMenu 菜单：一个页面
	MenuTypeMenu uint32 = 2
	// MenuTypeButton 按钮：页面里的一个操作，用 permission 标识权限码
	MenuTypeButton uint32 = 3
)

// Menu 是菜单表，同时承载前端路由（目录、菜单）和接口权限（按钮）。
type Menu struct {
	ID       uint64 `gorm:"primaryKey" json:"id"`
	ParentID uint64 `gorm:"type:bigint unsigned;not null;default:0;index" json:"parentId"`
	Name     string `gorm:"type:varchar(64);not null" json:"name"`
	// 路由地址
	Path string `gorm:"type:varchar(128);not null;default:''" json:"path"`
	// 前端组件路径，目录和按钮为空
	Component string `gorm:"type:varchar(128);not null;default:''" json:"component"`
	Type      uint32 `gorm:"type:tinyint unsigned;not null" json:"type"`
	// 权限码，例如 system:user:create
	Permission string `gorm:"type:varchar(128);not null;default:'';index" json:"permission"`
	// Element Plus 图标名
	Icon string `gorm:"type:varchar(64);not null;default:''" json:"icon"`
	Sort int64  `gorm:"type:bigint;not null;default:0" json:"sort"`
	// 1 显示，0 隐藏。不加 default:1 的原因见 User.Status
	Status    uint32    `gorm:"type:tinyint unsigned;not null" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Menu) TableName() string {
	return "menus"
}

// MenuModel 封装 Menu 表的读写。方法返回的错误都是 *errorx.CodeError，
// 找不到记录时返回 errorx.ErrNotFound，上层可以直接透传给调用方。
type MenuModel struct {
	db *gorm.DB
}

// NewMenuModel 创建数据访问对象。
func NewMenuModel(db *gorm.DB) *MenuModel {
	return &MenuModel{db: db}
}

// FindAll 返回全部菜单（含按钮），按 sort、id 升序。
func (m *MenuModel) FindAll(ctx context.Context) ([]*Menu, error) {
	var menus []*Menu
	err := m.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&menus).Error
	return menus, errorx.Wrap(err)
}

// FindEnabled 返回全部处于显示状态的菜单（含按钮），按 sort、id 升序。
// 超级管理员的侧边栏用它：不经过角色绑定，所有没被隐藏的页面都能看到。
func (m *MenuModel) FindEnabled(ctx context.Context) ([]*Menu, error) {
	var menus []*Menu
	err := m.db.WithContext(ctx).Where("status = ?", StatusEnabled).Order("sort ASC, id ASC").Find(&menus).Error
	return menus, errorx.Wrap(err)
}

// FindById 按 ID 查询，不存在时返回 errorx.ErrNotFound。
func (m *MenuModel) FindById(ctx context.Context, id uint64) (*Menu, error) {
	var menu Menu
	err := m.db.WithContext(ctx).First(&menu, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorx.ErrNotFound
	}
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	return &menu, nil
}

// FindByIds 按 ID 批量查询，结果数可能少于入参数量（有不存在的 ID）。
func (m *MenuModel) FindByIds(ctx context.Context, ids []uint64) ([]*Menu, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var menus []*Menu
	err := m.db.WithContext(ctx).Find(&menus, "id IN ?", ids).Error
	return menus, errorx.Wrap(err)
}

// CountChildren 返回直接子节点的数量，删除菜单、修改菜单类型前用它做判断。
func (m *MenuModel) CountChildren(ctx context.Context, parentID uint64) (int64, error) {
	var count int64
	err := m.db.WithContext(ctx).Model(&Menu{}).Where("parent_id = ?", parentID).Count(&count).Error
	return count, errorx.Wrap(err)
}

// Count 返回菜单总数（含按钮），首页统计用。
func (m *MenuModel) Count(ctx context.Context) (int64, error) {
	var count int64
	err := m.db.WithContext(ctx).Model(&Menu{}).Count(&count).Error
	return count, errorx.Wrap(err)
}

// ExistsPermission 判断权限码是否已被占用，excludeID 大于 0 时排除这个 ID（用于修改时判重）。
func (m *MenuModel) ExistsPermission(ctx context.Context, permission string, excludeID uint64) (bool, error) {
	db := m.db.WithContext(ctx).Model(&Menu{}).Where("permission = ?", permission)
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	return exists(db)
}

// ExistsPath 判断同一个上级下是否已经有相同路由地址的菜单，
// excludeID 大于 0 时排除这个 ID（用于修改时判重）。
func (m *MenuModel) ExistsPath(ctx context.Context, parentID uint64, path string, excludeID uint64) (bool, error) {
	db := m.db.WithContext(ctx).Model(&Menu{}).Where("parent_id = ? AND path = ?", parentID, path)
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	return exists(db)
}

// Insert 新增菜单，ID 写回 menu.ID。
func (m *MenuModel) Insert(ctx context.Context, menu *Menu) error {
	return errorx.Wrap(m.db.WithContext(ctx).Create(menu).Error)
}

// Update 保存除 ID、时间戳以外的全部字段。
func (m *MenuModel) Update(ctx context.Context, menu *Menu) error {
	err := m.db.WithContext(ctx).Model(&Menu{}).Where("id = ?", menu.ID).
		Select("parent_id", "name", "path", "component", "type", "permission", "icon", "sort", "status").
		Updates(menu).Error
	return errorx.Wrap(err)
}

// Delete 删除菜单，同时清掉 role_menus 里对它的引用。
func (m *MenuModel) Delete(ctx context.Context, id uint64) error {
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM role_menus WHERE menu_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Delete(&Menu{}, id).Error
	})
	return errorx.Wrap(err)
}

// maxMenuDepth 是菜单树允许的最大层级，超过说明数据出了环。
const maxMenuDepth = 32

// FindByUser 返回用户的角色绑定的、处于显示状态的菜单（含按钮），并补齐它们的上级目录。
// 上级目录可以没有直接绑定给角色：只要子菜单可见，就得能导航到它。
func (m *MenuModel) FindByUser(ctx context.Context, userID uint64) ([]*Menu, error) {
	var bound []*Menu
	err := m.db.WithContext(ctx).
		Select("m.*").
		Table("user_roles AS ur").
		Joins("JOIN roles AS r ON r.id = ur.role_id").
		Joins("JOIN role_menus AS rm ON rm.role_id = ur.role_id").
		Joins("JOIN menus AS m ON m.id = rm.menu_id").
		Where("ur.user_id = ? AND r.status = ? AND m.status = ?", userID, StatusEnabled, StatusEnabled).
		Find(&bound).Error
	if err != nil {
		return nil, errorx.Wrap(err)
	}

	byID := make(map[uint64]*Menu, len(bound))
	for _, menu := range bound {
		byID[menu.ID] = menu
	}

	// 一层层往上补上级目录，直到所有 parentId 都能在结果里找到。
	// 问过却没查到的（上级目录被隐藏了，或者已经不在了）记下来，不再问第二遍：
	// 不然这种情况下每一轮都凑出同一个 missing，要空转到 maxMenuDepth 才罢休
	asked := make(map[uint64]struct{})
	for range maxMenuDepth {
		var missing []uint64
		for _, menu := range byID {
			if _, ok := byID[menu.ParentID]; menu.ParentID == 0 || ok {
				continue
			}
			if _, ok := asked[menu.ParentID]; ok {
				continue
			}
			asked[menu.ParentID] = struct{}{}
			missing = append(missing, menu.ParentID)
		}
		if len(missing) == 0 {
			break
		}

		var parents []*Menu
		if err := m.db.WithContext(ctx).
			Where("id IN ? AND status = ?", missing, StatusEnabled).
			Find(&parents).Error; err != nil {
			return nil, errorx.Wrap(err)
		}
		for _, parent := range parents {
			byID[parent.ID] = parent
		}
	}

	menus := make([]*Menu, 0, len(byID))
	for _, menu := range byID {
		menus = append(menus, menu)
	}
	return menus, nil
}
