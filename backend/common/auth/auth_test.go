package auth

import (
	"context"
	"strconv"
	"testing"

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
	if got, want := permKey("7", 42), permKeyPrefix+"7:"+strconv.FormatUint(42, 10); got != want {
		t.Errorf("permKey = %q, want %q", got, want)
	}
}
