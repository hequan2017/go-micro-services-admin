package example

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	example "github.com/hequan2017/go-micro-services-admin/rpc/example/client/example"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除文章
func NewArticleDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleDeleteLogic {
	return &ArticleDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ArticleDelete 删除文章。
func (l *ArticleDeleteLogic) ArticleDelete(req *types.ArticleIdReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.ArticleDelete); err != nil {
		return err
	}

	_, err := l.svcCtx.Example.ArticleDelete(l.ctx, &example.ArticleDeleteReq{Id: req.Id})
	return err
}
