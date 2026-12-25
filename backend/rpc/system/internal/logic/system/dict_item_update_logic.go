package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemUpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictItemUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemUpdateLogic {
	return &DictItemUpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictItemUpdate 修改字典项的显示名称、键值、标签样式、排序、状态、备注。所属的字典不能换。
func (l *DictItemUpdateLogic) DictItemUpdate(in *pb.DictItemUpdateReq) (*pb.DictItemUpdateResp, error) {
	item, err := l.svcCtx.DictItems.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}

	item.Label, item.Value, item.TagType = in.Label, in.Value, in.TagType
	item.Sort, item.Status, item.Remark = in.Sort, in.Status, in.Remark
	if err := validateDictItem(item); err != nil {
		return nil, err
	}

	exists, err := l.svcCtx.DictItems.ExistsValue(l.ctx, item.TypeCode, item.Value, item.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorx.New(errorx.CodeAlreadyExists, "同一个字典下键值不能重复")
	}

	if err := l.svcCtx.DictItems.Update(l.ctx, item); err != nil {
		return nil, err
	}
	return &pb.DictItemUpdateResp{}, nil
}
