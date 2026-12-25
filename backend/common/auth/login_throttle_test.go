package auth

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

// newClockRedis 返回连到 miniredis 的客户端和 miniredis 本身。拿到 miniredis 是为了推进时间，验证过期。
func newClockRedis(t *testing.T) (*redis.Redis, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rds := redis.New(mr.Addr())
	return rds, mr
}

func TestLoginThrottle(t *testing.T) {
	rds := newTestRedis(t)
	throttle := NewLoginThrottle(rds)
	ctx := context.Background()

	// 没有失败记录时不锁定
	if blocked, err := throttle.Blocked(ctx, "admin"); err != nil || blocked {
		t.Fatalf("一开始 Blocked = %v, %v，想要 false", blocked, err)
	}

	// 差一次才到上限，仍然放行
	for i := 1; i < LoginMaxFails; i++ {
		if err := throttle.Fail(ctx, "admin"); err != nil {
			t.Fatalf("Fail 返回错误: %v", err)
		}
	}
	if blocked, _ := throttle.Blocked(ctx, "admin"); blocked {
		t.Errorf("失败 %d 次就锁定了，上限是 %d", LoginMaxFails-1, LoginMaxFails)
	}

	if err := throttle.Fail(ctx, "admin"); err != nil {
		t.Fatalf("Fail 返回错误: %v", err)
	}
	if blocked, err := throttle.Blocked(ctx, "admin"); err != nil || !blocked {
		t.Errorf("失败 %d 次后 Blocked = %v, %v，想要 true", LoginMaxFails, blocked, err)
	}

	// 用户名不区分大小写，换个写法不能绕过
	if blocked, _ := throttle.Blocked(ctx, "ADMIN"); !blocked {
		t.Error("换个大小写就不锁定了，应该按同一个用户名计数")
	}
	// 别的用户名不受影响
	if blocked, _ := throttle.Blocked(ctx, "other"); blocked {
		t.Error("锁定一个用户名不应该影响别的用户名")
	}

	// 登录成功后清掉计数
	if err := throttle.Reset(ctx, "admin"); err != nil {
		t.Fatalf("Reset 返回错误: %v", err)
	}
	if blocked, _ := throttle.Blocked(ctx, "admin"); blocked {
		t.Error("Reset 之后不应该再锁定")
	}
}

func TestLoginThrottleWindow(t *testing.T) {
	rds, mr := newClockRedis(t)
	throttle := NewLoginThrottle(rds)
	ctx := context.Background()

	// 窗口从第一次失败开始算：第一次失败后等了快一个窗口才失败满，锁定的剩余时间也很短
	if err := throttle.Fail(ctx, "alice"); err != nil {
		t.Fatalf("Fail 返回错误: %v", err)
	}
	mr.FastForward(LoginFailWindow - time.Second)
	for i := 1; i < LoginMaxFails; i++ {
		if err := throttle.Fail(ctx, "alice"); err != nil {
			t.Fatalf("Fail 返回错误: %v", err)
		}
	}
	if blocked, _ := throttle.Blocked(ctx, "alice"); !blocked {
		t.Fatal("窗口内失败满次数应该锁定")
	}
	mr.FastForward(2 * time.Second)
	if blocked, _ := throttle.Blocked(ctx, "alice"); blocked {
		t.Errorf("窗口结束后应该自动解锁，键的剩余过期时间是 %s", mr.TTL(loginFailKey("alice")))
	}
}

func TestLoginThrottleKeyWithoutExpiry(t *testing.T) {
	rds, mr := newClockRedis(t)
	throttle := NewLoginThrottle(rds)
	ctx := context.Background()

	// 模拟 Incr 之后、Expire 之前进程挂掉：键在，但没有过期时间
	mr.Set(loginFailKey("bob"), "1")
	if err := throttle.Fail(ctx, "bob"); err != nil {
		t.Fatalf("Fail 返回错误: %v", err)
	}
	if ttl := mr.TTL(loginFailKey("bob")); ttl <= 0 {
		t.Errorf("没有过期时间的键没有被补上过期时间，TTL = %s", ttl)
	}

	// 计数不是数字时按没有失败记录处理
	mr.Set(loginFailKey("carol"), "broken")
	if blocked, err := throttle.Blocked(ctx, "carol"); err != nil || blocked {
		t.Errorf("计数被改坏时 Blocked = %v, %v，想要 false, <nil>", blocked, err)
	}
}

func TestCountOnline(t *testing.T) {
	rds, mr := newClockRedis(t)
	s := NewSession(rds)
	ctx := context.Background()

	// 同一个用户的多个 token 只算一个人
	for _, token := range []string{"token-a", "token-b"} {
		if err := s.Login(ctx, 10001, token, 60); err != nil {
			t.Fatalf("Login 返回错误: %v", err)
		}
	}
	if err := s.Login(ctx, 10002, "token-c", 60); err != nil {
		t.Fatalf("Login 返回错误: %v", err)
	}
	// 别的键不算在内
	if err := rds.SetexCtx(ctx, "goms:auth:perms:v1:1:10003", "{}", 60); err != nil {
		t.Fatalf("SetexCtx 返回错误: %v", err)
	}

	online, err := s.CountOnline(ctx)
	if err != nil || online != 2 {
		t.Fatalf("CountOnline = %d, %v，想要 2, <nil>", online, err)
	}

	// 会话过期后不再计入
	mr.FastForward(61 * time.Second)
	if online, err := s.CountOnline(ctx); err != nil || online != 0 {
		t.Errorf("会话过期后 CountOnline = %d, %v，想要 0, <nil>", online, err)
	}

	// 用户数超过一批 SCAN 的数量时也要数全
	for id := uint64(20000); id < 20000+countOnlineScanCount*2+7; id++ {
		if err := s.Login(ctx, id, "token", 60); err != nil {
			t.Fatalf("Login 返回错误: %v", err)
		}
	}
	if online, err := s.CountOnline(ctx); err != nil || online != int64(countOnlineScanCount*2+7) {
		t.Errorf("多批 SCAN 时 CountOnline = %d, %v，想要 %d, <nil>", online, err, countOnlineScanCount*2+7)
	}
}
