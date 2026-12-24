package examplelogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleDeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewArticleDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleDeleteLogic {
	return &ArticleDeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ArticleDelete 删除文章，不存在时返回 404。
func (l *ArticleDeleteLogic) ArticleDelete(in *pb.ArticleDeleteReq) (*pb.ArticleDeleteResp, error) {
	if _, err := l.svcCtx.Articles.FindById(l.ctx, in.Id); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Articles.Delete(l.ctx, in.Id); err != nil {
		return nil, err
	}
	return &pb.ArticleDeleteResp{}, nil
}
