// Package model 是 system 服务自己的数据模型：用户、角色、菜单，以及它们之间的关联。
// 微服务里每个服务独占自己的库，别的服务只能通过 RPC 访问这里的数据。
package model

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 通用状态值
const (
	StatusDisabled uint32 = 0
	StatusEnabled  uint32 = 1
)

// ErrLastSuperAdmin 在一次操作会让系统失去最后一个启用的超级管理员时返回。
// 真出现这种情况，就没有人能再管理用户和角色，只能直接改数据库。
var ErrLastSuperAdmin = errorx.New(errorx.CodeHasRelations, "系统至少需要保留一个启用的超级管理员")

// dummyHash 在用户不存在时也执行一次同样耗时的密码比较，避免通过响应时间探测用户名是否存在。
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("go-micro-services-admin"), bcrypt.DefaultCost)

// HashPassword 用 bcrypt 加密明文密码。
func HashPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(hashed), errorx.Wrap(err)
}

// VerifyPassword 校验明文密码。hash 为空时与 dummyHash 比较，结果恒为 false，但耗时相同。
func VerifyPassword(hash, plain string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(plain))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// User 是后台用户表。
type User struct {
	ID       uint64 `gorm:"primaryKey" json:"id"`
	Username string `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	// bcrypt 哈希，不返回给前端
	Password string `gorm:"type:varchar(100);not null" json:"-"`
	Nickname string `gorm:"type:varchar(64);not null;default:''" json:"nickname"`
	Email    string `gorm:"type:varchar(128);not null;default:''" json:"email"`
	Mobile   string `gorm:"type:varchar(32);not null;default:''" json:"mobile"`
	Avatar   string `gorm:"type:varchar(255);not null;default:''" json:"avatar"`
	// 1 启用，0 禁用。
	// 不要给这一列加 default:1：GORM 新增记录时会把带默认值的零值换成默认值，"新增一个禁用用户"就会存成启用
	Status uint32 `gorm:"type:tinyint unsigned;not null" json:"status"`
	Remark string `gorm:"type:varchar(255);not null;default:''" json:"remark"`
	// 多对多，中间表 user_roles(user_id, role_id)。查询用户时由 attachRoles 用一条联表查询带上，不要用 Preload
	Roles []Role `gorm:"many2many:user_roles;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"roles,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (User) TableName() string {
	return "users"
}

// UserModel 封装 User 表的读写。方法返回的错误都是 *errorx.CodeError，
// 找不到记录时返回 errorx.ErrNotFound，上层可以直接透传给调用方。
type UserModel struct {
	db *gorm.DB
}

// NewUserModel 创建数据访问对象。
func NewUserModel(db *gorm.DB) *UserModel {
	return &UserModel{db: db}
}

// UserQuery 是列表查询条件，Offset / Limit 用 database.Pagination 计算。
type UserQuery struct {
	// 用户名 / 昵称模糊匹配
	Keyword string
	// nil 表示不过滤
	Status *uint32
	Offset int
	Limit  int
}

// List 分页查询用户（带角色），按 ID 倒序。
func (m *UserModel) List(ctx context.Context, q UserQuery) (users []*User, total int64, err error) {
	db := m.db.WithContext(ctx).Model(&User{})
	if q.Keyword != "" {
		pattern := "%" + q.Keyword + "%"
		db = db.Where("username LIKE ? OR nickname LIKE ?", pattern, pattern)
	}
	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	err = db.Order("id DESC").Offset(q.Offset).Limit(q.Limit).Find(&users).Error
	if err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	// 角色按 sort、id 排序，保证每次返回的顺序稳定
	if err = m.attachRoles(ctx, users); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// FindById 按 ID 查询（带角色），不存在时返回 errorx.ErrNotFound。
func (m *UserModel) FindById(ctx context.Context, id uint64) (*User, error) {
	var user User
	err := m.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorx.ErrNotFound
	}
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	if err = m.attachRoles(ctx, []*User{&user}); err != nil {
		return nil, err
	}
	return &user, nil
}

// userRoleRow 是角色联表查询的一行：一个角色，加上它属于哪个用户。
type userRoleRow struct {
	UserID uint64 `gorm:"column:user_id"`
	Role   Role   `gorm:"embedded"`
}

// attachRoles 给一批用户填上各自的角色，按 sort、id 升序。
//
// GORM 的 Preload("Roles") 要查两次（中间表一次、角色一次），这里用一条联表查询查完。
// 数据库和应用不在同一个网络时，每一条 SQL 都是一次往返，少一条就能明显快一截。
func (m *UserModel) attachRoles(ctx context.Context, users []*User) error {
	byID := make(map[uint64]*User, len(users))
	ids := make([]uint64, 0, len(users))
	for _, user := range users {
		user.Roles = []Role{}
		byID[user.ID] = user
		ids = append(ids, user.ID)
	}
	if len(ids) == 0 {
		return nil
	}

	var rows []userRoleRow
	err := m.db.WithContext(ctx).
		Table("user_roles AS ur").
		Select("ur.user_id, r.*").
		Joins("JOIN roles AS r ON r.id = ur.role_id").
		Where("ur.user_id IN ?", ids).
		Order("r.sort ASC, r.id ASC").
		Find(&rows).Error
	if err != nil {
		return errorx.Wrap(err)
	}
	for _, row := range rows {
		byID[row.UserID].Roles = append(byID[row.UserID].Roles, row.Role)
	}
	return nil
}

// FindByUsername 按用户名查询，不存在时返回 errorx.ErrNotFound。
func (m *UserModel) FindByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	err := m.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorx.ErrNotFound
	}
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	return &user, nil
}

