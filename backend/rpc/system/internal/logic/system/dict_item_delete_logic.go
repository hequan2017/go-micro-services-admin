package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemDeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictItemDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemDeleteLogic {
	return &DictItemDeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictItemDelete 删除字典项。
func (l *DictItemDeleteLogic) DictItemDelete(in *pb.DictItemDeleteReq) (*pb.DictItemDeleteResp, error) {
	item, err := l.svcCtx.DictItems.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.DictItems.Delete(l.ctx, item.ID); err != nil {
		return nil, err
	}
	return &pb.DictItemDeleteResp{}, nil
}
