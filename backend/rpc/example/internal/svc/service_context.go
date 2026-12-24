package svc

import (
	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/config"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// ServiceContext 汇集 example 服务用到的依赖，各个 Logic 通过它访问。
type ServiceContext struct {
	Config config.Config
	// Articles 是 example 服务独占的数据访问对象
	Articles *model.ArticleModel
}

// NewServiceContext 初始化依赖：连库、迁移表结构、写入种子数据。
// 任何一步失败都会直接退出进程。
func NewServiceContext(c config.Config) *ServiceContext {
	db := database.MustConnect(c.DatabaseConf, &model.Article{})
	logx.Must(model.Seed(db))

	return &ServiceContext{
		Config:   c,
		Articles: model.NewArticleModel(db),
	}
}
