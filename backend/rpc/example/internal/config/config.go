package config

import (
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/common/registry"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	// 数据库连接，yaml 里直接写在顶层：DataSource、MaxOpenConns 等
	database.DatabaseConf
	// Nacos 注册中心
	Nacos registry.NacosConf
}
