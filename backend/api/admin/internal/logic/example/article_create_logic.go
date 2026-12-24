package example

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	example "github.com/hequan2017/go-micro-services-admin/rpc/example/client/example"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增文章
func NewArticleCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleCreateLogic {
	return &ArticleCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ArticleCreate 新增文章，返回新文章的 ID。
func (l *ArticleCreateLogic) ArticleCreate(req *types.ArticleCreateReq) (resp *types.ArticleCreateResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.ArticleCreate); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.Example.ArticleCreate(l.ctx, &example.ArticleCreateReq{
		Title:   req.Title,
		Content: req.Content,
		Status:  req.Status,
	})
	if err != nil {
		return nil, err
	}
	return &types.ArticleCreateResp{Id: result.Id}, nil
}
