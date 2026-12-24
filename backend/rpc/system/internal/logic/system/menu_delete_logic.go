package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type MenuDeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMenuDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuDeleteLogic {
	return &MenuDeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// MenuDelete 删除没有子节点的菜单，角色对它的引用会被一并清掉。
func (l *MenuDeleteLogic) MenuDelete(in *pb.MenuDeleteReq) (*pb.MenuDeleteResp, error) {
	if _, err := l.svcCtx.Menus.FindById(l.ctx, in.Id); err != nil {
		return nil, err
	}

	count, err := l.svcCtx.Menus.CountChildren(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errorx.Newf(errorx.CodeHasRelations, "该菜单下还有 %d 个子菜单，请先删除子菜单", count)
	}

	if err := l.svcCtx.Menus.Delete(l.ctx, in.Id); err != nil {
		return nil, err
	}
	return &pb.MenuDeleteResp{}, auth.InvalidateAllPerms(l.ctx, l.svcCtx.Redis)
}
