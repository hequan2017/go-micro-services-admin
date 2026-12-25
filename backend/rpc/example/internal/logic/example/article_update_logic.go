package examplelogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleUpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewArticleUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleUpdateLogic {
	return &ArticleUpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ArticleUpdate 修改标题、内容、状态。
func (l *ArticleUpdateLogic) ArticleUpdate(in *pb.ArticleUpdateReq) (*pb.ArticleUpdateResp, error) {
	if err := validateTitle(in.Title); err != nil {
		return nil, err
	}
	if err := validateContent(in.Content); err != nil {
		return nil, err
	}

	article, err := l.svcCtx.Articles.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	article.Title = in.Title
	article.Content = in.Content
	article.Status = normalizeStatus(in.Status)
	if err := l.svcCtx.Articles.Update(l.ctx, article); err != nil {
		return nil, err
	}
	return &pb.ArticleUpdateResp{}, nil
}
