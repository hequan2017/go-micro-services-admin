package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRoleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleListLogic {
	return &RoleListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RoleList 分页查询角色。
func (l *RoleListLogic) RoleList(in *pb.RoleListReq) (*pb.RoleListResp, error) {
	offset, limit := database.Pagination(in.Page, in.PageSize, maxPageSize)
	roles, total, err := l.svcCtx.Roles.List(l.ctx, model.RoleQuery{
		Keyword: in.Keyword,
		Offset:  offset,
		Limit:   limit,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*pb.Role, 0, len(roles))
	for _, role := range roles {
		list = append(list, toPBRole(role))
	}
	return &pb.RoleListResp{Total: total, List: list}, nil
}
