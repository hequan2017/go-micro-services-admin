package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMenuListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuListLogic {
	return &MenuListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// MenuList 返回完整的菜单树（含按钮），给菜单管理界面用。
// 当前用户可见的菜单走 GetProfile。
func (l *MenuListLogic) MenuList(_ *pb.MenuListReq) (*pb.MenuListResp, error) {
	menus, err := l.svcCtx.Menus.FindAll(l.ctx)
	if err != nil {
		return nil, err
	}

	tree := buildMenuTree(menus, func(*model.Menu) bool { return true })
	return &pb.MenuListResp{List: tree}, nil
}
