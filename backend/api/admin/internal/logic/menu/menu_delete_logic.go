package menu

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除菜单
func NewMenuDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuDeleteLogic {
	return &MenuDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// MenuDelete 删除没有子节点的菜单。
func (l *MenuDeleteLogic) MenuDelete(req *types.MenuIdReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.MenuDelete); err != nil {
		return err
	}

	_, err := l.svcCtx.System.MenuDelete(l.ctx, &system.MenuDeleteReq{Id: req.Id})
	return err
}
