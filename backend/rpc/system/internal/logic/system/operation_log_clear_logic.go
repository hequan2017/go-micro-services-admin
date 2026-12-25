package systemlogic

import (
	"context"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type OperationLogClearLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOperationLogClearLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OperationLogClearLogic {
	return &OperationLogClearLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// OperationLogClear 删除某个时间之前的操作日志，返回删掉的条数。
// 删除本身也是一次操作，admin-api 会把它记进日志，所以"谁清过日志"是查得到的。
func (l *OperationLogClearLogic) OperationLogClear(in *pb.OperationLogClearReq) (*pb.OperationLogClearResp, error) {
	if in.Before <= 0 {
		return nil, errorx.New(errorx.CodeInvalidParam, "请指定清理哪个时间之前的日志")
	}
	deleted, err := l.svcCtx.OperationLogs.DeleteBefore(l.ctx, time.Unix(in.Before, 0))
	if err != nil {
		return nil, err
	}
	return &pb.OperationLogClearResp{Deleted: deleted}, nil
}
