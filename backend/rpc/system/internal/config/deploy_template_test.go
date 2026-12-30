package config

import (
	"os"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

// 部署用的配置模板必须能原样加载进 Config：这里新加了必填字段而模板没跟上，容器就起不来。
// 模板的值全从环境变量来，和 compose 里 environment 的变量名一一对应
func TestDeployTemplateLoads(t *testing.T) {
	raw, err := os.ReadFile("../../../../../deploy/config/system.yaml")
	if err != nil {
		t.Fatalf("读取部署模板失败: %v", err)
	}
	t.Setenv("MYSQL_ROOT_PASSWORD", "mysql-pass")
	t.Setenv("REDIS_PASSWORD", "redis-pass")
	t.Setenv("NACOS_HOST", "nacos:8848")
	t.Setenv("NACOS_USERNAME", "nacos")
	t.Setenv("NACOS_PASSWORD", "nacos-pass")

	// go-zero 加载时也是对整个文件做 os.ExpandEnv
	var c Config
	if err := conf.LoadFromYamlBytes([]byte(os.ExpandEnv(string(raw))), &c); err != nil {
		t.Fatalf("部署模板加载失败: %v", err)
	}
	if c.DataSource != "root:mysql-pass@tcp(mysql:3306)/admin_system" {
		t.Errorf("DataSource 没有按模板填上：%q", c.DataSource)
	}
	if c.OperationLogRetentionDays != 90 {
		t.Errorf("OperationLogRetentionDays = %d，想要 90", c.OperationLogRetentionDays)
	}
	if c.Cache.Host != "redis:6379" || c.Cache.Pass != "redis-pass" {
		t.Errorf("Cache 没有按模板填上：%+v", c.Cache)
	}
	if !c.Nacos.Enabled || c.Nacos.Password != "nacos-pass" || len(c.Nacos.Hosts) != 1 || c.Nacos.Hosts[0] != "nacos:8848" {
		t.Errorf("Nacos 没有按模板填上：%+v", c.Nacos)
	}
	// 模板里不能有裸的美元符号：加载时整份文件都会被展开，注释里的也会被当成变量吃掉
	if dollars, placeholders := strings.Count(string(raw), "$"), strings.Count(string(raw), "${"); dollars != placeholders {
		t.Errorf("模板里有不是占位符的美元符号：%d 个，占位符只有 %d 个", dollars, placeholders)
	}
}
