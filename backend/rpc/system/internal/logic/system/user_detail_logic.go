package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDetailLogic {
	return &UserDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UserDetail 按 ID 查询用户，不存在时返回 404。
func (l *UserDetailLogic) UserDetail(in *pb.UserDetailReq) (*pb.UserDetailResp, error) {
	user, err := l.svcCtx.Users.FindById(l.ctx, in.Id)
	if err != nil {
		return nil, err
	}
	return &pb.UserDetailResp{User: toPBUser(user)}, nil
}
