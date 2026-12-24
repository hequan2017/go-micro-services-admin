package examplelogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewArticleDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleDetailLogic {
	return &ArticleDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ArticleDetail 查询单篇文章，不存在时返回 404。
func (l *ArticleDetailLogic) ArticleDetail(in *pb.ArticleDetailReq) (*pb.ArticleDetailResp, error) {
	article, err := l.svcCtx.Articles.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	return &pb.ArticleDetailResp{Article: toArticle(article)}, nil
}
