// Package auth 实现 API 层的会话和权限缓存，数据放在 Redis。
//
// 键约定（API 服务和 system.rpc 都会用到，改动时两边要一起改）：
//
//	goms:auth:tokens:<userId>                     Set，该用户所有有效的 token
//	goms:auth:perms:<version>:<userVersion>:<userId>  权限缓存
//	goms:auth:perms:version                       全量版本号，自增即全量失效
//	goms:auth:perms:version:<userId>              单个用户的版本号，改写即让这个用户的缓存失效
//	goms:auth:loginfail:<username>                登录失败次数，小写的用户名
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// Session 管理登录状态。JWT 本身无法作废，所以用 Redis 记录仍然有效的 token，
// 登出、踢下线、禁用账号都是删除这里的记录。
type Session struct {
	rds *redis.Redis
}

// NewSession 创建会话管理器。
func NewSession(rds *redis.Redis) *Session {
	return &Session{rds: rds}
}

// tokensPrefix 是会话键的前缀，一个用户一个键
const tokensPrefix = "goms:auth:tokens:"

// countOnlineScanCount 是统计在线用户时每次 SCAN 的批量大小
const countOnlineScanCount = 100

func tokensKey(userID uint64) string {
	return tokensPrefix + strconv.FormatUint(userID, 10)
}

// cacheErr 把 Redis 返回的错误归成"缓存服务不可用"。Redis 出问题时登录和鉴权都做不了，
// 但这是依赖出了故障，不是代码 bug，所以不按 500 处理；原始错误留在原因里，方便排查。
// 请求被取消或者超时的，沿用 errorx 对 context 错误的归类（499 / 504）。
func cacheErr(err error) error {
	if err == nil {
		return nil
	}
	var ce *errorx.CodeError
	if errors.As(err, &ce) {
		return err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return errorx.Wrap(err)
	}
	return errorx.New(errorx.CodeServiceUnavailable, "缓存服务暂不可用，请稍后重试").WithCause(err)
}

// Login 记录 token；同一个用户的多个 token 放在一个 Set 里，过期时间统一续期。
// 加入和续期一起发：分两次的话，中间进程挂掉会留下一个没有过期时间的键，
// token 本身过期之后它也不会被回收，统计在线用户时就一直多算一个。
func (s *Session) Login(ctx context.Context, userID uint64, token string, expireSeconds int) error {
	key := tokensKey(userID)
	var cmds []redis.Cmder
	err := s.rds.PipelinedCtx(ctx, func(p redis.Pipeliner) error {
		cmds = append(cmds,
			p.SAdd(ctx, key, token),
			p.Expire(ctx, key, time.Duration(expireSeconds)*time.Second))
		return nil
	})
	if err != nil {
		return cacheErr(err)
	}
	// pipeline 里单条命令出错不会让整批报错，要逐条看
	for _, cmd := range cmds {
		if err := cmd.Err(); err != nil {
			return cacheErr(err)
		}
	}
	return nil
}

// Logout 删除 token；Set 空了 Redis 会自动回收这个键。
func (s *Session) Logout(ctx context.Context, userID uint64, token string) error {
	_, err := s.rds.SremCtx(ctx, tokensKey(userID), token)
	return cacheErr(err)
}

// Exists 判断 token 是否仍然有效（没有登出，也没有被踢下线）。
func (s *Session) Exists(ctx context.Context, userID uint64, token string) (bool, error) {
	exists, err := s.rds.SismemberCtx(ctx, tokensKey(userID), token)
	return exists, cacheErr(err)
}

// KickOut 让该用户的全部 token 失效。用在禁用、删除用户和改密码之后，库已经改了才调用，见 afterCommit。
func (s *Session) KickOut(ctx context.Context, userID uint64) error {
	return afterCommit(ctx, func(ctx context.Context) error {
		_, err := s.rds.DelCtx(ctx, tokensKey(userID))
		return err
	})
}

