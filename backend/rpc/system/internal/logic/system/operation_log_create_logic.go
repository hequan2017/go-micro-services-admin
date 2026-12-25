package systemlogic

import (
	"context"
	"time"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type OperationLogCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOperationLogCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OperationLogCreateLogic {
	return &OperationLogCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// OperationLogCreate 批量写入 admin-api 报上来的操作日志。
// 这是服务之间的内部接口：日志里的操作人由 admin-api 填好，这里不看登录态，也不校验权限。
func (l *OperationLogCreateLogic) OperationLogCreate(in *pb.OperationLogCreateReq) (*pb.OperationLogCreateResp, error) {
	logs := make([]*model.OperationLog, 0, len(in.Logs))
	for _, item := range in.Logs {
		var createdAt time.Time
		// 0 表示发送方没有带时间，交给 model 按当前时间填
		if item.CreatedAt > 0 {
			createdAt = time.Unix(item.CreatedAt, 0)
		}
		logs = append(logs, &model.OperationLog{
			UserID:     item.UserId,
			Username:   item.Username,
			Module:     item.Module,
			Name:       item.Name,
			Method:     item.Method,
			Path:       item.Path,
			Params:     item.Params,
			StatusCode: int(item.StatusCode),
			Code:       int(item.Code),
			Message:    item.Message,
			ClientIP:   item.ClientIp,
			UserAgent:  item.UserAgent,
			DurationMs: item.DurationMs,
			CreatedAt:  createdAt,
		})
	}
	if err := l.svcCtx.OperationLogs.InsertBatch(l.ctx, logs); err != nil {
		return nil, err
	}
	return &pb.OperationLogCreateResp{}, nil
}
