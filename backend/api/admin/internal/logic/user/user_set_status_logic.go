package user

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/perm"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserSetStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 启用 / 禁用用户
func NewUserSetStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserSetStatusLogic {
	return &UserSetStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserSetStatus 启用或禁用用户。禁用后该用户会立即下线。
func (l *UserSetStatusLogic) UserSetStatus(req *types.UserSetStatusReq) error {
	if err := l.svcCtx.Checker.Assert(l.ctx, perm.UserSetStatus); err != nil {
		return err
	}

	_, err := l.svcCtx.System.UserSetStatus(l.ctx, &system.UserSetStatusReq{
		Id:     req.Id,
		Status: req.Status,
	})
	return err
}
