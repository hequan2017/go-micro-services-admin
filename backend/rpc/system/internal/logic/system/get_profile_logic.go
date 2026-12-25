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

	perms, isSuperAdmin, err := loadPerms(l.ctx, l.svcCtx, user)
	if err != nil {
		return nil, err
	}

	var menus []*model.Menu
	if isSuperAdmin {
		// 超级管理员不受权限码限制，菜单也应该是全的。否则在菜单管理里新加一个页面之后，
		// 得先把它分配给"超级管理员"角色，自己才能在侧边栏里看到它。
		// 被隐藏（status = 0）的菜单照旧不显示，那是管理员明确不想看到的
		menus, err = l.svcCtx.Menus.FindEnabled(l.ctx)
	} else {
		menus, err = l.svcCtx.Menus.FindByUser(l.ctx, in.UserId)
	}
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
