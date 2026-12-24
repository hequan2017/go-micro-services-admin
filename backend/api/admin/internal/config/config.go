package config

import (
	"github.com/hequan2017/go-micro-services-admin/common/jwtx"
	"github.com/hequan2017/go-micro-services-admin/common/registry"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	// access token 的签名密钥和有效期
	Auth jwtx.Config
	// Redis，存放登录会话和权限缓存，必须和 system.rpc 配置成同一个实例
	Cache redis.RedisConf
	// Nacos 注册中心。Enabled 时下面两个 RPC 的连接地址由它生成
	Nacos registry.NacosConf

	// RPC 客户端。走 Nacos 时只需要关心超时；
	// 不用 Nacos 的话把上面 Nacos.Enabled 改成 false，并在这里写 Endpoints 直连
	SystemRpc  zrpc.RpcClientConf
	ExampleRpc zrpc.RpcClientConf
}
