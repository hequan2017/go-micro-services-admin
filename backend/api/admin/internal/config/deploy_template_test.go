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
	raw, err := os.ReadFile("../../../../../deploy/config/admin-api.yaml")
	if err != nil {
		t.Fatalf("读取部署模板失败: %v", err)
	}
	t.Setenv("ADMIN_JWT_SECRET", "unit-test-secret")
	t.Setenv("REDIS_PASSWORD", "redis-pass")
	t.Setenv("NACOS_HOST", "nacos:8848")
	t.Setenv("NACOS_USERNAME", "nacos")
	t.Setenv("NACOS_PASSWORD", "nacos-pass")

	// go-zero 加载时也是对整个文件做 os.ExpandEnv
	var c Config
	if err := conf.LoadFromYamlBytes([]byte(os.ExpandEnv(string(raw))), &c); err != nil {
		t.Fatalf("部署模板加载失败: %v", err)
	}
	if c.Auth.AccessSecret != "unit-test-secret" || c.Auth.AccessExpire != 86400 {
		t.Errorf("Auth 没有按模板填上：%+v", c.Auth)
	}
	if c.Cache.Host != "redis:6379" || c.Cache.Pass != "redis-pass" {
		t.Errorf("Cache 没有按模板填上：%+v", c.Cache)
	}
	if !c.Nacos.Enabled || c.Nacos.Password != "nacos-pass" || len(c.Nacos.Hosts) != 1 || c.Nacos.Hosts[0] != "nacos:8848" {
		t.Errorf("Nacos 没有按模板填上：%+v", c.Nacos)
	}
	if err := c.Auth.Validate(); err != nil {
		t.Errorf("模板填出来的密钥没有通过校验: %v", err)
	}
	// 模板里不能有裸的美元符号：加载时整份文件都会被展开，注释里的也会被当成变量吃掉
	if dollars, placeholders := strings.Count(string(raw), "$"), strings.Count(string(raw), "${"); dollars != placeholders {
		t.Errorf("模板里有不是占位符的美元符号：%d 个，占位符只有 %d 个", dollars, placeholders)
	}
}

// 环境变量没设的时候占位符会变成空串。密钥为空的配置无论如何不能被放过：要么加载这一步失败，
// 要么（哪天 AccessSecret 被标成 optional 了）启动时的校验拦住
func TestDeployTemplateRejectsMissingSecret(t *testing.T) {
	raw, err := os.ReadFile("../../../../../deploy/config/admin-api.yaml")
	if err != nil {
		t.Fatalf("读取部署模板失败: %v", err)
	}
	t.Setenv("ADMIN_JWT_SECRET", "")

	var c Config
	err = conf.LoadFromYamlBytes([]byte(os.ExpandEnv(string(raw))), &c)
	if err != nil {
		// 现在的情况：没有标 optional 的字符串字段为空，go-zero 加载就报错
		if !strings.Contains(err.Error(), "AccessSecret") {
			t.Errorf("加载失败的原因不是 AccessSecret 为空: %v", err)
		}
		return
	}
	if err := c.Auth.Validate(); err == nil {
		t.Error("ADMIN_JWT_SECRET 没设，加载却通过了，这时 Validate 必须报错")
	}
}
