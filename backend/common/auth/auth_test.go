package auth

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/redis/redistest"
)

// newTestRedis 返回进程内的 miniredis，单测不依赖外部 Redis。
func newTestRedis(t *testing.T) *redis.Redis {
	t.Helper()
	return redistest.CreateRedis(t)
}

func TestSession(t *testing.T) {
	rds := newTestRedis(t)
	s := NewSession(rds)
	ctx := context.Background()
	const userID = 10001

	login := func(token string) {
		t.Helper()
		if err := s.Login(ctx, userID, token, 60); err != nil {
			t.Fatalf("Login(%q) 返回错误: %v", token, err)
		}
	}

	login("token-a")
	login("token-b")

	// 同一个用户可以有多个有效 token
	for _, token := range []string{"token-a", "token-b"} {
		exists, err := s.Exists(ctx, userID, token)
		if err != nil || !exists {
			t.Errorf("Exists(%q) = %v, %v，想要 true", token, exists, err)
		}
	}
	if exists, _ := s.Exists(ctx, userID, "not-login"); exists {
		t.Error("没有登录过的 token 不应该有效")
	}

	if err := s.Logout(ctx, userID, "token-a"); err != nil {
		t.Fatalf("Logout 返回错误: %v", err)
	}
	if exists, _ := s.Exists(ctx, userID, "token-a"); exists {
		t.Error("登出后 token 不应该再有效")
	}
	if exists, _ := s.Exists(ctx, userID, "token-b"); !exists {
		t.Error("登出一个 token 不应该影响同一用户的其它 token")
	}

	if err := s.KickOut(ctx, userID); err != nil {
		t.Fatalf("KickOut 返回错误: %v", err)
	}
	if exists, _ := s.Exists(ctx, userID, "token-b"); exists {
		t.Error("踢下线后该用户的所有 token 都应该失效")
	}
}

// 登录时加入 token 和设置过期时间是一起发的，不会留下没有过期时间的会话键
func TestLoginSetsExpiry(t *testing.T) {
	mr := miniredis.RunT(t)
	s := NewSession(redis.New(mr.Addr()))
	const userID = 10006

	if err := s.Login(context.Background(), userID, "token-a", 60); err != nil {
		t.Fatalf("Login 返回错误: %v", err)
	}
	if ttl := mr.TTL(tokensKey(userID)); ttl != time.Minute {
		t.Errorf("会话键的过期时间 = %v，想要 1 分钟", ttl)
	}
	// 同一个用户再登录一次，整个键续期，而不是只给新 token 续
	if err := s.Login(context.Background(), userID, "token-b", 120); err != nil {
		t.Fatalf("第二次 Login 返回错误: %v", err)
	}
	if ttl := mr.TTL(tokensKey(userID)); ttl != 2*time.Minute {
		t.Errorf("再登录之后会话键的过期时间 = %v，想要 2 分钟", ttl)
	}
}

// 踢下线发生在库已经改了之后。调用方的 ctx 这时可能已经超时（SQL 慢，把整个 RPC 的时限用完了），
// 照样要把人踢掉，不能让禁用掉的账号继续用
func TestKickOutIgnoresCallerDeadline(t *testing.T) {
	rds := newTestRedis(t)
	s := NewSession(rds)
	const userID = 10007
	if err := s.Login(context.Background(), userID, "token-a", 60); err != nil {
		t.Fatalf("Login 返回错误: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.KickOut(ctx, userID); err != nil {
		t.Fatalf("调用方的 ctx 已经结束时 KickOut 返回错误: %v", err)
	}
	if exists, _ := s.Exists(context.Background(), userID, "token-a"); exists {
		t.Error("踢下线之后 token 还有效")
	}

	// 权限缓存的失效也一样
	if err := InvalidatePerms(ctx, rds, userID); err != nil {
		t.Errorf("调用方的 ctx 已经结束时 InvalidatePerms 返回错误: %v", err)
	}
	if err := InvalidateAllPerms(ctx, rds); err != nil {
		t.Errorf("调用方的 ctx 已经结束时 InvalidateAllPerms 返回错误: %v", err)
	}
}

type ctxKey struct{}

// shortenBackoff 把重试之间的等待调到最短，免得测试干等
func shortenBackoff(t *testing.T) {
	t.Helper()
	old := sideEffectBackoff
	sideEffectBackoff = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { sideEffectBackoff = old })
}

