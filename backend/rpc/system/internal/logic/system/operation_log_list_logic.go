package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type OperationLogListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOperationLogListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OperationLogListLogic {
	return &OperationLogListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 筛选结果的取值：0 不限，1 只看成功的，2 只看失败的
const (
	logResultSuccess int32 = 1
	logResultFailed  int32 = 2
)

// OperationLogList 分页查询操作日志，新的在前。
func (l *OperationLogListLogic) OperationLogList(in *pb.OperationLogListReq) (*pb.OperationLogListResp, error) {
	var failed *bool
	switch in.Result {
	case logResultSuccess:
		value := false
		failed = &value
	case logResultFailed:
		value := true
		failed = &value
	}

	offset, limit := database.Pagination(in.Page, in.PageSize, maxPageSize)
	logs, total, err := l.svcCtx.OperationLogs.List(l.ctx, model.OperationLogQuery{
		Keyword:   in.Keyword,
		Module:    in.Module,
		Failed:    failed,
		StartTime: in.StartTime,
		EndTime:   in.EndTime,
		Offset:    offset,
		Limit:     limit,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*pb.OperationLog, 0, len(logs))
	for _, log := range logs {
		list = append(list, toPBOperationLog(log))
	}
	return &pb.OperationLogListResp{Total: total, List: list}, nil
}

func toPBOperationLog(log *model.OperationLog) *pb.OperationLog {
	return &pb.OperationLog{
		Id:         log.ID,
		UserId:     log.UserID,
		Username:   log.Username,
		Module:     log.Module,
		Name:       log.Name,
		Method:     log.Method,
		Path:       log.Path,
		Params:     log.Params,
		StatusCode: int32(log.StatusCode),
		Code:       int32(log.Code),
		Message:    log.Message,
		ClientIp:   log.ClientIP,
		UserAgent:  log.UserAgent,
		DurationMs: log.DurationMs,
		CreatedAt:  log.CreatedAt.Unix(),
	}
}
