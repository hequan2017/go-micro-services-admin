package systemlogic

import (
	"context"
	"slices"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictDataLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictDataLogic {
	return &DictDataLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictData 按编码批量取字典数据，页面渲染时用：只有启用的字典和启用的字典项，
// 停用的、不认识的编码不在结果里。用到的字典通常不多，一次请求就能全拿回来。
func (l *DictDataLogic) DictData(in *pb.DictDataReq) (*pb.DictDataResp, error) {
	data := make(map[string]*pb.DictItems)
	if len(in.Codes) == 0 {
		return &pb.DictDataResp{Data: data}, nil
	}
	if len(in.Codes) > maxDictCodes {
		return nil, errorx.Newf(errorx.CodeInvalidParam, "一次最多取 %d 个字典", maxDictCodes)
	}
	codes := slices.Compact(slices.Sorted(slices.Values(in.Codes)))

	items, err := l.svcCtx.DictItems.FindEnabledByCodes(l.ctx, codes)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		group := data[item.TypeCode]
		if group == nil {
			group = &pb.DictItems{}
			data[item.TypeCode] = group
		}
		group.List = append(group.List, toPBDictItem(item))
	}
	return &pb.DictDataResp{Data: data}, nil
}