const (
	// sideEffectTimeout 是提交之后的那次 Redis 操作（含重试）最多花多久
	sideEffectTimeout = 2 * time.Second
	// sideEffectAttempts 是最多试几次
	sideEffectAttempts = 3
)

// sideEffectBackoff 是两次尝试之间等多久，按次序用，最后一次之后不用等。测试里会调短
var sideEffectBackoff = []time.Duration{50 * time.Millisecond, 150 * time.Millisecond}

// afterCommit 执行"数据库已经改了之后"要做的 Redis 操作：踢下线、让权限缓存失效。
//
// 库已经改了，这一步必须尽量做成，否则禁用掉的账号还能继续用到 token 过期。有两种情况会让它白白失败：
//
//   - 调用方的 ctx 已经超时。SQL 慢一次，把整个 RPC 的时限用完，走到这里时 ctx 已经到期，连 Redis 都没来得及问
//   - Redis 抖了一下
//
// 所以不用调用方的 ctx 计时，另起一个带超时的（ctx 里的值保留，日志还能对上），失败再试几次。
// 这些操作都是幂等的，重试没有副作用。试完还不行才返回错误，让调用方知道这次操作没有完全生效。
func afterCommit(ctx context.Context, op func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sideEffectTimeout)
	defer cancel()

	var err error
	for attempt := 1; attempt <= sideEffectAttempts; attempt++ {
		if attempt > 1 {
			timer := time.NewTimer(sideEffectBackoff[min(attempt-2, len(sideEffectBackoff)-1)])
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				// 之前的尝试都失败了，报它们的原因，比"超时"更准确
				return cacheErr(err)
			}
		}
		if err = op(ctx); err == nil {
			return nil
		}
	}
	return cacheErr(err)
}

// CountOnline 返回在线用户数：还有没过期的会话的用户。
// 没点登出直接关掉页面的人，会等到 token 过期后才不再计入。
//
// 用 SCAN 分批遍历而不是 KEYS：KEYS 会一次性列出所有键并阻塞 Redis。SCAN 可能重复返回同一个键，这里去重。
func (s *Session) CountOnline(ctx context.Context) (int64, error) {
	seen := make(map[string]struct{})
	var cursor uint64
	for {
		keys, next, err := s.rds.ScanCtx(ctx, cursor, tokensPrefix+"*", countOnlineScanCount)
		if err != nil {
			return 0, cacheErr(err)
		}
		for _, key := range keys {
			seen[key] = struct{}{}
		}
		if next == 0 {
			return int64(len(seen)), nil
		}
		cursor = next
	}
}

// PermData 是一个用户的权限数据。
type PermData struct {
	Perms []string `json:"perms"`
	// 超级管理员不受权限码限制
	IsSuperAdmin bool `json:"isSuperAdmin"`
}

// PermProvider 负责查询用户的权限数据，API 服务里由 system.rpc 提供。
type PermProvider interface {
	GetUserPerms(ctx context.Context, userID uint64) (*PermData, error)
}

const (
	permVersionKey = "goms:auth:perms:version"
	permKeyPrefix  = "goms:auth:perms:"
	// 用户自己的版本号的前缀，后面跟用户 ID
	permUserVersionPrefix = "goms:auth:perms:version:"
	// PermCacheTTL 是权限缓存的过期时间
	PermCacheTTL = 10 * time.Minute
	// 用户版本号比权限缓存多活的时间，保证版本号过期时读到它的缓存都已经过期
	permUserVersionExtra = time.Minute
)

// PermCache 缓存用户的权限数据。用户角色变化时换掉这个用户的版本号，
// 角色、菜单变化影响面不确定，用全量版本号自增做全量失效。
type PermCache struct {
	rds      *redis.Redis
	provider PermProvider
	ttl      time.Duration
}

