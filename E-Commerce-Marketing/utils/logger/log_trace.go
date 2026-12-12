package log

import "context"

// ctxKey 自定义类型，避免与其他包的 context key 冲突
type ctxKey string

const traceIDKey ctxKey = "traceID"

// WithTraceID 往 context 中写入 traceID，返回新的 context
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceIDKey, id)
}

// TraceIDFrom 从 context 中取出 traceID，取不到返回空字符串
func TraceIDFrom(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(traceIDKey); v != nil {
		s, _ := v.(string)
		return s
	}
	return ""
}
