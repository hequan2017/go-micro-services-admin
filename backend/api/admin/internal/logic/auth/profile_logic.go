package auth

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	"github.com/hequan2017/go-micro-services-admin/common/ctxdata"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 当前用户信息
func NewProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileLogic {
	return &ProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Profile 返回当前登录用户的资料、可见菜单树和权限码，前端用它渲染导航和按钮。
func (l *ProfileLogic) Profile() (resp *types.ProfileResp, err error) {
	userID := ctxdata.UserID(l.ctx)
	result, err := l.svcCtx.System.GetProfile(l.ctx, &system.GetProfileReq{UserId: userID})
	if err != nil {
		return nil, err
	}

	return &types.ProfileResp{
		UserId:       result.User.Id,
		Username:     result.User.Username,
		Nickname:     result.User.Nickname,
		Avatar:       result.User.Avatar,
		Roles:        convert.NonNil(result.User.RoleNames),
		Perms:        convert.NonNil(result.Perms),
		IsSuperAdmin: result.IsSuperAdmin,
		Menus:        convert.Menus(result.Menus),
	}, nil
}
