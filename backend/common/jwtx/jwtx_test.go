package jwtx

import (
	"errors"
	"testing"
)

func TestValidateRejectsEmptySecret(t *testing.T) {
	if err := (Config{}).Validate(); !errors.Is(err, ErrEmptySecret) {
		t.Errorf("AccessSecret 为空时 Validate = %v，想要 ErrEmptySecret", err)
	}
	if err := (Config{AccessSecret: "a-secret"}).Validate(); err != nil {
		t.Errorf("有密钥时 Validate = %v，想要 nil", err)
	}

	// 不拦住的后果：空密钥签出来的 token，任何人拿同样的空密钥都能验通过，等于随便冒充。
	// 这一条同时说明库本身不会替我们拒绝空密钥
	bare := Config{AccessExpire: 60}
	token, _, err := bare.Generate(1, "admin")
	if err != nil {
		t.Fatalf("空密钥签发失败: %v", err)
	}
	if _, err := bare.Parse(token); err != nil {
		t.Errorf("空密钥签发的 token 应该能被空密钥验通过（所以必须在启动时拒绝它），实际: %v", err)
	}
}

func TestGenerateAndParse(t *testing.T) {
	cfg := Config{AccessSecret: "unit-test-secret", AccessExpire: 60}

	token, expiresIn, err := cfg.Generate(42, "alice")
	if err != nil {
		t.Fatalf("Generate 返回错误: %v", err)
	}
	if expiresIn != 60 {
		t.Errorf("expiresIn = %d，想要 60", expiresIn)
	}
	claims, err := cfg.Parse(token)
	if err != nil || claims == nil || claims.UserID != 42 || claims.Username != "alice" {
		t.Errorf("Parse = %+v, %v，想要用户 42 / alice", claims, err)
	}

	// 换了密钥的验不过
	other := Config{AccessSecret: "another-secret"}
	if _, err := other.Parse(token); err == nil {
		t.Error("换了密钥不应该验通过")
	}

	// 过期的验不过
	expired := Config{AccessSecret: "unit-test-secret", AccessExpire: -1}
	token, _, err = expired.Generate(42, "alice")
	if err != nil {
		t.Fatalf("Generate 返回错误: %v", err)
	}
	if _, err := cfg.Parse(token); err == nil {
		t.Error("过期的 token 不应该验通过")
	}

	// 乱改过的验不过
	if _, err := cfg.Parse(token[:len(token)-2] + "xx"); err == nil {
		t.Error("签名被改过的 token 不应该验通过")
	}
	if _, err := cfg.Parse("not-a-token"); err == nil {
		t.Error("不是 token 的字符串不应该验通过")
	}
}
