package svc

import (
	"github.com/hequan2017/go-micro-services-admin/common/auth"
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/config"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// ServiceContext 汇集 system 服务用到的依赖，各个 Logic 通过它访问。
type ServiceContext struct {
	Config config.Config
	// Redis 与 admin-api 共用同一个实例：禁用用户时清会话，角色菜单变化时让权限缓存失效
	Redis *redis.Redis
	// Session 管理登录状态，禁用用户、重置密码后用它把人踢下线
	Session *auth.Session
	// Throttle 按用户名统计登录失败次数，失败太多次时暂时拒绝登录
	Throttle *auth.LoginThrottle
	// 下面几个是 system 服务独占的数据访问对象
	Users *model.UserModel
	Roles *model.RoleModel
	Menus *model.MenuModel
	// DictTypes、DictItems 是字典：类型和它下面的字典项
	DictTypes *model.DictTypeModel
	DictItems *model.DictItemModel
	// OperationLogs 存操作日志。日志由 admin-api 收集后报过来
	OperationLogs *model.OperationLogModel
}

// NewServiceContext 初始化依赖：连库、迁移表结构、写入种子数据、连接 Redis。
// 任何一步失败都会直接退出进程。
func NewServiceContext(c config.Config) *ServiceContext {
	// 先迁移被引用的表（roles、menus），再迁移带关联表的 users
	db := database.MustConnect(c.DatabaseConf,
		&model.Role{}, &model.Menu{}, &model.User{}, &model.OperationLog{}, &model.DictType{}, &model.DictItem{})
	logx.Must(model.Seed(db))

	rds := redis.MustNewRedis(c.Cache)
	return &ServiceContext{
		Config:        c,
		Redis:         rds,
		Session:       auth.NewSession(rds),
		Throttle:      auth.NewLoginThrottle(rds),
		Users:         model.NewUserModel(db),
		Roles:         model.NewRoleModel(db),
		Menus:         model.NewMenuModel(db),
		DictTypes:     model.NewDictTypeModel(db),
		DictItems:     model.NewDictItemModel(db),
		OperationLogs: model.NewOperationLogModel(db),
	}
}
