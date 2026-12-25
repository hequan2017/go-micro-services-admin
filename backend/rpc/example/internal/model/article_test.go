package model

import (
	"context"
	"os"
	"strings"
	"testing"

	gosqlmysql "github.com/go-sql-driver/mysql"
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"gorm.io/gorm"
)

// 需要真实 MySQL，默认跳过。运行方法见 rpc/system/internal/model/model_test.go，例如：
//
//	GOMS_TEST_DSN='root:pass@tcp(127.0.0.1:3306)/goms_test_example' go test ./rpc/example/internal/model/...
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("GOMS_TEST_DSN")
	if dsn == "" {
		t.Skip("没有设置 GOMS_TEST_DSN，跳过需要 MySQL 的测试")
	}
	cfg, err := gosqlmysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("GOMS_TEST_DSN 不是合法的 DSN: %v", err)
	}
	if !strings.HasPrefix(cfg.DBName, "goms_test_") {
		t.Fatalf("为了防止误删数据，GOMS_TEST_DSN 里的库名必须以 goms_test_ 开头，现在是 %q", cfg.DBName)
	}

	db := database.MustConnect(database.DatabaseConf{DataSource: dsn}, &Article{})
	if err := db.Exec("DROP TABLE IF EXISTS articles").Error; err != nil {
		t.Fatalf("清空测试库失败: %v", err)
	}
	if err := db.AutoMigrate(&Article{}); err != nil {
		t.Fatalf("重建表结构失败: %v", err)
	}
	// 每个测试都自己开一个连接池，用完就关，免得连接越积越多
	t.Cleanup(func() {
		if pool, err := db.DB(); err == nil {
			pool.Close()
		}
	})
	return db
}

// GORM 新增记录时会把带默认值的零值换成默认值，所以状态字段不能带列默认值，
// 否则"新增一篇草稿"存下来是已发布。
func TestInsertKeepsDraftStatus(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	articles := NewArticleModel(db)

	draft := &Article{Title: "草稿", Content: "x", Status: StatusDraft}
	if err := articles.Insert(ctx, draft); err != nil {
		t.Fatalf("新增文章失败: %v", err)
	}
	got, err := articles.FindById(ctx, draft.ID)
	if err != nil || got.Status != StatusDraft {
		t.Errorf("新增的草稿：status = %d（err = %v），想要 %d", articleStatus(got), err, StatusDraft)
	}

	// 已发布的改回草稿也要能存住
	published := &Article{Title: "已发布", Content: "x", Status: StatusPublished}
	if err := articles.Insert(ctx, published); err != nil {
		t.Fatalf("新增文章失败: %v", err)
	}
	published.Status = StatusDraft
	if err := articles.Update(ctx, published); err != nil {
		t.Fatalf("修改文章失败: %v", err)
	}
	if got, err := articles.FindById(ctx, published.ID); err != nil || got.Status != StatusDraft {
		t.Errorf("改回草稿之后：status = %d（err = %v），想要 %d", articleStatus(got), err, StatusDraft)
	}
}

func articleStatus(article *Article) uint32 {
	if article == nil {
		return 99
	}
	return article.Status
}

func TestSeedRepeatable(t *testing.T) {
	db := newTestDB(t)
	for range 2 {
		if err := Seed(db); err != nil {
			t.Fatalf("Seed 返回错误: %v", err)
		}
	}
	var count int64
	if err := db.Model(&Article{}).Count(&count).Error; err != nil {
		t.Fatalf("统计文章失败: %v", err)
	}
	if count != 3 {
		t.Errorf("执行两次 Seed 之后有 %d 篇文章，想要 3", count)
	}
}
