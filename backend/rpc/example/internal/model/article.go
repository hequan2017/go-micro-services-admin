// Package model 是 example 服务自己的数据模型。
// 微服务里每个服务独占自己的库，别的服务只能通过 RPC 访问这里的数据。
package model

import (
	"context"
	"errors"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// MaxTitleLength 是标题的最大长度（字符数），与表结构的 varchar(128) 对应。
const MaxTitleLength = 128

// MaxContentLength 是内容的最大长度（字节）。列类型是 text，上限 65535 字节，这里留一点余量。
const MaxContentLength = 60000

// 文章状态
const (
	StatusDraft     uint32 = 0
	StatusPublished uint32 = 1
)

// Article 是示例业务的文章表。
type Article struct {
	ID      uint64 `gorm:"primaryKey" json:"id"`
	Title   string `gorm:"type:varchar(128);not null" json:"title"`
	Content string `gorm:"type:text" json:"content"`
	// 1 发布，0 草稿。
	// 不要给这一列加 default:1：GORM 新增记录时会把带默认值的零值换成默认值，"新增一篇草稿"就会存成发布
	Status    uint32    `gorm:"type:tinyint unsigned;not null" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (Article) TableName() string {
	return "articles"
}

// ArticleModel 封装 Article 表的读写。方法返回的错误都是 *errorx.CodeError，
// 找不到记录时返回 errorx.ErrNotFound，上层可以直接透传给调用方。
type ArticleModel struct {
	db *gorm.DB
}

// NewArticleModel 创建数据访问对象。
func NewArticleModel(db *gorm.DB) *ArticleModel {
	return &ArticleModel{db: db}
}

// ArticleQuery 是列表查询条件，Offset / Limit 用 database.Pagination 计算。
type ArticleQuery struct {
	// 标题模糊匹配
	Keyword string
	Offset  int
	Limit   int
}

// List 分页查询，按 ID 倒序。
func (m *ArticleModel) List(ctx context.Context, q ArticleQuery) (articles []*Article, total int64, err error) {
	db := m.db.WithContext(ctx).Model(&Article{})
	if q.Keyword != "" {
		db = db.Where("title LIKE ?", "%"+q.Keyword+"%")
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	if err = db.Order("id DESC").Offset(q.Offset).Limit(q.Limit).Find(&articles).Error; err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	return articles, total, nil
}

// Count 返回文章总数，首页统计用。
func (m *ArticleModel) Count(ctx context.Context) (int64, error) {
	var count int64
	err := m.db.WithContext(ctx).Model(&Article{}).Count(&count).Error
	return count, errorx.Wrap(err)
}

// FindById 按 ID 查询，不存在时返回 errorx.ErrNotFound。
func (m *ArticleModel) FindById(ctx context.Context, id uint64) (*Article, error) {
	var article Article
	if err := m.db.WithContext(ctx).First(&article, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.ErrNotFound
		}
		return nil, errorx.Wrap(err)
	}
	return &article, nil
}

// Insert 新增文章，ID 写回 article.ID。
func (m *ArticleModel) Insert(ctx context.Context, article *Article) error {
	return errorx.Wrap(m.db.WithContext(ctx).Create(article).Error)
}

// Update 保存标题、内容、状态。
func (m *ArticleModel) Update(ctx context.Context, article *Article) error {
	err := m.db.WithContext(ctx).Model(&Article{}).
		Where("id = ?", article.ID).
		// 明确指定要更新的列，status = 0（草稿）才会被写入
		Select("title", "content", "status").
		Updates(article).Error
	return errorx.Wrap(err)
}

// Delete 删除文章。
func (m *ArticleModel) Delete(ctx context.Context, id uint64) error {
	return errorx.Wrap(m.db.WithContext(ctx).Delete(&Article{}, id).Error)
}

// seedLockName 是写种子数据时用的 MySQL 命名锁，多个实例同时启动时只让一个来初始化。
const seedLockName = "goms:seed:example"

// Seed 在表为空时写入几条示例数据，可以每次启动都调用。
// 表里没有唯一键可以用，所以用命名锁让多个实例同时启动时只有一个来写，否则会写入两份。
func Seed(db *gorm.DB) error {
	return database.WithNamedLock(db, seedLockName, 30*time.Second, func() error {
		var count int64
		if err := db.Model(&Article{}).Count(&count).Error; err != nil {
			return errorx.Wrap(err)
		}
		if count > 0 {
			return nil
		}

		articles := []Article{
			{Title: "欢迎使用 go-micro-services-admin", Content: "这是一个基于 go-zero 的微服务后台模板。这篇文章由 example.rpc 在首次启动时写入，可以直接在页面上编辑或删除。", Status: StatusPublished},
			{Title: "如何新增一个业务服务", Content: "复制 rpc/example 目录，改掉 proto 里的服务名和消息，执行 goctl 生成代码，再实现自己的逻辑即可。", Status: StatusPublished},
			{Title: "草稿示例", Content: "状态为草稿的文章。", Status: StatusDraft},
		}
		return errorx.Wrap(db.Create(&articles).Error)
	})
}
