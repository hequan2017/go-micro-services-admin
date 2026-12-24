// Package model 是 example 服务自己的数据模型。
// 微服务里每个服务独占自己的库，别的服务只能通过 RPC 访问这里的数据。
package model

import (
	"context"
	"errors"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"gorm.io/gorm"
)

// MaxTitleLength 是标题的最大长度（字符数），与表结构的 varchar(128) 对应。
const MaxTitleLength = 128

// Article 是示例业务的文章表。
type Article struct {
	ID      uint64 `gorm:"primaryKey" json:"id"`
	Title   string `gorm:"type:varchar(128);not null" json:"title"`
	Content string `gorm:"type:text" json:"content"`
	// 1 发布，0 草稿
	Status    uint32    `gorm:"type:tinyint unsigned;not null;default:1" json:"status"`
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

// Seed 在表为空时写入几条示例数据，幂等，可以每次启动都调用。
func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&Article{}).Count(&count).Error; err != nil {
		return errorx.Wrap(err)
	}
	if count > 0 {
		return nil
	}

	articles := []Article{
		{Title: "欢迎使用 go-micro-services-admin", Content: "这是一个基于 go-zero 的微服务后台模板。这篇文章由 example.rpc 在首次启动时写入，可以直接在页面上编辑或删除。", Status: 1},
		{Title: "如何新增一个业务服务", Content: "复制 rpc/example 目录，改掉 proto 里的服务名和消息，执行 goctl 生成代码，再实现自己的逻辑即可。", Status: 1},
		{Title: "草稿示例", Content: "状态为草稿的文章。", Status: 0},
	}
	if err := db.Create(&articles).Error; err != nil {
		return errorx.Wrap(err)
	}
	return nil
}
