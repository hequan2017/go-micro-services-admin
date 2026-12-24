package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleDeleteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRoleDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleDeleteLogic {
	return &RoleDeleteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RoleDelete 删除没有分配给任何用户的角色。
func (l *RoleDeleteLogic) RoleDelete(in *pb.RoleDeleteReq) (*pb.RoleDeleteResp, error) {
	role, err := l.svcCtx.Roles.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if role.Code == auth.SuperAdminRole {
		return nil, errorx.New(errorx.CodeInvalidParam, "内置的超级管理员角色不能删除")
	}

	count, err := l.svcCtx.Users.CountByRole(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errorx.Newf(errorx.CodeHasRelations, "还有 %d 个用户使用这个角色，请先解除分配", count)
	}

	if err := l.svcCtx.Roles.Delete(l.ctx, in.Id); err != nil {
		return nil, err
	}
	return &pb.RoleDeleteResp{}, nil
}
