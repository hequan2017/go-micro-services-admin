package health

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HealthzLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 存活探针：进程还在就返回 200
func NewHealthzLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HealthzLogic {
	return &HealthzLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Healthz 只说明进程还在、能处理请求。
// 这里不检查 Redis 和 RPC：它们出问题时进程本身是健康的，重启解决不了，
// 拿它当存活探针的话，依赖一抖动实例就会被不停地重启。
func (l *HealthzLogic) Healthz() (resp *types.HealthResp, err error) {
	return &types.HealthResp{Status: "up"}, nil
}
