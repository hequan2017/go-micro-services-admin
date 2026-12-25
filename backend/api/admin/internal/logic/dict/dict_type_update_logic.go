package dict

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictTypeUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改字典类型
func NewDictTypeUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeUpdateLogic {
	return &DictTypeUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictTypeUpdate 修改字典类型的名称、状态、备注。编码不能改。
func (l *DictTypeUpdateLogic) DictTypeUpdate(req *types.DictTypeUpdateReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictUpdate); err != nil {
		return err
	}

	_, err := l.svcCtx.System.DictTypeUpdate(l.ctx, &system.DictTypeUpdateReq{
		Id:     req.Id,
		Name:   req.Name,
		Status: req.Status,
		Remark: req.Remark,
	})
	return err
}
