package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserPermsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserPermsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserPermsLogic {
	return &GetUserPermsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetUserPerms 返回用户的权限码和是否超级管理员，供 admin-api 做接口级权限校验。
func (l *GetUserPermsLogic) GetUserPerms(in *pb.GetUserPermsReq) (*pb.GetUserPermsResp, error) {
	user, err := l.svcCtx.Users.FindById(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}

	perms, isSuperAdmin, err := loadPerms(l.ctx, l.svcCtx, user)
	if err != nil {
		return nil, err
	}
	return &pb.GetUserPermsResp{Perms: perms, IsSuperAdmin: isSuperAdmin}, nil
}
