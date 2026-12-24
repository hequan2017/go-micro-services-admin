package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetProfile 返回用户信息、可见的菜单树和权限码，前端用它渲染导航和按钮。
func (l *GetProfileLogic) GetProfile(in *pb.GetProfileReq) (*pb.GetProfileResp, error) {
	user, err := l.svcCtx.Users.FindById(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}

	menus, err := l.svcCtx.Menus.FindByUser(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	perms, isSuperAdmin, err := loadPerms(l.ctx, l.svcCtx, user)
	if err != nil {
		return nil, err
	}

	return &pb.GetProfileResp{
		User: toPBUser(user),
		// 按钮只用来标识权限，不是导航节点
		Menus: buildMenuTree(menus, func(menu *model.Menu) bool {
			return menu.Type != model.MenuTypeButton
		}),
		Perms:        perms,
		IsSuperAdmin: isSuperAdmin,
	}, nil
}
