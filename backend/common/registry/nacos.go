// Package registry 封装 Nacos 的注册与发现，底层是 go-zero 官方的树外扩展
// github.com/zeromicro/zero-contrib/zrpc/registry/nacos。
//
// RPC 服务启动时调用 NacosConf.MustRegister 把自己注册上去；
// API 服务的 yaml 里写一个 Nacos 配置块，再用 NacosConf.Target 生成各个 RPC 的连接地址。
//
// 连接目标里只写服务名（goms-nacos:///system.rpc），账号密码留在进程内存里，
// 由本包注册的 resolver 在建立连接时取出来交给扩展。
// 不直接用扩展自带的写法（nacos://user:pass@host/service），是因为 grpc 和 go-zero
// 都会把连接目标写进日志，那样 Nacos 的密码就会落到日志文件里。
//
// 另外规避了扩展的两个限制：
//   - Target URL 的 timeout 参数会被当成"纳秒数值 = 毫秒"使用，所以不传，走 SDK 默认的 10 秒；
//   - resolver 只支持单个 Nacos 地址，所以 Hosts 只取第一个。
package registry

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/netx"
	nacosregistry "github.com/zeromicro/zero-contrib/zrpc/registry/nacos"
	"golang.org/x/net/http/httpproxy"
	"google.golang.org/grpc/resolver"
)

const (
	// 本包注册的 resolver 方案名
	targetScheme = "goms-nacos"
	// zero-contrib 注册的 resolver 方案名
	nacosScheme = "nacos"
)

// connections 按服务名保存 Nacos 连接信息：Target 写入，resolver 读取
var connections sync.Map // map[string]NacosConf

// warnedHosts 记录已经提醒过"走了代理"的 Nacos 地址，同一个地址只提醒一次
var warnedHosts sync.Map // map[string]struct{}

func init() {
	resolver.Register(&targetBuilder{})

	// 扩展的 resolver 从环境变量里读日志和缓存目录，这里给一个跨平台的默认值
	base := filepath.Join(os.TempDir(), "goms", "nacos")
	setDefaultEnv("NACOS_LOG_DIR", filepath.Join(base, "log"))
	setDefaultEnv("NACOS_CACHE_DIR", filepath.Join(base, "cache"))
	setDefaultEnv("NACOS_LOG_LEVEL", "warn")
	// 下面两个开关扩展只认环境变量，写在连接地址的参数里会解析失败。

	// 服务一个实例都没有时也让 resolver 收到通知，调用会立刻返回"无可用实例"，而不是一直等到超时
	setDefaultEnv("NACOS_UPDATE_CACHE_WHEN_EMPTY", "true")
	// 启动时不读 SDK 落在磁盘上的服务列表缓存。resolver 只在列表变化时才被通知，
	// 读了缓存之后，服务端返回的列表会和缓存里的一样，resolver 就一直收不到通知，调用全部超时
	setDefaultEnv("NACOS_NOT_LOAD_CACHE_AT_START", "true")
}

// NacosConf 是各服务 yaml 里 Nacos 配置块的结构。
type NacosConf struct {
	// 关闭后 RPC 服务不注册，API 服务只能用 Endpoints 直连，方便没有 Nacos 的环境调试。
	Enabled bool `json:",default=true"`
	// Nacos 地址列表，形如 127.0.0.1:8848；注册时可以写多个组成集群
	Hosts []string `json:",optional"`
	// 命名空间 ID，留空即 public
	NamespaceId string `json:",optional"`
	GroupName   string `json:",default=DEFAULT_GROUP"`
	Username    string `json:",optional"`
	Password    string `json:",optional"`
	// 注册到 Nacos 的 IP。留空时：监听 0.0.0.0 会自动取内网 IP，否则取监听地址里的 IP。
	// 多网卡（VPN、虚拟网卡）环境下建议显式指定。
	IP     string  `json:",optional"`
	Weight float64 `json:",default=1"`
}

// MustRegister 把当前 RPC 服务实例注册到 Nacos，进程退出时自动注销；失败直接退出进程。
func (c NacosConf) MustRegister(serviceName, listenOn string) {
	if !c.Enabled {
		return
	}
	warnIfProxied(serviceName, c.Hosts)

	servers := make([]constant.ServerConfig, 0, len(c.Hosts))
	for _, host := range c.Hosts {
		ip, portText, err := net.SplitHostPort(host)
		if err != nil {
			logx.Must(fmt.Errorf("invalid nacos host %q: %w", host, err))
		}
		port, err := strconv.ParseUint(portText, 10, 16)
		if err != nil {
			logx.Must(fmt.Errorf("invalid nacos port in %q: %w", host, err))
		}
		servers = append(servers, *constant.NewServerConfig(ip, port))
	}

	// 扩展只拿 listenOn 来推算注册地址，所以直接给它"IP:端口"即可
	addr := listenOn
	if c.IP != "" {
		_, portText, err := net.SplitHostPort(listenOn)
		if err != nil {
			logx.Must(fmt.Errorf("invalid ListenOn %q: %w", listenOn, err))
		}
		addr = net.JoinHostPort(c.IP, portText)
	}

	clientConfig := c.clientConfig(5000)
	clientConfig.LogDir = os.Getenv("NACOS_LOG_DIR")
	clientConfig.CacheDir = os.Getenv("NACOS_CACHE_DIR")
	clientConfig.LogLevel = os.Getenv("NACOS_LOG_LEVEL")

	err := nacosregistry.RegisterService(nacosregistry.NewNacosConfig(serviceName, addr, servers, clientConfig,
		nacosregistry.WithGroup(c.GroupName),
		nacosregistry.WithWeight(c.Weight)))
	logx.Must(err)
	logx.Infof("registered %s at %s to nacos %v", serviceName, registeredAddr(addr), c.Hosts)
}

