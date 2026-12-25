package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type StatsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StatsLogic {
	return &StatsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Stats 返回用户、角色、菜单的数量，首页展示用。
func (l *StatsLogic) Stats(in *pb.StatsReq) (*pb.StatsResp, error) {
	users, err := l.svcCtx.Users.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	roles, err := l.svcCtx.Roles.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	menus, err := l.svcCtx.Menus.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	return &pb.StatsResp{UserCount: users, RoleCount: roles, MenuCount: menus}, nil
}
