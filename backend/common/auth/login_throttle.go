package auth

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

// 登录失败计数的规则
const (
	// LoginMaxFails 是锁定前允许的登录失败次数
	LoginMaxFails = 5
	// LoginFailWindow 是统计失败次数的时间窗口，从第一次失败开始算；锁定到这个窗口结束为止
	LoginFailWindow = 15 * time.Minute
	// 登录失败计数的前缀，后面跟小写的用户名
	loginFailPrefix = "goms:auth:loginfail:"
)

// ErrLoginLocked 在用户名因为登录失败次数过多而被暂时锁定时返回。
var ErrLoginLocked = errorx.Newf(errorx.CodeTooManyCalls, "登录失败次数过多，请 %d 分钟后再试",
	int(LoginFailWindow.Minutes()))

// LoginThrottle 按用户名统计登录失败次数，用来拖慢暴力猜密码：
// 一个用户名在 LoginFailWindow 内失败满 LoginMaxFails 次，就被锁到窗口结束，期间密码正确也拒绝登录。
//
// 有两点是刻意这样设计的：
//   - 不存在的用户名同样计数。否则从"有没有被锁定"就能看出哪些用户名是存在的。
//   - 锁定之后不再累加。别人盯着一个账号刷，真正的使用者等窗口过去总能登进来，不会被一直锁着。
type LoginThrottle struct {
	rds    *redis.Redis
	max    int64
	window time.Duration
}

// NewLoginThrottle 创建登录失败计数器。system.rpc 和 admin-api 要连同一个 Redis 实例。
func NewLoginThrottle(rds *redis.Redis) *LoginThrottle {
	return &LoginThrottle{rds: rds, max: LoginMaxFails, window: LoginFailWindow}
}

// 用户名在数据库里不区分大小写，换成不同的写法不能绕过计数，所以统一按小写存
func loginFailKey(username string) string {
	return loginFailPrefix + strings.ToLower(username)
}

// Blocked 判断用户名当前是否被锁定。
func (t *LoginThrottle) Blocked(ctx context.Context, username string) (bool, error) {
	count, err := t.fails(ctx, username)
	if err != nil {
		return false, err
	}
	return count >= t.max, nil
}

// Fail 记一次登录失败。
func (t *LoginThrottle) Fail(ctx context.Context, username string) error {
	key := loginFailKey(username)
	count, err := t.rds.IncrCtx(ctx, key)
	if err != nil {
		return cacheErr(err)
	}
	if count <= 1 {
		// 从第一次失败开始计时
		return cacheErr(t.rds.ExpireCtx(ctx, key, int(t.window.Seconds())))
	}
	// 键没有过期时间的话补上。只在 Incr 和 Expire 之间进程正好挂掉时才会出现，
	// 不补的话这个用户名会一直锁着
	ttl, err := t.rds.TtlCtx(ctx, key)
	if err != nil {
		return cacheErr(err)
	}
	if ttl < 0 {
		return cacheErr(t.rds.ExpireCtx(ctx, key, int(t.window.Seconds())))
	}
	return nil
}

// Reset 在登录成功后清掉失败计数。
func (t *LoginThrottle) Reset(ctx context.Context, username string) error {
	_, err := t.rds.DelCtx(ctx, loginFailKey(username))
	return cacheErr(err)
}

// fails 返回窗口内的失败次数，没有记录时是 0。
func (t *LoginThrottle) fails(ctx context.Context, username string) (int64, error) {
	val, err := t.rds.GetCtx(ctx, loginFailKey(username))
	if err != nil {
		return 0, cacheErr(err)
	}
	if val == "" {
		return 0, nil
	}
	count, err := strconv.ParseInt(val, 10, 64)
	if err != nil || count < 0 {
		// 计数不是正常的数字，按没有失败记录处理
		return 0, nil
	}
	return count, nil
}
