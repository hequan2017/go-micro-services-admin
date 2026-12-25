package dict

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 字典项列表
func NewDictItemListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemListLogic {
	return &DictItemListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictItemList 返回一个字典下的全部字典项，按排序值升序。
func (l *DictItemListLogic) DictItemList(req *types.DictItemListReq) (resp *types.DictItemListResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictList); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.DictItemList(l.ctx, &system.DictItemListReq{TypeCode: req.TypeCode})
	if err != nil {
		return nil, err
	}
	return &types.DictItemListResp{List: convert.DictItems(result.List)}, nil
}
