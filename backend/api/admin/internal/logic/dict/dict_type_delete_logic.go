package dict

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictTypeDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除字典类型
func NewDictTypeDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeDeleteLogic {
	return &DictTypeDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DictTypeDelete 删除没有字典项的字典类型。
func (l *DictTypeDeleteLogic) DictTypeDelete(req *types.DictTypeIdReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.DictDelete); err != nil {
		return err
	}

	_, err := l.svcCtx.System.DictTypeDelete(l.ctx, &system.DictTypeDeleteReq{Id: req.Id})
	return err
}
