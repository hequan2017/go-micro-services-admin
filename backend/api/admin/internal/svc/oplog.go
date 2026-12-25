package svc

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/oplog"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"
)

// oplogSink 把一批操作日志交给 system.rpc 落库。
// 操作日志的表归 system.rpc 所有，admin-api 只负责收集，不直接写库。
type oplogSink struct {
	client system.System
}

func (s oplogSink) Write(ctx context.Context, entries []*oplog.Entry) error {
	req := &system.OperationLogCreateReq{Logs: make([]*system.OperationLog, 0, len(entries))}
	for _, entry := range entries {
		req.Logs = append(req.Logs, &system.OperationLog{
			UserId:     entry.UserID,
			Username:   entry.Username,
			Module:     entry.Module,
			Name:       entry.Name,
			Method:     entry.Method,
			Path:       entry.Path,
			Params:     entry.Params,
			StatusCode: int32(entry.HTTPStatus),
			Code:       int32(entry.Code),
			Message:    entry.Message,
			ClientIp:   entry.ClientIP,
			UserAgent:  entry.UserAgent,
			DurationMs: entry.Duration.Milliseconds(),
			CreatedAt:  entry.Time.Unix(),
		})
	}
	_, err := s.client.OperationLogCreate(ctx, req)
	return err
}
