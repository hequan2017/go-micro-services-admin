package model

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/common/oplog"
)

// 操作日志：批量写入、按条件筛选、分批清理。
func TestOperationLog(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	logs := NewOperationLogModel(db)

	insert := func(items ...*OperationLog) {
		t.Helper()
		if err := logs.InsertBatch(ctx, items); err != nil {
			t.Fatalf("InsertBatch 返回错误: %v", err)
		}
	}

	// 空的这一批什么都不做，也不报错
	insert()

	// 基准时间跟着当前时间走，取两小时前。下面有一条日志不带时间，会按真实的当前时间填上，清理时它必须还在。
	// 不能写死成一个钟点：那要看跑测试时几点、在哪个时区，比如基准是 10 点而现在是凌晨，分界点就会落到那条日志后面
	base := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	yes, no := true, false
	insert(
		&OperationLog{UserID: 1, Username: "admin", Module: "user", Name: "新增用户", Method: "post",
			Path: "/api/v1/users", CreatedAt: base},
		&OperationLog{UserID: 1, Username: "admin", Module: "user", Name: "删除用户", Method: "DELETE",
			Path: "/api/v1/users/2", Code: 40400, Message: "记录不存在", CreatedAt: base.Add(time.Minute)},
		&OperationLog{UserID: 0, Username: "alice", Module: "auth", Name: "登录", Method: "POST",
			Path: "/api/v1/auth/login", Code: 40001, CreatedAt: base.Add(2 * time.Minute)},
	)

	list := func(q OperationLogQuery) []*OperationLog {
		t.Helper()
		items, _, err := logs.List(ctx, q)
		if err != nil {
			t.Fatalf("List 返回错误: %v", err)
		}
		return items
	}
	names := func(items []*OperationLog) string {
		result := make([]string, 0, len(items))
		for _, item := range items {
			result = append(result, item.Name)
		}
		return strings.Join(result, ",")
	}

	if got := names(list(OperationLogQuery{Limit: 10})); got != "登录,删除用户,新增用户" {
		t.Errorf("全部日志（新的在前）= %s，想要 登录,删除用户,新增用户", got)
	}
	if got := names(list(OperationLogQuery{Keyword: "ad", Limit: 10})); got != "删除用户,新增用户" {
		t.Errorf("按用户名筛选 = %s，想要 删除用户,新增用户", got)
	}
	if got := names(list(OperationLogQuery{Failed: &yes, Limit: 10})); got != "登录,删除用户" {
		t.Errorf("只看失败 = %s，想要 登录,删除用户", got)
	}
	if got := names(list(OperationLogQuery{Failed: &no, Limit: 10})); got != "新增用户" {
		t.Errorf("只看成功 = %s，想要 新增用户", got)
	}
	if got := names(list(OperationLogQuery{Module: "auth", Limit: 10})); got != "登录" {
		t.Errorf("按模块筛选 = %s，想要 登录", got)
	}
	between := list(OperationLogQuery{
		StartTime: base.Add(30 * time.Second).Unix(),
		EndTime:   base.Add(90 * time.Second).Unix(),
		Limit:     10,
	})
	if got := names(between); got != "删除用户" {
		t.Errorf("按时间筛选 = %s，想要 删除用户", got)
	}
	if got := names(list(OperationLogQuery{Offset: 1, Limit: 1})); got != "删除用户" {
		t.Errorf("分页 Offset 1 Limit 1 = %s，想要 删除用户", got)
	}

	// 写入时按列宽截断，按字符截，不切坏汉字；方法名统一成大写；没带时间的按当前时间填
	long := strings.Repeat("长", 100)
	stored := &OperationLog{Module: long, Name: long, Message: strings.Repeat("长", 300), Method: "put", Path: "/api/v1/x"}
	insert(stored)
	// InsertBatch 就地截断了 stored，用截断后的模块名去查，应该能查到这一条
	got, _, err := logs.List(ctx, OperationLogQuery{Module: stored.Module, Limit: 10})
	if err != nil || len(got) == 0 {
		t.Fatalf("按截断后的模块名查不到：%d 条, %v", len(got), err)
	}
	if item := got[0]; item.Method != "PUT" || len([]rune(item.Name)) != oplog.MaxNameLength ||
		len([]rune(item.Message)) != oplog.MaxMessageLength {
		t.Errorf("截断或归一不对：method = %s，名称 %d 个字符（上限 %d），提示 %d 个字符（上限 %d）", item.Method,
			len([]rune(item.Name)), oplog.MaxNameLength, len([]rune(item.Message)), oplog.MaxMessageLength)
	}
	if item := got[0]; item.CreatedAt.Unix() < time.Now().Add(-time.Minute).Unix() {
		t.Errorf("没带时间的日志没有被填上当前时间：%s", item.CreatedAt)
	}

	// 一次写得太多会被拒绝
	tooMany := make([]*OperationLog, maxBatch+1)
	for i := range tooMany {
		tooMany[i] = &OperationLog{Method: "POST", Path: "/api/v1/x", CreatedAt: base}
	}
	if err := logs.InsertBatch(ctx, tooMany); !isCode(err, errorx.CodeInvalidParam) {
		t.Errorf("超过一批的上限：err = %v，想要参数错误", err)
	}

	// 清理：只删指定时间之前的，分多批删也能删干净
	old := make([]*OperationLog, deleteChunk+7)
	for i := range old {
		old[i] = &OperationLog{Method: "POST", Path: "/api/v1/old", CreatedAt: base.Add(-time.Hour)}
	}
	for start := 0; start < len(old); start += maxBatch {
		end := min(start+maxBatch, len(old))
		insert(old[start:end]...)
	}
	deleted, err := logs.DeleteBefore(ctx, base.Add(-time.Minute))
	if err != nil || deleted != int64(len(old)) {
		t.Fatalf("DeleteBefore = %d, %v，想要 %d, <nil>", deleted, err, len(old))
	}
	// 之后的日志都还在
	if _, total, err := logs.List(ctx, OperationLogQuery{}); err != nil || total != 4 {
		t.Errorf("清理之后还剩 %d 条（err = %v），想要 4", total, err)
	}
	// 再清一次，已经没有符合条件的了
	if deleted, err := logs.DeleteBefore(ctx, base.Add(-time.Minute)); err != nil || deleted != 0 {
		t.Errorf("重复清理 DeleteBefore = %d, %v，想要 0, <nil>", deleted, err)
	}
}

func isCode(err error, code int) bool {
	var ce *errorx.CodeError
	return errors.As(err, &ce) && ce.Code == code
}
