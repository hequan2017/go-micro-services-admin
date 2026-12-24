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

type UserListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户列表
func NewUserListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserListLogic {
	return &UserListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserList 分页查询用户。
func (l *UserListLogic) UserList(req *types.UserListReq) (resp *types.UserListResp, err error) {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.UserList); err != nil {
		return nil, err
	}

	result, err := l.svcCtx.System.UserList(l.ctx, &system.UserListReq{
		Keyword:  req.Keyword,
		Status:   convert.StatusFilter(req.Status),
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &types.UserListResp{Total: result.Total, List: convert.Users(result.List)}, nil
}
