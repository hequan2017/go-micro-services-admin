package menu

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增菜单
func NewMenuCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuCreateLogic {
	return &MenuCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// MenuCreate 新增菜单，返回新菜单的 ID。
func (l *MenuCreateLogic) MenuCreate(req *types.MenuCreateReq) (resp *types.MenuCreateResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.MenuCreate); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.MenuCreate(l.ctx, &system.MenuCreateReq{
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
	if err != nil {
		return nil, err
	}
	return &types.MenuCreateResp{Id: result.Id}, nil
}
