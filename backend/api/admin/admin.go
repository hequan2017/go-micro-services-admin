package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/config"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/handler"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/common/logmask"
	"github.com/hequan2017/go-micro-services-admin/common/oplog"
	"github.com/hequan2017/go-micro-services-admin/common/result"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/admin-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	// conf.UseEnv() 让 yaml 里的 ${VAR} 会读取环境变量，生产环境用它注入密钥和密码
	conf.MustLoad(*configFile, &c, conf.UseEnv())

	// WithCors 允许跨域：本地开发走 Vite 代理用不到，部署后前后端域名不同时需要
	server := rest.MustNewServer(c.RestConf, rest.WithCors())
	defer server.Stop()

	// 接口返回 5xx 时 go-zero 会把整个请求（含 Authorization 头和请求体）转储进日志，这里统一脱敏。
	// 必须放在 MustNewServer 之后：那之后日志才初始化完
	logmask.Install()

	// 所有响应统一成 {code, msg, data}
	result.Init()
	ctx := svc.NewServiceContext(c)

	// 操作日志是全局中间件：所有接口都经过它，包括不带登录态的登录接口（登录成功和失败都要记）
	server.Use(oplog.Middleware(ctx.OpLog, oplog.Config{}))
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()

	// 走到这里说明服务已经停下，不会再有请求进来。把内存里攒着的操作日志发出去。
	// go-zero 收到退出信号后过几秒会强制退出进程，所以最多只等这么久，发不出去的只能丢掉
	flushCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := ctx.OpLog.Close(flushCtx); err != nil {
		logx.Errorf("flush operation logs before exit: %v", err)
	}
}
