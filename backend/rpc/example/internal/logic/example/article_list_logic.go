package examplelogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewArticleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleListLogic {
	return &ArticleListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ArticleList 分页查询文章。
func (l *ArticleListLogic) ArticleList(in *pb.ArticleListReq) (*pb.ArticleListResp, error) {
	offset, limit := database.Pagination(in.Page, in.PageSize, maxPageSize)
	articles, total, err := l.svcCtx.Articles.List(l.ctx, model.ArticleQuery{
		Keyword: in.Keyword,
		Offset:  offset,
		Limit:   limit,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*pb.Article, 0, len(articles))
	for _, article := range articles {
		list = append(list, toArticle(article))
	}
	return &pb.ArticleListResp{Total: total, List: list}, nil
}
