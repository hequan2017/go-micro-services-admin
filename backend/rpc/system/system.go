package main

import (
	"flag"
	"fmt"

	"github.com/hequan2017/go-micro-services-admin/common/interceptor"
	"github.com/hequan2017/go-micro-services-admin/common/logmask"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/config"
	systemServer "github.com/hequan2017/go-micro-services-admin/rpc/system/internal/server/system"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/system.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	// conf.UseEnv() 让 yaml 里的 ${VAR} 会读取环境变量，生产环境用它注入密码
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	ctx := svc.NewServiceContext(c)
	// 配了保留天数时，在后台自动清理过期的操作日志
	ctx.StartOperationLogRetention()

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterSystemServer(grpcServer, systemServer.NewSystemServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	// 还原 API 服务传过来的调用者身份，并把业务错误编码进 gRPC status
	s.AddUnaryInterceptors(interceptor.UnaryServer())
	defer s.Stop()

	// RPC 调用失败或很慢时 go-zero 会打印请求内容，登录请求里有明文密码，这里统一脱敏。
	// 必须放在 MustNewServer 之后：那之后日志才初始化完
	logmask.Install()

	// 注册到 Nacos，进程退出时自动注销
	c.Nacos.MustRegister(c.Name, c.ListenOn)

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
