package convert

import (
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"
)

// OperationLog 转换操作日志。
func OperationLog(log *system.OperationLog) types.OperationLog {
	return types.OperationLog{
		Id:         log.Id,
		UserId:     log.UserId,
		Username:   log.Username,
		Module:     log.Module,
		Name:       log.Name,
		Method:     log.Method,
		Path:       log.Path,
		Params:     log.Params,
		StatusCode: int(log.StatusCode),
		Code:       int(log.Code),
		Message:    log.Message,
		ClientIp:   log.ClientIp,
		UserAgent:  log.UserAgent,
		DurationMs: log.DurationMs,
		CreatedAt:  log.CreatedAt,
	}
}

// OperationLogs 转换操作日志列表。
func OperationLogs(logs []*system.OperationLog) []types.OperationLog {
	result := make([]types.OperationLog, 0, len(logs))
	for _, log := range logs {
		result = append(result, OperationLog(log))
	}
	return result
}
