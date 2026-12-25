package auth

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/types"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/common/oplog"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 登录
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Login 校验用户名密码，签发 token，并把它记为有效的登录会话。
func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	// 登录接口没有登录态，操作日志里"是谁在尝试"要在这里告诉日志中间件（见 common/oplog）
	if entry := oplog.FromContext(l.ctx); entry != nil {
		entry.Username = req.Username
	}

	// 身份校验在 system.rpc 里做，token 由 API 服务签发，密钥不出这一层
	result, err := l.svcCtx.System.Login(l.ctx, &system.LoginReq{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}
	// 登录成功，按数据库里的规范写法记下操作人（用户名不区分大小写）
	if entry := oplog.FromContext(l.ctx); entry != nil {
		entry.UserID, entry.Username = result.UserId, result.Username
	}

	token, expiresIn, err := l.svcCtx.Config.Auth.Generate(result.UserId, result.Username)
	if err != nil {
		return nil, errorx.Wrap(err)
	}
	if err := l.svcCtx.Session.Login(l.ctx, result.UserId, token, int(expiresIn)); err != nil {
		return nil, err
	}

	return &types.LoginResp{Token: token, ExpiresIn: expiresIn}, nil
}
