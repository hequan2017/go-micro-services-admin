package oplog

import (
	"net/http"
	"strconv"
	"strings"
)

// Config 是日志中间件的配置。
type Config struct {
	// Prefix 是业务接口的公共前缀，只有这下面的请求才会被记录。留空时用 DefaultPrefix
	Prefix string
}

// DefaultPrefix 是业务接口的公共前缀，和 admin.api 里 @server 的 prefix 一致
const DefaultPrefix = "/api/v1"

func (c Config) withDefaults() Config {
	if c.Prefix == "" {
		c.Prefix = DefaultPrefix
	}
	return c
}

// route 描述一个接口：属于哪个模块、中文名称是什么
type route struct {
	module string
	name   string
}

// routes 的键是"请求方法 + 路径"，路径是去掉公共前缀之后的，其中的 ID 写成 :id。
// 新增会改动数据的接口时在这里加一行；不加也会被记录，名称显示成"方法 + 路径"。
var routes = map[string]route{
	"POST /auth/login":        {"auth", "登录"},
	"POST /auth/logout":       {"auth", "登出"},
	"PUT /auth/password":      {"auth", "修改密码"},
	"PUT /auth/profile":       {"auth", "修改资料"},
	"POST /users":             {"user", "新增用户"},
	"PUT /users/:id":          {"user", "修改用户"},
	"DELETE /users/:id":       {"user", "删除用户"},
	"PUT /users/:id/status":   {"user", "启停用户"},
	"PUT /users/:id/password": {"user", "重置密码"},
	"POST /roles":             {"role", "新增角色"},
	"PUT /roles/:id":          {"role", "修改角色"},
	"DELETE /roles/:id":       {"role", "删除角色"},
	"PUT /roles/:id/menus":    {"role", "分配权限"},
	"POST /menus":             {"menu", "新增菜单"},
	"PUT /menus/:id":          {"menu", "修改菜单"},
	"DELETE /menus/:id":       {"menu", "删除菜单"},
	"POST /articles":          {"article", "新增文章"},
	"PUT /articles/:id":       {"article", "修改文章"},
	"DELETE /articles/:id":    {"article", "删除文章"},
	"DELETE /logs":            {"log", "清理操作日志"},
	"POST /dict/types":        {"dict", "新增字典"},
	"PUT /dict/types/:id":     {"dict", "修改字典"},
	"DELETE /dict/types/:id":  {"dict", "删除字典"},
	"POST /dict/items":        {"dict", "新增字典项"},
	"PUT /dict/items/:id":     {"dict", "修改字典项"},
	"DELETE /dict/items/:id":  {"dict", "删除字典项"},
}

// Describe 按请求方法和路径判断它属于哪个模块、叫什么名字。
// 不在业务前缀下时返回两个空串。
func (c Config) Describe(method, path string) (module, name string) {
	// 去掉前缀时保留开头的 /，和 routes 里的键一致；前缀后面必须紧跟 /，/api/v1x 这样的不算
	relative, found := strings.CutPrefix(path, c.withDefaults().Prefix)
	if !found || !strings.HasPrefix(relative, "/") {
		return "", ""
	}
	pattern := method + " " + normalizePath(relative)
	if r, ok := routes[pattern]; ok {
		return r.module, r.name
	}
	// 没有登记过的接口：模块取路径的第一段，名称用方法和路径
	module, _, _ = strings.Cut(strings.TrimPrefix(relative, "/"), "/")
	return module, Truncate(pattern, MaxNameLength)
}

// normalizePath 把路径里的数字段换成 :id，这样 /users/12 和 /users/34 被当成同一个接口
func normalizePath(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		if segment != "" {
			if _, err := strconv.ParseUint(segment, 10, 64); err == nil {
				segments[i] = ":id"
			}
		}
	}
	return strings.Join(segments, "/")
}

// shouldRecord 判断一个请求要不要记：只记会改动数据的请求，而且要在业务前缀下。
// 查询不记：量大，也没有审计的价值。浏览器跨域预检用的 OPTIONS 也不记。
func (c Config) shouldRecord(method, path string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return strings.HasPrefix(path, c.withDefaults().Prefix+"/")
}
