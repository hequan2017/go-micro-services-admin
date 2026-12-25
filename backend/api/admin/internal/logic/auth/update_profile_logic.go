package auth

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改自己的资料
func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateProfile 修改当前登录用户自己的资料，返回更新后的完整用户信息，前端直接拿它刷新本地状态。
// 字段校验和写入都在 system.rpc 里做，当前是哪个用户通过 gRPC 的 metadata 传过去。
func (l *UpdateProfileLogic) UpdateProfile(req *types.UpdateProfileReq) (resp *types.ProfileResp, err error) {
	_, err = l.svcCtx.System.UpdateProfile(l.ctx, &system.UpdateProfileReq{
		Nickname: req.Nickname,
		Email:    req.Email,
		Mobile:   req.Mobile,
		Avatar:   req.Avatar,
	})
	if err != nil {
		return nil, err
	}
	return loadProfile(l.ctx, l.svcCtx)
}