// registeredAddr 是实际注册到 Nacos 的地址。扩展会把监听 0.0.0.0 的地址换成本机 IP（设了 POD_IP 环境变量时用它），
// 这里按同样的规则算一遍，日志里才是别人拿去连接的地址。直接打印 ListenOn 的话看到的是 0.0.0.0，
// 排查"注册的地址连不上"时会被它误导
func registeredAddr(addr string) string {
	host, portText, err := net.SplitHostPort(addr)
	if err != nil || (host != "" && host != "0.0.0.0") {
		return addr
	}
	ip := os.Getenv("POD_IP")
	if ip == "" {
		ip = netx.InternalIp()
	}
	if ip == "" {
		return addr
	}
	return net.JoinHostPort(ip, portText)
}

// Target 生成 API 服务连接某个 RPC 服务用的 zrpc Target，例如：
//
//	goms-nacos:///system.rpc
//
// Nacos 的地址和账号密码不写在 Target 里，而是记在进程内存里，建立连接时由 resolver 取用。
func (c NacosConf) Target(serviceName string) string {
	connections.Store(serviceName, c)
	warnIfProxied(serviceName, c.Hosts)
	return targetScheme + ":///" + serviceName
}

// targetBuilder 处理 goms-nacos:///service 形式的连接目标：按服务名取出连接信息，
// 拼成扩展认识的 nacos 地址，再交给扩展的 resolver。
type targetBuilder struct{}

func (b *targetBuilder) Build(target resolver.Target, cc resolver.ClientConn, opts resolver.BuildOptions) (resolver.Resolver, error) {
	service := target.Endpoint()
	value, ok := connections.Load(service)
	if !ok {
		return nil, fmt.Errorf("nacos: no connection info for %q, use NacosConf.Target to create the target", service)
	}
	conf := value.(NacosConf)
	if len(conf.Hosts) == 0 {
		return nil, fmt.Errorf("nacos: Nacos.Hosts is empty, cannot resolve %q", service)
	}

	delegate := resolver.Get(nacosScheme)
	if delegate == nil {
		return nil, errors.New("nacos: resolver from zeromicro/zero-contrib is not registered")
	}
	r, err := delegate.Build(resolver.Target{URL: conf.nacosURL(service)}, cc, opts)
	if err != nil {
		// 扩展的错误信息里带着完整的连接地址（含密码），去掉密码再往上报
		return nil, fmt.Errorf("nacos: cannot create resolver for %q: %s", service, conf.hidePassword(err.Error()))
	}
	return r, nil
}

func (b *targetBuilder) Scheme() string {
	return targetScheme
}

// nacosURL 生成扩展认识的连接地址，只在进程内部使用，不要写进日志：
//
//	nacos://user:pass@127.0.0.1:8848/system.rpc?groupName=DEFAULT_GROUP&namespaceid=public
func (c NacosConf) nacosURL(serviceName string) url.URL {
	u := url.URL{
		Scheme: nacosScheme,
		Host:   c.Hosts[0],
		Path:   serviceName,
	}
	if c.Username != "" || c.Password != "" {
		u.User = url.UserPassword(c.Username, c.Password)
	}
	query := u.Query()
	if c.NamespaceId != "" {
		query.Set("namespaceid", c.NamespaceId)
	}
	if c.GroupName != "" {
		query.Set("groupName", c.GroupName)
	}
	u.RawQuery = query.Encode()
	return u
}

// hidePassword 把一段文字里的 Nacos 密码替换掉；没配密码时原样返回
func (c NacosConf) hidePassword(text string) string {
	if c.Password == "" {
		return text
	}
	return strings.ReplaceAll(text, c.Password, "***")
}

func (c NacosConf) clientConfig(timeoutMs uint64) *constant.ClientConfig {
	return &constant.ClientConfig{
		NamespaceId:         c.NamespaceId,
		Username:            c.Username,
		Password:            c.Password,
		TimeoutMs:           timeoutMs,
		NotLoadCacheAtStart: true,
	}
}

// warnIfProxied 在 gRPC 要经过 HTTP 代理才能连上 Nacos 时提醒开发者。
//
// Go 的 gRPC 和 HTTP 客户端都按 HTTPS_PROXY / HTTP_PROXY 环境变量走代理，只放行 NO_PROXY 里的地址。
// 内网地址走了代理，常见的表现是：刚启动一切正常，几分钟后代理回收空闲连接，实例从 Nacos 上消失。
func warnIfProxied(serviceName string, hosts []string) {
	proxyFunc := httpproxy.FromEnvironment().ProxyFunc()
	for _, host := range hosts {
		// gRPC 连接看的是 HTTPS_PROXY，SDK 里的 HTTP 请求看的是 HTTP_PROXY，所以两种协议各判断一次
		proxied := false
		for _, scheme := range []string{"http", "https"} {
			if proxy, err := proxyFunc(&url.URL{Scheme: scheme, Host: host}); err == nil && proxy != nil {
				proxied = true
			}
		}
		if !proxied {
			continue
		}
		if _, warned := warnedHosts.LoadOrStore(host, struct{}{}); warned {
			continue
		}
		logx.WithContext(context.Background()).Errorf(
			"%s connects to nacos %s through an HTTP proxy (HTTPS_PROXY / HTTP_PROXY). "+
				"Proxies tend to drop idle gRPC connections, add the address to NO_PROXY or disable the proxy",
			serviceName, host)
	}
}

func setDefaultEnv(key, value string) {
	if _, exists := os.LookupEnv(key); !exists {
		os.Setenv(key, value)
	}
}
