package dashboard

import (
	"context"
	"sync"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	example "github.com/hequan2017/go-micro-services-admin/rpc/example/client/example"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type SummaryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 首页统计
func NewSummaryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SummaryLogic {
	return &SummaryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Summary 汇总首页展示的数字。三个来源互不依赖，并行去取，总耗时取决于最慢的那个。
//
// 任何一个来源出错都整体报错：与其展示一组缺了项的数字，不如让前端提示加载失败并重试。
func (l *SummaryLogic) Summary() (resp *types.DashboardSummaryResp, err error) {
	var (
		wg       sync.WaitGroup
		stats    *system.StatsResp
		articles *example.ArticleCountResp
		online   int64
		// 每个来源一个位置，各自只写自己的，不需要加锁
		errs [3]error
	)

	wg.Go(func() {
		stats, errs[0] = l.svcCtx.System.Stats(l.ctx, &system.StatsReq{})
	})
	wg.Go(func() {
		articles, errs[1] = l.svcCtx.Example.ArticleCount(l.ctx, &example.ArticleCountReq{})
	})
	wg.Go(func() {
		online, errs[2] = l.svcCtx.Session.CountOnline(l.ctx)
	})
	wg.Wait()

	for _, e := range errs {
		if e != nil {
			return nil, e
		}
	}
	return &types.DashboardSummaryResp{
		TotalUsers:    stats.UserCount,
		TotalRoles:    stats.RoleCount,
		TotalArticles: articles.Count,
		OnlineUsers:   online,
	}, nil
}
