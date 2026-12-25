package log

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type OperationLogListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 操作日志列表
func NewOperationLogListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OperationLogListLogic {
	return &OperationLogListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// OperationLogList 分页查询操作日志，新的在前。
func (l *OperationLogListLogic) OperationLogList(req *types.OperationLogListReq) (resp *types.OperationLogListResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.OperationLogList); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.OperationLogList(l.ctx, &system.OperationLogListReq{
		Keyword:   req.Keyword,
		Module:    req.Module,
		Result:    req.Result,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Page:      req.Page,
		PageSize:  req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &types.OperationLogListResp{Total: result.Total, List: convert.OperationLogs(result.List)}, nil
}
