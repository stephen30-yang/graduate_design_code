package jwt

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

// Claims token 携带的用户身份信息
type Claims struct {
	UserID               int64  `json:"uid"`
	Username             string `json:"username"`
	RoleID               int64  `json:"role_id"`
	jwt.RegisteredClaims        // 内含 exp/iat/sub 等标准声明
}

// ctxKey 自定义类型，避免与其他包的 context key 冲突
type ctxKey string

const claimsKey ctxKey = "jwtClaims"

// WithClaims 把解析出的身份信息写入 context，返回新 context
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

// FromContext 从 context 取出身份信息，取不到返回 nil
func FromContext(ctx context.Context) *Claims {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(claimsKey).(*Claims)
	return c
}
