package menu

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改菜单
func NewMenuUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuUpdateLogic {
	return &MenuUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// MenuUpdate 修改菜单。
func (l *MenuUpdateLogic) MenuUpdate(req *types.MenuUpdateReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.MenuUpdate); err != nil {
		return err
	}

	_, err := l.svcCtx.System.MenuUpdate(l.ctx, &system.MenuUpdateReq{
		Id:         req.Id,
		ParentId:   req.ParentId,
		Name:       req.Name,
		Path:       req.Path,
		Component:  req.Component,
		Type:       req.Type,
		Permission: req.Permission,
		Icon:       req.Icon,
		Sort:       req.Sort,
		Status:     req.Status,
	})
	return err
}
