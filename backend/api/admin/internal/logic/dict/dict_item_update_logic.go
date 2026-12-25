package dict

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改字典项
func NewDictItemUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemUpdateLogic {
	return &DictItemUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictItemUpdate 修改字典项的显示名称、键值、标签样式、排序、状态、备注。所属的字典不能换。
func (l *DictItemUpdateLogic) DictItemUpdate(req *types.DictItemUpdateReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictUpdate); err != nil {
		return err
	}

	_, err := l.svcCtx.System.DictItemUpdate(l.ctx, &system.DictItemUpdateReq{
		Id:      req.Id,
		Label:   req.Label,
		Value:   req.Value,
		TagType: req.TagType,
		Sort:    req.Sort,
		Status:  req.Status,
		Remark:  req.Remark,
	})
	return err
}
