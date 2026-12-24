package example

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	example "github.com/hequan2017/go-micro-services-admin/rpc/example/client/example"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 文章详情
func NewArticleDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleDetailLogic {
	return &ArticleDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ArticleDetail 按 ID 查询文章，编辑表单用它回显。
func (l *ArticleDetailLogic) ArticleDetail(req *types.ArticleIdReq) (resp *types.ArticleDetailResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.ArticleList); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.Example.ArticleDetail(l.ctx, &example.ArticleDetailReq{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &types.ArticleDetailResp{Article: convert.Article(result.Article)}, nil
}
