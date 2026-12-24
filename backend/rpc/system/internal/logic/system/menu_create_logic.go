package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMenuCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuCreateLogic {
	return &MenuCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// MenuCreate 新增菜单，返回新菜单的 ID。
func (l *MenuCreateLogic) MenuCreate(in *pb.MenuCreateReq) (*pb.MenuCreateResp, error) {
	menu := &model.Menu{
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
	if err := validateMenu(l.ctx, l.svcCtx, menu, 0); err != nil {
		return nil, err
	}

	if err := l.svcCtx.Menus.Insert(l.ctx, menu); err != nil {
		return nil, err
	}
	return &pb.MenuCreateResp{Id: menu.ID}, nil
}
