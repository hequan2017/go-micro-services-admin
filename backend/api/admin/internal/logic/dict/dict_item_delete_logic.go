package dict

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictItemDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除字典项
func NewDictItemDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictItemDeleteLogic {
	return &DictItemDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictItemDelete 删除字典项。
func (l *DictItemDeleteLogic) DictItemDelete(req *types.DictItemIdReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictDelete); err != nil {
		return err
	}

	_, err := l.svcCtx.System.DictItemDelete(l.ctx, &system.DictItemDeleteReq{Id: req.Id})
	return err
}
