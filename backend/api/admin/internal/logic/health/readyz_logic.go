package health

import (
	"context"
	"errors"
	"strings"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReadyzLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 就绪探针：Redis 和各个 RPC 服务都连得上才返回 200，否则 503
func NewReadyzLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadyzLogic {
	return &ReadyzLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Readyz 在依赖都准备好时返回 200，否则返回 503，负载均衡据此决定要不要把流量打过来。
//
// 哪些依赖没准备好放在错误的原因里，由响应处理器写进日志。这个接口不需要登录，
// 响应里不透露内部的部署情况。
func (l *ReadyzLogic) Readyz() (resp *types.HealthResp, err error) {
	problems := l.svcCtx.Ready(l.ctx)
	if len(problems) > 0 {
		return nil, errorx.New(errorx.CodeServiceUnavailable, "依赖的服务未就绪").
			WithCause(errors.New(strings.Join(problems, ", ")))
	}
	return &types.HealthResp{Status: "up"}, nil
}
