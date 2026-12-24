package main

import (
	"flag"
	"fmt"

	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/config"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/handler"
	"github.com/hequan2017/go-micro-services-admin/api/admin/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/common/logmask"
	"github.com/hequan2017/go-micro-services-admin/common/result"

	"github.com/zeromicro/go-zero/core/conf"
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
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
