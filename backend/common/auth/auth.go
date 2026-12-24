// Package auth 实现 API 层的会话和权限缓存，数据放在 Redis。
//
// 键约定（API 服务和 system.rpc 都会用到，改动时两边要一起改）：
//
//	goms:auth:tokens:<userId>           Set，该用户所有有效的 token
//	goms:auth:perms:<version>:<userId>  权限缓存，version 自增即全量失效
package auth

import (
	"context"
	"encoding/json"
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

func tokensKey(userID uint64) string {
	return "goms:auth:tokens:" + strconv.FormatUint(userID, 10)
}

// Login 记录 token；同一个用户的多个 token 放在一个 Set 里，过期时间统一续期。
func (s *Session) Login(ctx context.Context, userID uint64, token string, expireSeconds int) error {
	if _, err := s.rds.SaddCtx(ctx, tokensKey(userID), token); err != nil {
		return errorx.Wrap(err)
	}
	return errorx.Wrap(s.rds.ExpireCtx(ctx, tokensKey(userID), expireSeconds))
}

// Logout 删除 token；Set 空了 Redis 会自动回收这个键。
func (s *Session) Logout(ctx context.Context, userID uint64, token string) error {
	_, err := s.rds.SremCtx(ctx, tokensKey(userID), token)
	return errorx.Wrap(err)
}

// Exists 判断 token 是否仍然有效（没有登出，也没有被踢下线）。
func (s *Session) Exists(ctx context.Context, userID uint64, token string) (bool, error) {
	exists, err := s.rds.SismemberCtx(ctx, tokensKey(userID), token)
	return exists, errorx.Wrap(err)
}

// KickOut 让该用户的全部 token 失效。
func (s *Session) KickOut(ctx context.Context, userID uint64) error {
	_, err := s.rds.DelCtx(ctx, tokensKey(userID))
	return errorx.Wrap(err)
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
	// PermCacheTTL 是权限缓存的过期时间
	PermCacheTTL = 10 * time.Minute
)

// PermCache 缓存用户的权限数据。用户角色变化时按用户失效，
// 角色、菜单变化影响面不确定，用版本号自增做全量失效。
type PermCache struct {
	rds      *redis.Redis
	provider PermProvider
	ttl      time.Duration
}

// NewPermCache 创建权限缓存。
func NewPermCache(rds *redis.Redis, provider PermProvider) *PermCache {
	return &PermCache{rds: rds, provider: provider, ttl: PermCacheTTL}
}

func permKey(version string, userID uint64) string {
	return permKeyPrefix + version + ":" + strconv.FormatUint(userID, 10)
}

// Get 返回用户的权限数据，缓存没有时回源到 provider。
func (c *PermCache) Get(ctx context.Context, userID uint64) (*PermData, error) {
	version, err := c.rds.GetCtx(ctx, permVersionKey)
	if err != nil {
		return nil, errorx.Wrap(err)
	}

	key := permKey(version, userID)
	cached, err := c.rds.GetCtx(ctx, key)
	if err != nil {
		return nil, errorx.Wrap(err)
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

// InvalidatePerms 清掉某个用户的权限缓存。用户角色在 system.rpc 里变化时由它调用，
// 所以做成包级函数，传入的 Redis 要和 admin-api 用的是同一个实例。
func InvalidatePerms(ctx context.Context, rds *redis.Redis, userID uint64) error {
	version, err := rds.GetCtx(ctx, permVersionKey)
	if err != nil {
		return errorx.Wrap(err)
	}
	_, err = rds.DelCtx(ctx, permKey(version, userID))
	return errorx.Wrap(err)
}

// InvalidateAllPerms 让所有权限缓存立即失效，在角色的菜单或菜单的权限码变化后调用。
// 做法是版本号自增；旧版本的键等 TTL 到期后由 Redis 自动回收。
func InvalidateAllPerms(ctx context.Context, rds *redis.Redis) error {
	_, err := rds.IncrCtx(ctx, permVersionKey)
	return errorx.Wrap(err)
}
