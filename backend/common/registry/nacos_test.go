package registry

import (
	"bytes"
	"net"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/netx"
	"google.golang.org/grpc/resolver"
)

func TestTargetKeepsCredentialsOutOfTheTarget(t *testing.T) {
	conf := NacosConf{
		Hosts:       []string{"127.0.0.1:8848", "127.0.0.1:8849"},
		NamespaceId: "dev",
		GroupName:   "DEFAULT_GROUP",
		Username:    "nacos",
		Password:    "s3cret",
	}

	// 连接目标里只有方案和服务名，这个字符串会出现在 grpc、go-zero 的日志和错误信息里
	target := conf.Target("system.rpc")
	assert.Equal(t, "goms-nacos:///system.rpc", target)
	assert.NotContains(t, target, "s3cret")

	// grpc 会把 /// 后面的部分解析成 endpoint，resolver 靠它找到服务名
	parsed, err := url.Parse(target)
	assert.NoError(t, err)
	assert.Equal(t, "system.rpc", resolver.Target{URL: *parsed}.Endpoint())

	// 账号密码只留在进程内存里的连接信息中，拼成扩展认识的地址
	stored, ok := connections.Load("system.rpc")
	assert.True(t, ok)
	assert.Equal(t, conf, stored)
	nacosURL := conf.nacosURL("system.rpc")
	assert.Equal(
		t,
		"nacos://nacos:s3cret@127.0.0.1:8848/system.rpc?groupName=DEFAULT_GROUP&namespaceid=dev",
		nacosURL.String(),
	)
}

func TestBuildRejectsUnknownService(t *testing.T) {
	_, err := (&targetBuilder{}).Build(
		resolver.Target{URL: url.URL{Scheme: targetScheme, Path: "/unknown.rpc"}},
		nil,
		resolver.BuildOptions{},
	)
	assert.EqualError(t, err, `nacos: no connection info for "unknown.rpc", use NacosConf.Target to create the target`)
}

func TestHidePassword(t *testing.T) {
	conf := NacosConf{Password: "s3cret"}
	assert.Equal(
		t,
		`Wrong nacos URL('nacos://nacos:***@127.0.0.1:8848/x')`,
		conf.hidePassword(`Wrong nacos URL('nacos://nacos:s3cret@127.0.0.1:8848/x')`),
	)

	// 没配密码时不能调用 ReplaceAll，空串会把 *** 插到每个字符之间
	assert.Equal(t, "nothing to hide", NacosConf{}.hidePassword("nothing to hide"))
}

func TestRegisteredAddr(t *testing.T) {
	// 写明了 IP 的原样返回
	assert.Equal(t, "10.0.0.8:9101", registeredAddr("10.0.0.8:9101"))
	assert.Equal(t, "127.0.0.1:9101", registeredAddr("127.0.0.1:9101"))

	// 监听 0.0.0.0 时注册出去的是本机 IP：优先 POD_IP（Kubernetes 里注入的那个），否则是推算出来的内网 IP
	t.Setenv("POD_IP", "172.21.0.9")
	assert.Equal(t, "172.21.0.9:9101", registeredAddr("0.0.0.0:9101"))

	t.Setenv("POD_IP", "")
	got := registeredAddr("0.0.0.0:9101")
	host, port, err := net.SplitHostPort(got)
	assert.NoError(t, err)
	assert.Equal(t, "9101", port)
	assert.NotEqual(t, "0.0.0.0", host, "日志里不能还是 0.0.0.0，要能看到别人拿去连接的地址")
	assert.Equal(t, netx.InternalIp(), host)
}

func TestWarnIfProxied(t *testing.T) {
	// Windows 上环境变量名不区分大小写，大小写是同一个变量，所以两种写法都设一遍
	for _, key := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		t.Setenv(key, "http://127.0.0.1:7897")
	}
	for _, key := range []string{"NO_PROXY", "no_proxy"} {
		t.Setenv(key, "localhost,127.0.0.1,10.0.0.0/8")
	}
	for _, key := range []string{"ALL_PROXY", "all_proxy"} {
		t.Setenv(key, "")
	}

	var buf bytes.Buffer
	original := logx.Reset()
	logx.SetWriter(logx.NewWriter(&buf))
	defer logx.SetWriter(original)

	warnIfProxied("system.rpc", []string{"192.168.1.10:8848", "10.0.0.5:8848", "127.0.0.1:8848"})
	// 同一个地址第二次出现时不再提醒
	warnIfProxied("example.rpc", []string{"192.168.1.10:8848"})

	output := buf.String()
	assert.Equal(t, 1, strings.Count(output, "through an HTTP proxy"), output)
	assert.Contains(t, output, "system.rpc")
	assert.Contains(t, output, "192.168.1.10:8848")
}

func TestWarnIfProxiedWithoutProxy(t *testing.T) {
	for _, key := range []string{
		"HTTPS_PROXY", "HTTP_PROXY", "https_proxy", "http_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy",
	} {
		t.Setenv(key, "")
	}

	var buf bytes.Buffer
	original := logx.Reset()
	logx.SetWriter(logx.NewWriter(&buf))
	defer logx.SetWriter(original)

	warnIfProxied("system.rpc", []string{"198.51.100.7:8848"})
	assert.Empty(t, buf.String())
}
