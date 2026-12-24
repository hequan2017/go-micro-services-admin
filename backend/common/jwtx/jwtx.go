// Package jwtx 签发和解析 access token（HS256）。
package jwtx

import (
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
