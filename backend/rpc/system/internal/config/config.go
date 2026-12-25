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
	// OperationLogRetentionDays 是操作日志保留多少天：启动后清理一次，之后每天清理一次，删除这么多天之前的日志。
	// 不写或写 0 表示不自动清理。必须标成 optional：go-zero 要求配置文件里出现每一个字段，
	// 不标的话已有的部署加上这个版本之后，用原来的配置文件就启动不了了
	OperationLogRetentionDays int `json:",optional"`
}
