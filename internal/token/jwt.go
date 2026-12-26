package token

import (
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer   = "golangim"
	audience = "golangim-web"
)

var ErrInvalidToken = errors.New("无效或过期的登录凭证")

type Manager struct {
	key []byte        //	JWT 签名密钥
	ttl time.Duration //	Token 有效期
}

func NewManager(secretHex string, ttl time.Duration) (*Manager, error) {
	//"41FF" → []byte{0x41, 0xFF}
	key, err := hex.DecodeString(secretHex)
	if err != nil || len(key) != 32 {
		return nil, errors.New("JWT_SECRET 必须是64位十六进制字符串")
	}
	if ttl < time.Second {
		return nil, errors.New("JWT 有效期至少为1秒")
	}

	return &Manager{key: key, ttl: ttl}, nil
}

// 签发Token
func (m *Manager) Issue(userID uint64) (string, time.Time, error) {
	if userID == 0 {
		return "", time.Time{}, errors.New("用户ID无效")
	}

	now := time.Now().UTC()
	expires := now.Add(m.ttl)
	//构造 JWT 声明
	claims := jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   strconv.FormatUint(userID, 10),
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}
	//使用 HS256 + 密钥 对 JWT 签名。
	//Header.Payload.Signature
	// - Header 保存算法等信息。
	// - Payload 保存用户 ID、过期时间等声明。
	// - Signature 用于验证内容是否被篡改
	raw, err := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	).SignedString(m.key)

	return raw, expires, err
}

// 解析验证token
func (m *Manager) Parse(raw string) (uint64, error) {
	if raw == "" || len(raw) > 4096 {
		return 0, ErrInvalidToken
	}

	var claims jwt.RegisteredClaims

	parsed, err := jwt.ParseWithClaims(
		raw,
		&claims,
		func(_ *jwt.Token) (any, error) {
			return m.key, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil || !parsed.Valid {
		return 0, ErrInvalidToken
	}
	// 提取用户 ID
	id, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || id == 0 {
		return 0, ErrInvalidToken
	}

	return id, nil
}
