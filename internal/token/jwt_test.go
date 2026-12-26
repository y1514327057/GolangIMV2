package token

import (
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTValidation(t *testing.T) {
	secret := strings.Repeat("ab", 32)
	manager, err := NewManager(secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	raw, _, err := manager.Issue(1)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := manager.Parse(raw); err != nil || id != 1 {
		t.Fatalf("正常凭证校验失败: id=%d err=%v", id, err)
	}

	key, err := hex.DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]*jwt.NumericDate{
		"缺少过期时间": nil,
		"已经过期":   jwt.NewNumericDate(time.Now().Add(-time.Minute)),
	}

	for name, expiration := range cases {
		t.Run(name, func(t *testing.T) {
			claims := jwt.RegisteredClaims{
				Issuer:    issuer,
				Audience:  jwt.ClaimStrings{audience},
				Subject:   "1",
				ExpiresAt: expiration,
			}

			raw, err := jwt.NewWithClaims(
				jwt.SigningMethodHS256, claims,
			).SignedString(key)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := manager.Parse(raw); err == nil {
				t.Fatal("应该拒绝该凭证")
			}
		})
	}
}
