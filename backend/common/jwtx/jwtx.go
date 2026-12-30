// Package jwtx 签发和解析 access token（HS256）。
package jwtx

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Config 是签发 token 用的配置。
type Config struct {
	AccessSecret string
	// 有效期，秒
	AccessExpire int64
}

// ErrEmptySecret 是 AccessSecret 为空时的错误。
// HS256 拿空密钥照样能签名、验签，库本身不会拒绝，所以不能让服务带着空密钥跑起来。
// 配置文件这条路径上 go-zero 已经拦了一道（没有标 optional 的字符串字段为空时加载就失败）；
// Validate 再兜一道，给不走配置加载、直接拼 Config 的地方用。
var ErrEmptySecret = errors.New("Auth.AccessSecret is empty")

// Validate 检查配置能不能用来签发 token。服务启动时调用，不合法就直接退出进程。
func (c Config) Validate() error {
	if c.AccessSecret == "" {
		return ErrEmptySecret
	}
	return nil
}

// Claims 是 token 里携带的信息。
type Claims struct {
	UserID   uint64
	Username string
	jwt.RegisteredClaims
}

// Generate 为指定用户签发 token，同时返回有效期（秒）。
func (c Config) Generate(userID uint64, username string) (token string, expiresIn int64, err error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(c.AccessExpire) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(c.AccessSecret))
	return token, c.AccessExpire, err
}

// Parse 校验签名和有效期并取出 Claims。
func (c Config) Parse(token string) (*Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(t *jwt.Token) (any, error) { return []byte(c.AccessSecret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}
	return &claims, nil
}
