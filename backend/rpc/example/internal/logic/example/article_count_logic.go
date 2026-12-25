package examplelogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type ArticleCountLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewArticleCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ArticleCountLogic {
	return &ArticleCountLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ArticleCountLogic) ArticleCount(in *pb.ArticleCountReq) (*pb.ArticleCountResp, error) {
	// todo: add your logic here and delete this line

	return &pb.ArticleCountResp{}, nil
}
