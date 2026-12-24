package example

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	example "github.com/hequan2017/go-micro-services-admin/rpc/example/client/example"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改文章
func NewArticleUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleUpdateLogic {
	return &ArticleUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ArticleUpdate 修改文章的标题、内容、状态。
func (l *ArticleUpdateLogic) ArticleUpdate(req *types.ArticleUpdateReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.ArticleUpdate); err != nil {
		return err
	}

	_, err := l.svcCtx.Example.ArticleUpdate(l.ctx, &example.ArticleUpdateReq{
		Id:      req.Id,
		Title:   req.Title,
		Content: req.Content,
		Status:  req.Status,
	})
	return err
}
