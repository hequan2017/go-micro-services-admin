package dict

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictTypeCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增字典类型
func NewDictTypeCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeCreateLogic {
	return &DictTypeCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictTypeCreate 新增字典类型，返回新字典的 ID。
func (l *DictTypeCreateLogic) DictTypeCreate(req *types.DictTypeCreateReq) (resp *types.DictTypeCreateResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictCreate); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.DictTypeCreate(l.ctx, &system.DictTypeCreateReq{
		Code:   req.Code,
		Name:   req.Name,
		Status: req.Status,
		Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &types.DictTypeCreateResp{Id: result.Id}, nil
}