// Redis 抖一下就重试：重试成功不算失败，一直不行才报缓存不可用
func TestAfterCommitRetries(t *testing.T) {
	shortenBackoff(t)
	ctx := context.WithValue(context.Background(), ctxKey{}, "trace-1")

	calls := 0
	err := afterCommit(ctx, func(ctx context.Context) error {
		calls++
		if got := ctx.Value(ctxKey{}); got != "trace-1" {
			t.Errorf("另起的 ctx 丢了原 ctx 里的值：%v", got)
		}
		if calls < 3 {
			return errors.New("connection reset by peer")
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Errorf("前两次失败、第三次成功：err = %v，调用 %d 次，想要 <nil>、3 次", err, calls)
	}

	calls = 0
	err = afterCommit(ctx, func(context.Context) error {
		calls++
		return errors.New("dial tcp 10.0.0.1:6379: connection refused")
	})
	if errorx.From(err).Code != errorx.CodeServiceUnavailable || calls != sideEffectAttempts {
		t.Errorf("一直失败：code = %d，调用 %d 次，想要 %d、%d 次",
			errorx.From(err).Code, calls, errorx.CodeServiceUnavailable, sideEffectAttempts)
	}
	if strings.Contains(err.Error(), "10.0.0.1") {
		t.Error("返回给调用方的错误里不应该带内网地址")
	}
}

type fakePermProvider struct {
	data  *PermData
	calls int
}

func (p *fakePermProvider) GetUserPerms(_ context.Context, _ uint64) (*PermData, error) {
	p.calls++
	return p.data, nil
}

func TestPermCache(t *testing.T) {
	rds := newTestRedis(t)
	provider := &fakePermProvider{data: &PermData{Perms: []string{"system:user:list"}}}
	cache := NewPermCache(rds, provider)
	ctx := context.Background()
	const userID = 10002

	get := func() *PermData {
		t.Helper()
		data, err := cache.Get(ctx, userID)
		if err != nil {
			t.Fatalf("Get 返回错误: %v", err)
		}
		return data
	}

	get()
	get()
	if provider.calls != 1 {
		t.Errorf("第二次 Get 应该命中缓存，回源次数 = %d", provider.calls)
	}

	// 按用户失效后重新回源
	if err := cache.InvalidateUser(ctx, userID); err != nil {
		t.Fatalf("InvalidateUser 返回错误: %v", err)
	}
	get()
	if provider.calls != 2 {
		t.Errorf("InvalidateUser 之后应该重新回源，回源次数 = %d", provider.calls)
	}

	// 版本号自增后，所有用户都重新回源
	if err := cache.InvalidateAll(ctx); err != nil {
		t.Fatalf("InvalidateAll 返回错误: %v", err)
	}
	get()
	if provider.calls != 3 {
		t.Errorf("InvalidateAll 之后应该重新回源，回源次数 = %d", provider.calls)
	}
}

func TestPermKeyContainsVersion(t *testing.T) {
	got := permKey("7", "42-17", 42)
	if want := permKeyPrefix + "7:42-17:" + strconv.FormatUint(42, 10); got != want {
		t.Errorf("permKey = %q, want %q", got, want)
	}
}

// hookPermProvider 在回源时先执行 hook，用来模拟"回源的过程中权限被改掉"。
type hookPermProvider struct {
	data  *PermData
	calls int
	hook  func()
}

func (p *hookPermProvider) GetUserPerms(_ context.Context, _ uint64) (*PermData, error) {
	p.calls++
	if p.hook != nil {
		p.hook()
	}
	return p.data, nil
}

func TestPermCacheInvalidateDuringFetch(t *testing.T) {
	rds := newTestRedis(t)
	ctx := context.Background()
	const userID = 10003

	// 回源拿到的是旧权限，但写缓存之前角色被改了、缓存也失效过了
	fresh := &PermData{Perms: []string{"system:user:list"}}
	provider := &hookPermProvider{data: &PermData{Perms: []string{"system:user:delete"}}}
	provider.hook = func() {
		provider.data = fresh
		provider.hook = nil
		if err := InvalidatePerms(ctx, rds, userID); err != nil {
			t.Errorf("InvalidatePerms 返回错误: %v", err)
		}
	}
	cache := NewPermCache(rds, provider)

	if _, err := cache.Get(ctx, userID); err != nil {
		t.Fatalf("Get 返回错误: %v", err)
	}
	data, err := cache.Get(ctx, userID)
	if err != nil {
		t.Fatalf("Get 返回错误: %v", err)
	}
	// 旧权限写在了旧版本号下面，第二次必须重新回源拿到新权限
	if provider.calls != 2 {
		t.Errorf("失效期间回源的那次不应该被缓存，回源次数 = %d，想要 2", provider.calls)
	}
	if len(data.Perms) != 1 || data.Perms[0] != "system:user:list" {
		t.Errorf("失效之后读到的还是旧权限：%v", data.Perms)
	}
}

// 一个用户的失效不影响别的用户
func TestPermCacheInvalidateOnlyOneUser(t *testing.T) {
	rds := newTestRedis(t)
	provider := &fakePermProvider{data: &PermData{Perms: []string{"system:user:list"}}}
	cache := NewPermCache(rds, provider)
	ctx := context.Background()

	for _, id := range []uint64{10004, 10005} {
		if _, err := cache.Get(ctx, id); err != nil {
			t.Fatalf("Get 返回错误: %v", err)
		}
	}
	if err := InvalidatePerms(ctx, rds, 10004); err != nil {
		t.Fatalf("InvalidatePerms 返回错误: %v", err)
	}
	if _, err := cache.Get(ctx, 10004); err != nil {
		t.Fatalf("Get 返回错误: %v", err)
	}
	if _, err := cache.Get(ctx, 10005); err != nil {
		t.Fatalf("Get 返回错误: %v", err)
	}
	if provider.calls != 3 {
		t.Errorf("回源次数 = %d，想要 3（只有被失效的那个用户重新回源）", provider.calls)
	}
}

func TestCacheErr(t *testing.T) {
	if cacheErr(nil) != nil {
		t.Fatal("cacheErr(nil) should be nil")
	}

	// Redis 故障是依赖不可用，不是服务器内部错误；原始错误要留在原因里
	cause := errors.New("dial tcp 10.0.0.1:6379: connection refused")
	var ce *errorx.CodeError
	if !errors.As(cacheErr(cause), &ce) || ce.Code != errorx.CodeServiceUnavailable {
		t.Fatalf("redis failure: code = %v, want %d", cacheErr(cause), errorx.CodeServiceUnavailable)
	}
	if !errors.Is(cacheErr(cause), cause) {
		t.Error("the original error should stay reachable with errors.Is")
	}
	if strings.Contains(ce.Msg, "10.0.0.1") {
		t.Error("the message returned to clients must not contain internal details")
	}

	// 请求被取消或超时：沿用 context 错误的归类
	if ce := errorx.From(cacheErr(context.Canceled)); ce.Code != errorx.CodeClientClosed {
		t.Errorf("canceled: code = %d, want %d", ce.Code, errorx.CodeClientClosed)
	}
	if ce := errorx.From(cacheErr(context.DeadlineExceeded)); ce.Code != errorx.CodeGatewayTimeout {
		t.Errorf("deadline: code = %d, want %d", ce.Code, errorx.CodeGatewayTimeout)
	}

	// 已经是业务错误的原样返回
	if !errors.Is(cacheErr(errorx.ErrForbidden), errorx.ErrForbidden) {
		t.Error("an existing CodeError should be returned as is")
	}
}
