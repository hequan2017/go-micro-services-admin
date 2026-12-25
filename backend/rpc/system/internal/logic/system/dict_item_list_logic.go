package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictItemListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemListLogic {
	return &DictItemListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictItemList 返回一个字典下的全部字典项，按排序值升序。
func (l *DictItemListLogic) DictItemList(in *pb.DictItemListReq) (*pb.DictItemListResp, error) {
	// 字典不存在时照实返回"记录不存在"，不然前端会把删掉的字典当成一个空字典
	if _, err := l.svcCtx.DictTypes.FindByCode(l.ctx, in.TypeCode); err != nil {
		return nil, err
	}

	items, err := l.svcCtx.DictItems.List(l.ctx, in.TypeCode)
	if err != nil {
		return nil, err
	}

	list := make([]*pb.DictItem, 0, len(items))
	for _, item := range items {
		list = append(list, toPBDictItem(item))
	}
	return &pb.DictItemListResp{List: list}, nil
}
