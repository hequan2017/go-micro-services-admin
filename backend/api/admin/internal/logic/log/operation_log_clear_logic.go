package log

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type OperationLogClearLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 清理操作日志
func NewOperationLogClearLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OperationLogClearLogic {
	return &OperationLogClearLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// OperationLogClear 删除某个时间之前的操作日志，返回删掉的条数。
// 这次清理本身也会被记进日志：那一条是在清理之后才写进去的，不会被自己删掉。
func (l *OperationLogClearLogic) OperationLogClear(req *types.OperationLogClearReq) (resp *types.OperationLogClearResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.OperationLogClear); err != nil {
		return nil, err
	}
	if req.Before <= 0 {
		return nil, errorx.New(errorx.CodeInvalidParam, "请指定清理哪个时间之前的日志")
	}

	result, err := l.svcCtx.System.OperationLogClear(l.ctx, &system.OperationLogClearReq{Before: req.Before})
	if err != nil {
		return nil, err
	}
	return &types.OperationLogClearResp{Deleted: result.Deleted}, nil
}
