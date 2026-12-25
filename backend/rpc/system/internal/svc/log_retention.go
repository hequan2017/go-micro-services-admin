package svc

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	// logRetentionInitialDelay 是启动后第一次清理操作日志之前等的时间，避开启动时连库、写种子数据的那一段
	logRetentionInitialDelay = time.Minute
	// logRetentionInterval 是两次清理之间的间隔
	logRetentionInterval = 24 * time.Hour
	// logRetentionTimeout 是一次清理最多花多久。删除是分批的，超时之后剩下的留到下一次
	logRetentionTimeout = 10 * time.Minute
)

// StartOperationLogRetention 按 Config.OperationLogRetentionDays 自动清理过期的操作日志：
// 启动后先清一次，之后每天一次。配置为 0 时什么都不做，日志只能手动在页面上清理。
//
// 清理在后台进行，不挡启动；删除是分批的，不会长时间锁表。
func (svc *ServiceContext) StartOperationLogRetention() {
	days := svc.Config.OperationLogRetentionDays
	if days <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(logRetentionInterval)
		defer ticker.Stop()
		time.Sleep(logRetentionInitialDelay)
		svc.pruneOperationLogs(days)
		for range ticker.C {
			svc.pruneOperationLogs(days)
		}
	}()
}

func (svc *ServiceContext) pruneOperationLogs(days int) {
	before := time.Now().AddDate(0, 0, -days)
	ctx, cancel := context.WithTimeout(context.Background(), logRetentionTimeout)
	defer cancel()
	deleted, err := svc.OperationLogs.DeleteBefore(ctx, before)
	if err != nil {
		logx.Errorf("prune operation logs before %s: deleted %d rows, then failed: %v",
			before.Format(time.DateTime), deleted, err)
		return
	}
	if deleted > 0 {
		logx.Infof("pruned %d operation logs older than %d days", deleted, days)
	}
}
