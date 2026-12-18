package errcode

// HTTP 状态码：业务响应统一 200，仅鉴权等场景使用 401/3xx
const (
	HTTPStatusOK           = 200
	HTTPStatusUnauthorized = 401
)

// 接口业务调用状态（1-成功，0-失败）
const (
	StatusSuccess = 1
	StatusFail    = 0
)

// 业务错误码
const (
	ErrcodeMockError   = 1000 // 模拟mock接口的错误码
	ErrcodeMockSuccess = 1001 // 模拟成功也放在错误码这里，简单点操作

	// 前10000个码不要给正常业务使用
	ErrCodeParamBind = 10000 // 请求参数绑定或校验失败
	ErrCodeInternal  = 10001 // 服务内部错误（业务逻辑执行异常）

	// JWT 鉴权
	ErrCodeTokenMissing = 10020 // 请求缺少 token
	ErrCodeTokenInvalid = 10021 // token 无效或已过期
)
