package utils

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 是 JWT 载荷。只放 id 与类型，角色权限每次从库里取（可随时撤销）。
type Claims struct {
	UserID int64  `json:"uid"`
	Kind   string `json:"kind"` // access / refresh
	jwt.RegisteredClaims
}

// Sign 签发 token。kind 区分 access 与 refresh，两者用不同密钥。
func Sign(userID int64, kind, secret string, ttl time.Duration, issuer string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Kind:   kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-10 * time.Second)),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        strconv.FormatInt(now.UnixNano(), 36),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// Parse 校验并解析 token，同时检查 kind 与 issuer 是否匹配。
// issuer 由调用方从配置传入，必须与 Sign 时一致，否则改配置会让存量 token 全部失效。
func Parse(tokenStr, secret, wantKind, issuer string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrUnauthorized.WithDetail("签名算法不匹配")
		}
		return []byte(secret), nil
	}, jwt.WithIssuer(issuer), jwt.WithLeeway(30*time.Second))
	if err != nil {
		return nil, ErrUnauthorized.WithDetail("登录状态已失效，请重新登录").WithErr(err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrUnauthorized.WithDetail("登录状态已失效，请重新登录")
	}
	if claims.Kind != wantKind {
		return nil, ErrUnauthorized.WithDetail("凭证类型不匹配")
	}
	return claims, nil
}

// BearerToken 从 Authorization 头里取出 token。兼容大小写与多余空格。
func BearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// IsValidSlug 只允许小写字母、数字、单连字符。
func IsValidSlug(s string) bool {
	if len(s) == 0 || len(s) > 160 {
		return false
	}
	return slugPattern.MatchString(s)
}
