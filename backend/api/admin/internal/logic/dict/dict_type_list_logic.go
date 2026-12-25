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

type DictTypeListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 字典类型列表
func NewDictTypeListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeListLogic {
	return &DictTypeListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictTypeList 分页查询字典类型。
func (l *DictTypeListLogic) DictTypeList(req *types.DictTypeListReq) (resp *types.DictTypeListResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictList); err != nil {
		return nil, err
	}

	// 接口上用 -1 表示不限状态，RPC 那边用"不传"表示
	rpcReq := &system.DictTypeListReq{Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize}
	if req.Status == 0 || req.Status == 1 {
		status := uint32(req.Status)
		rpcReq.Status = &status
	}

	result, err := l.svcCtx.System.DictTypeList(l.ctx, rpcReq)
	if err != nil {
		return nil, err
	}
	return &types.DictTypeListResp{Total: result.Total, List: convert.DictTypes(result.List)}, nil
}
