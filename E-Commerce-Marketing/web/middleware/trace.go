package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"

	applog "github.com/yangnp/E-Commerce-Marketing/utils/logger"
)

// TraceMiddleware 为每条请求生成（或透传）traceID，写入 context 和响应头，
// 供日志链路追溯使用。
func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = newTraceID()
		}

		// context 是不可变的：必须接住返回值并塞回 Request
		ctx := applog.WithTraceID(c.Request.Context(), traceID)
		c.Request = c.Request.WithContext(ctx)

		// 回写给调用方，便于端到端排查
		c.Header("X-Trace-ID", traceID)

		c.Next()
	}
}

// newTraceID 生成 16 字节随机数（32 位十六进制）作为 traceID
func newTraceID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// 极端情况下退化成固定前缀 + 空，实际几乎不会发生
		return "trace-" + hex.EncodeToString([]byte{0})
	}
	return hex.EncodeToString(b)
}
