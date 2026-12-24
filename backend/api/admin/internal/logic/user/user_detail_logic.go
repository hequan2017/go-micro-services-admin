package user

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/convert"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户详情
func NewUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDetailLogic {
	return &UserDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserDetail 按 ID 查询用户，编辑表单用它回显。
func (l *UserDetailLogic) UserDetail(req *types.UserIdReq) (resp *types.UserDetailResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.UserList); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.UserDetail(l.ctx, &system.UserDetailReq{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &types.UserDetailResp{User: convert.User(result.User)}, nil
}
