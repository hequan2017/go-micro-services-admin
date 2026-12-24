package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRoleDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleDetailLogic {
	return &RoleDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RoleDetail 返回角色信息和它绑定的菜单 ID，编辑界面用它回显。
func (l *RoleDetailLogic) RoleDetail(in *pb.RoleDetailReq) (*pb.RoleDetailResp, error) {
	role, err := l.svcCtx.Roles.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}

	menuIds, err := l.svcCtx.Roles.FindMenuIDs(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if menuIds == nil {
		menuIds = []uint64{}
	}

	return &pb.RoleDetailResp{Role: toPBRole(role), MenuIds: menuIds}, nil
}
