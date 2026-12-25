package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictItemCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemCreateLogic {
	return &DictItemCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictItemCreate 在一个字典下新增字典项，返回新字典项的 ID。
func (l *DictItemCreateLogic) DictItemCreate(in *pb.DictItemCreateReq) (*pb.DictItemCreateResp, error) {
	if err := requireDictType(l.ctx, l.svcCtx, in.TypeCode); err != nil {
		return nil, err
	}

	item := &model.DictItem{
		TypeCode: in.TypeCode,
		Label:    in.Label,
		Value:    in.Value,
		TagType:  in.TagType,
		Sort:     in.Sort,
		Status:   in.Status,
		Remark:   in.Remark,
	}
	if err := validateDictItem(item); err != nil {
		return nil, err
	}

	exists, err := l.svcCtx.DictItems.ExistsValue(l.ctx, item.TypeCode, item.Value, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorx.New(errorx.CodeAlreadyExists, "同一个字典下键值不能重复")
	}

	if err := l.svcCtx.DictItems.Insert(l.ctx, item); err != nil {
		return nil, err
	}
	return &pb.DictItemCreateResp{Id: item.ID}, nil
}
