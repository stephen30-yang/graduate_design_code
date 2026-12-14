package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yangnp/E-Commerce-Marketing/utils/errcode"
	appjwt "github.com/yangnp/E-Commerce-Marketing/utils/jwt"
	"github.com/yangnp/E-Commerce-Marketing/web"
)

// AuthMiddleware 从 Authorization: Bearer <token> 校验 JWT，
// 成功后把 uid/username/role_id 写入 context，业务层用 appjwt.FromContext(ctx) 读取。
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			abortWithError(c, errcode.HTTPStatusUnauthorized, errcode.ErrCodeTokenMissing)
			return
		}

		claims, err := appjwt.Parse(strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			abortWithError(c, errcode.HTTPStatusUnauthorized, errcode.ErrCodeTokenInvalid)
			return
		}

		ctx := appjwt.WithClaims(c.Request.Context(), claims)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// abortWithError 按统一返回体中断请求
func abortWithError(c *gin.Context, httpStatus, errCode int) {
	c.AbortWithStatusJSON(httpStatus, web.FinalResponse{
		Status:  errcode.StatusFail,
		ErrCode: errCode,
		ErrMsg:  errcode.GetErrMsg(errCode),
	})
}