// ExistsByUsername 判断用户名是否已被占用，excludeID 大于 0 时排除这个 ID（用于修改时判重）。
func (m *UserModel) ExistsByUsername(ctx context.Context, username string, excludeID uint64) (bool, error) {
	db := m.db.WithContext(ctx).Model(&User{}).Where("username = ?", username)
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	return exists(db)
}

// CountByRole 返回拥有指定角色的用户数，删除角色前用它判断是否还有用户在使用。
func (m *UserModel) CountByRole(ctx context.Context, roleID uint64) (int64, error) {
	var count int64
	err := m.db.WithContext(ctx).Table("user_roles").Where("role_id = ?", roleID).Count(&count).Error
	return count, errorx.Wrap(err)
}

// CountEnabledByRoleCode 返回拥有指定角色、且处于启用状态的用户数，
// 用来保证系统里始终留着一个能用的超级管理员。excludeUserID 大于 0 时不统计这个用户
// （它就是被操作的那个人，要问的是"除了它还有没有别人"）。
func (m *UserModel) CountEnabledByRoleCode(ctx context.Context, code string, excludeUserID uint64) (int64, error) {
	db := m.db.WithContext(ctx).
		Table("user_roles AS ur").
		Joins("JOIN roles AS r ON r.id = ur.role_id").
		Joins("JOIN users AS u ON u.id = ur.user_id").
		Where("r.code = ? AND u.status = ?", code, StatusEnabled)
	if excludeUserID > 0 {
		db = db.Where("u.id <> ?", excludeUserID)
	}
	var count int64
	err := db.Count(&count).Error
	return count, errorx.Wrap(err)
}

// Count 返回用户总数，首页统计用。
func (m *UserModel) Count(ctx context.Context) (int64, error) {
	var count int64
	err := m.db.WithContext(ctx).Model(&User{}).Count(&count).Error
	return count, errorx.Wrap(err)
}

// Insert 新增用户并绑定角色，ID 写回 user.ID。
func (m *UserModel) Insert(ctx context.Context, user *User, roles []Role) error {
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		if len(roles) == 0 {
			return nil
		}
		return tx.Model(user).Association("Roles").Append(&roles)
	})
	if database.IsDuplicateKey(err) {
		return errorx.New(errorx.CodeAlreadyExists, "用户名已存在")
	}
	return errorx.Wrap(err)
}

// Update 修改昵称、邮箱、手机、头像、备注，并整体替换角色绑定。
func (m *UserModel) Update(ctx context.Context, user *User, roles []Role) error {
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return withSuperAdminGuard(tx, user.ID, func() error {
			if err := tx.Model(&User{}).Where("id = ?", user.ID).
				Select("nickname", "email", "mobile", "avatar", "remark").
				Updates(user).Error; err != nil {
				return err
			}
			return tx.Model(user).Association("Roles").Replace(&roles)
		})
	})
	return wrapWriteErr(err)
}

// UpdateProfile 修改用户自己的昵称、邮箱、手机、头像，给"个人中心"用。
// 只动这几列，不涉及角色和状态，所以不需要超级管理员保护。
func (m *UserModel) UpdateProfile(ctx context.Context, user *User) error {
	err := m.db.WithContext(ctx).Model(&User{}).Where("id = ?", user.ID).
		Select("nickname", "email", "mobile", "avatar").
		Updates(user).Error
	return errorx.Wrap(err)
}

// UpdateStatus 启用或禁用用户。
func (m *UserModel) UpdateStatus(ctx context.Context, id uint64, status uint32) error {
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return withSuperAdminGuard(tx, id, func() error {
			return tx.Model(&User{}).Where("id = ?", id).Update("status", status).Error
		})
	})
	return wrapWriteErr(err)
}

