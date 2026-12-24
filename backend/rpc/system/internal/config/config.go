package config

import (
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/common/registry"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	// 数据库连接，yaml 里直接写在顶层：DataSource、MaxOpenConns 等
	database.DatabaseConf
	// Redis，存放登录会话和权限缓存，必须和 admin-api 配置成同一个实例
	Cache redis.RedisConf
	// Nacos 注册中心
	Nacos registry.NacosConf
}
