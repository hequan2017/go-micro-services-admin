package examplelogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewArticleCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleCreateLogic {
	return &ArticleCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ArticleCreate 新增文章，返回新记录的 ID。
func (l *ArticleCreateLogic) ArticleCreate(in *pb.ArticleCreateReq) (*pb.ArticleCreateResp, error) {
	if err := validateTitle(in.Title); err != nil {
		return nil, err
	}
	if err := validateContent(in.Content); err != nil {
		return nil, err
	}

	article := &model.Article{
		Title:   in.Title,
		Content: in.Content,
		Status:  normalizeStatus(in.Status),
	}
	if err := l.svcCtx.Articles.Insert(l.ctx, article); err != nil {
		return nil, err
	}
	return &pb.ArticleCreateResp{Id: article.ID}, nil
}