// NewPermCache 创建权限缓存。
func NewPermCache(rds *redis.Redis, provider PermProvider) *PermCache {
	return &PermCache{rds: rds, provider: provider, ttl: PermCacheTTL}
}

func permUserVersionKey(userID uint64) string {
	return permUserVersionPrefix + strconv.FormatUint(userID, 10)
}

func permKey(version, userVersion string, userID uint64) string {
	return permKeyPrefix + version + ":" + userVersion + ":" + strconv.FormatUint(userID, 10)
}

// Get 返回用户的权限数据，缓存没有时回源到 provider。
func (c *PermCache) Get(ctx context.Context, userID uint64) (*PermData, error) {
	// 全量版本号和这个用户自己的版本号一次取回来
	versions, err := c.rds.MgetCtx(ctx, permVersionKey, permUserVersionKey(userID))
	if err != nil {
		return nil, cacheErr(err)
	}
	version, userVersion := "", ""
	if len(versions) == 2 {
		version, userVersion = versions[0], versions[1]
	}

	key := permKey(version, userVersion, userID)
	cached, err := c.rds.GetCtx(ctx, key)
	if err != nil {
		return nil, cacheErr(err)
	}
	if cached != "" {
		var data PermData
		if jsonErr := json.Unmarshal([]byte(cached), &data); jsonErr == nil {
			return &data, nil
		}
	}

	data, err := c.provider.GetUserPerms(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 写缓存失败只影响性能，不影响这次请求
	if encoded, jsonErr := json.Marshal(data); jsonErr == nil {
		if setErr := c.rds.SetexCtx(ctx, key, string(encoded), int(c.ttl.Seconds())); setErr != nil {
			logc.Error(ctx, "cache perms failed:", setErr)
		}
	}
	return data, nil
}

// InvalidateUser 在用户的角色变化后调用，清掉这个用户的权限缓存。
func (c *PermCache) InvalidateUser(ctx context.Context, userID uint64) error {
	return InvalidatePerms(ctx, c.rds, userID)
}

// InvalidateAll 在角色的菜单或菜单的权限码变化后调用，让所有缓存立即失效。
func (c *PermCache) InvalidateAll(ctx context.Context) error {
	return InvalidateAllPerms(ctx, c.rds)
}

// InvalidatePerms 让某个用户的权限缓存失效。用户角色在 system.rpc 里变化时由它调用，
// 所以做成包级函数，传入的 Redis 要和 admin-api 用的是同一个实例。
//
// 做法是给这个用户换一个版本号，而不是直接删键：删键挡不住"回源到写缓存之间角色正好被改掉"的
// 那次请求，它会把旧权限写回去，继续被读到缓存过期为止。换了版本号，旧权限只会写到旧版本号的
// 键下面，没有人会再去读它。
func InvalidatePerms(ctx context.Context, rds *redis.Redis, userID uint64) error {
	// 版本号带上进程号和时间：键过期之后重新开始，也不会和之前的版本号重复
	version := strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	// 用户的角色已经写进库了，这一步不能因为调用方超时就放弃，见 afterCommit
	return afterCommit(ctx, func(ctx context.Context) error {
		return rds.SetexCtx(ctx, permUserVersionKey(userID), version,
			int((PermCacheTTL + permUserVersionExtra).Seconds()))
	})
}

// InvalidateAllPerms 让所有权限缓存立即失效，在角色的菜单或菜单的权限码变化后调用。
// 做法是版本号自增；旧版本的键等 TTL 到期后由 Redis 自动回收。
func InvalidateAllPerms(ctx context.Context, rds *redis.Redis) error {
	// 角色或菜单已经写进库了，这一步不能因为调用方超时就放弃，见 afterCommit。
	// 重试时多自增一次只是让版本号多跳一个数，没有影响
	return afterCommit(ctx, func(ctx context.Context) error {
		_, err := rds.IncrCtx(ctx, permVersionKey)
		return err
	})
}
