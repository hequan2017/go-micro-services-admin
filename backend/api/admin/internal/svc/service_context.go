package svc

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/config"
	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/interceptor"
	"github.com/hequan2017/go-micro-services-admin/common/middleware"
	example "github.com/hequan2017/go-micro-services-admin/rpc/example/client/example"
	system "github.com/hequan2017/go-micro-services-admin/rpc/system/client/system"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
)

// ServiceContext 汇集 admin-api 用到的依赖，各个 Logic 通过它访问。
type ServiceContext struct {
	Config config.Config
	// Auth 是登录校验中间件，在 admin.api 里用 @server(middleware: Auth) 声明
	Auth rest.Middleware
	// Checker 做接口级权限校验，Logic 里调用 Checker.Assert(ctx, perm.UserCreate)
	Checker *auth.Authorizer
	// Session 管理登录状态，登录成功后调用 Session.Login
	Session *auth.Session
	// 两个 RPC 服务的客户端
	System  system.System
	Example example.Example
}

// NewServiceContext 初始化依赖。
func NewServiceContext(c config.Config) *ServiceContext {
	// 走 Nacos 时由它生成连接地址，否则用 yaml 里的 Endpoints 直连。
	// go-zero 优先用 Endpoints，这里顺手清掉，免得 yaml 里残留的直连地址把 Nacos 绕过去。
	if c.Nacos.Enabled {
		if len(c.Nacos.Hosts) == 0 {
			// 不在这里拦住的话，要到第一次调用 RPC 时才会报错
			logx.Must(errors.New("Nacos.Enabled is true but Nacos.Hosts is empty"))
		}
		c.SystemRpc.Endpoints = nil
		c.SystemRpc.Target = c.Nacos.Target("system.rpc")
		c.ExampleRpc.Endpoints = nil
		c.ExampleRpc.Target = c.Nacos.Target("example.rpc")
	}

	rds := redis.MustNewRedis(c.Cache)
	session := auth.NewSession(rds)

	// NonBlock 模式下 RPC 服务没启动也能先起来，客户端会等注册中心推送可用实例。
	// UnaryClient 负责透传当前用户、还原 RPC 侧的业务错误码。
	systemConn := zrpc.MustNewClient(c.SystemRpc,
		zrpc.WithUnaryClientInterceptor(interceptor.UnaryClient()))
	exampleConn := zrpc.MustNewClient(c.ExampleRpc,
		zrpc.WithUnaryClientInterceptor(interceptor.UnaryClient()))
	waitRpcReady(map[string]*grpc.ClientConn{"system.rpc": systemConn.Conn(), "example.rpc": exampleConn.Conn()})

	systemRpc := system.NewSystem(systemConn)
	exampleRpc := example.NewExample(exampleConn)

	return &ServiceContext{
		Config:  c,
		Auth:    middleware.NewAuth(c.Auth, session).Handle,
		Checker: auth.NewAuthorizer(auth.NewPermCache(rds, permProvider{systemRpc})),
		Session: session,
		System:  systemRpc,
		Example: exampleRpc,
	}
}

// rpcReadyTimeout 是启动时等 RPC 连接就绪的最长时间
const rpcReadyTimeout = 10 * time.Second

// waitRpcReady 等各个 RPC 服务的连接就绪后再返回，总共最多等 rpcReadyTimeout。
//
// zrpc 客户端默认不阻塞：创建好连接就返回，可用地址由注册中心稍后才推送过来，
// 在此之前发出去的请求会一直等到超时。所以先等一等再开始对外服务。
// 超时也照常启动，只打一条日志，比如 example.rpc 没有部署的时候。
func waitRpcReady(conns map[string]*grpc.ClientConn) {
	ctx, cancel := context.WithTimeout(context.Background(), rpcReadyTimeout)
	defer cancel()

	var wg sync.WaitGroup
	for _, conn := range conns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			waitReady(ctx, conn)
		}()
	}
	wg.Wait()

	for name, conn := range conns {
		if conn.GetState() != connectivity.Ready {
			logx.WithContext(ctx).Errorf("rpc %s is not ready after %s, requests to it will fail until it is available",
				name, rpcReadyTimeout)
		}
	}
}

// waitReady 阻塞到连接变为 Ready、连接被关闭，或者 ctx 结束
func waitReady(ctx context.Context, conn *grpc.ClientConn) {
	for {
		state := conn.GetState()
		if state == connectivity.Ready || state == connectivity.Shutdown || ctx.Err() != nil {
			return
		}
		// 返回 false 表示 ctx 已经结束
		if !conn.WaitForStateChange(ctx, state) {
			return
		}
	}
}

// permProvider 把 system.rpc 的 GetUserPerms 适配成权限缓存的回源函数。
type permProvider struct {
	client system.System
}

func (p permProvider) GetUserPerms(ctx context.Context, userID uint64) (*auth.PermData, error) {
	resp, err := p.client.GetUserPerms(ctx, &system.GetUserPermsReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	return &auth.PermData{Perms: resp.Perms, IsSuperAdmin: resp.IsSuperAdmin}, nil
}
