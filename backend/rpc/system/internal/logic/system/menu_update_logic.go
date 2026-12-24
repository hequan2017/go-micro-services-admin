package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuUpdateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMenuUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuUpdateLogic {
	return &MenuUpdateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// MenuUpdate 修改菜单。
func (l *MenuUpdateLogic) MenuUpdate(in *pb.MenuUpdateReq) (*pb.MenuUpdateResp, error) {
	menu := &model.Menu{
		ID:         in.Id,
		ParentID:   in.ParentId,
		Name:       in.Name,
		Path:       in.Path,
		Component:  in.Component,
		Type:       in.Type,
		Permission: in.Permission,
		Icon:       in.Icon,
		Sort:       in.Sort,
		Status:     in.Status,
	}
	if err := validateMenu(l.ctx, l.svcCtx, menu, in.Id); err != nil {
		return nil, err
	}

	// 有子节点时不能改成按钮，否则子节点没地方挂
	if menu.Type == model.MenuTypeButton {
		count, err := l.svcCtx.Menus.CountChildren(l.ctx, in.Id)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, errorx.New(errorx.CodeHasRelations, "该菜单下还有子菜单，不能改成按钮")
		}
	}

	// 换上级时不能挂到自己的子孙节点下面
	if menu.ParentID != 0 {
		cycle, err := wouldCycle(l.ctx, l.svcCtx, in.Id, menu.ParentID)
		if err != nil {
			return nil, err
		}
		if cycle {
			return nil, errorx.New(errorx.CodeInvalidParam, "上级菜单不能是自己的子菜单")
		}
	}

	if err := l.svcCtx.Menus.Update(l.ctx, menu); err != nil {
		return nil, err
	}
	// 显示状态或权限码可能变了，所有人的菜单和权限都要重新加载
	return &pb.MenuUpdateResp{}, auth.InvalidateAllPerms(l.ctx, l.svcCtx.Redis)
}
