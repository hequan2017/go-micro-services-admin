package model

import (
	"context"
	"testing"
)

// 首页统计用到 Count。
func TestCount(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	articles := NewArticleModel(db)

	if got, err := articles.Count(ctx); err != nil || got != 0 {
		t.Fatalf("空表的 Count = %d, %v，想要 0, <nil>", got, err)
	}
	if err := db.Create(&[]Article{
		{Title: "a", Status: StatusPublished},
		{Title: "b", Status: StatusDraft},
	}).Error; err != nil {
		t.Fatalf("写入文章失败: %v", err)
	}
	// 草稿也算在内
	if got, err := articles.Count(ctx); err != nil || got != 2 {
		t.Errorf("Count = %d, %v，想要 2, <nil>", got, err)
	}
}