// UpdatePassword 保存新的密码哈希。
func (m *UserModel) UpdatePassword(ctx context.Context, id uint64, password string) error {
	err := m.db.WithContext(ctx).Model(&User{}).Where("id = ?", id).Update("password", password).Error
	return errorx.Wrap(err)
}

// Delete 删除用户。Select("Roles") 让 GORM 同时清掉 user_roles 里的关联。
func (m *UserModel) Delete(ctx context.Context, id uint64) error {
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return withSuperAdminGuard(tx, id, func() error {
			return tx.Select("Roles").Delete(&User{}, id).Error
		})
	})
	return wrapWriteErr(err)
}

// withSuperAdminGuard 在事务里执行 write，并保证系统里始终留着一个启用的超级管理员。
//
// 事务一开始就加锁读出全部启用的超级管理员，有两个作用：
//   - 判断这次操作动的会不会是其中一个（降级、禁用、删除）。不是的话直接写入，不再检查；
//   - 让并发的同类事务在这里排队。两个超级管理员同时互相禁用时，后到的那个等对方提交之后才读到结果，
//     写入之后复查就会发现已经没有别人了，于是回滚。先写入再加锁读的话，两边各锁一行再等对方，会死锁。
//
// logic 层在写入之前已经检查过一次，那里是为了给出清楚的错误；这里是并发时的兜底。
func withSuperAdminGuard(tx *gorm.DB, userID uint64, write func() error) error {
	enabled, err := lockEnabledSuperAdmins(tx)
	if err != nil {
		return err
	}
	if !slices.Contains(enabled, userID) {
		return write()
	}
	if err := write(); err != nil {
		return err
	}
	enabled, err = lockEnabledSuperAdmins(tx)
	if err != nil {
		return err
	}
	if len(enabled) == 0 {
		return ErrLastSuperAdmin
	}
	return nil
}

// lockEnabledSuperAdmins 加锁读出全部启用的超级管理员的 ID，按 ID 升序。
// 必须用 FOR UPDATE：普通读用的是事务开始时的快照，看不到另一个事务刚提交的修改。
func lockEnabledSuperAdmins(tx *gorm.DB) ([]uint64, error) {
	var ids []uint64
	err := tx.Table("users AS u").
		Joins("JOIN user_roles AS ur ON ur.user_id = u.id").
		Joins("JOIN roles AS r ON r.id = ur.role_id").
		Where("r.code = ? AND u.status = ?", auth.SuperAdminRole, StatusEnabled).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Order("u.id ASC").
		Pluck("u.id", &ids).Error
	return ids, errorx.Wrap(err)
}

// wrapWriteErr 把写操作的错误归一成业务错误。死锁和锁等待超时是并发操作同几行数据造成的，
// 重试一般就能成功，不按服务器内部错误处理。
func wrapWriteErr(err error) error {
	if database.IsLockContention(err) {
		return errorx.New(errorx.CodeTooManyCalls, "操作和其它请求冲突了，请重试").WithCause(err)
	}
	return errorx.Wrap(err)
}

// FindRoleCodes 返回用户拥有的、处于启用状态的角色编码。
func (m *UserModel) FindRoleCodes(ctx context.Context, userID uint64) ([]string, error) {
	var codes []string
	err := m.db.WithContext(ctx).
		Table("user_roles AS ur").
		Joins("JOIN roles AS r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.status = ?", userID, StatusEnabled).
		Distinct().
		Pluck("r.code", &codes).Error
	return codes, errorx.Wrap(err)
}

// FindPermissions 返回用户的全部权限码，来自其启用角色绑定的菜单和按钮的 permission 字段。
// 被禁用的按钮不再授予权限，否则界面上的"禁用"对接口没有任何作用。
// 目录和菜单的"隐藏"只影响侧边栏显示，页面的查看权限保留。
func (m *UserModel) FindPermissions(ctx context.Context, userID uint64) ([]string, error) {
	var perms []string
	err := m.db.WithContext(ctx).
		Table("user_roles AS ur").
		Joins("JOIN roles AS r ON r.id = ur.role_id").
		Joins("JOIN role_menus AS rm ON rm.role_id = ur.role_id").
		Joins("JOIN menus AS m ON m.id = rm.menu_id").
		Where("ur.user_id = ? AND r.status = ? AND m.permission <> ''", userID, StatusEnabled).
		Where("(m.type <> ? OR m.status = ?)", MenuTypeButton, StatusEnabled).
		Distinct().
		Pluck("m.permission", &perms).Error
	return perms, errorx.Wrap(err)
}

// exists 是 Count 的简化封装：只关心有没有记录。
func exists(db *gorm.DB) (bool, error) {
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return false, errorx.Wrap(err)
	}
	return count > 0, nil
}
