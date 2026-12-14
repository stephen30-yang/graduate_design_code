package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"
)

// Generate 登录成功后签发 token，payload 含 uid/username/role_id/exp
func Generate(userID int64, username string, roleID int64) (string, error) {
	cfg := load_config.Cfg
	if cfg == nil {
		return "", fmt.Errorf("jwt.Generate called before load_config.LoadAll()")
	}

	now := time.Now()
	claims := &Claims{
		UserID:   userID,
		Username: username,
		RoleID:   roleID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(cfg.App.JWT.ExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.App.JWT.Secret))
}

// Parse 校验 token 签名与过期时间，成功返回其中的身份信息
func Parse(tokenStr string) (*Claims, error) {
	cfg := load_config.Cfg
	if cfg == nil {
		return nil, fmt.Errorf("jwt.Parse called before load_config.LoadAll()")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(cfg.App.JWT.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
