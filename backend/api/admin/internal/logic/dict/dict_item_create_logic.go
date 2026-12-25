package dict

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增字典项
func NewDictItemCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemCreateLogic {
	return &DictItemCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictItemCreate 在一个字典下新增字典项，返回新字典项的 ID。
func (l *DictItemCreateLogic) DictItemCreate(req *types.DictItemCreateReq) (resp *types.DictItemCreateResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictCreate); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.DictItemCreate(l.ctx, &system.DictItemCreateReq{
		TypeCode: req.TypeCode,
		Label:    req.Label,
		Value:    req.Value,
		TagType:  req.TagType,
		Sort:     req.Sort,
		Status:   req.Status,
		Remark:   req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &types.DictItemCreateResp{Id: result.Id}, nil
}
