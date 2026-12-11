package errcode

// HTTP 状态码
const (
	HTTPStatusOK                = 200
	HTTPStatusBadRequest        = 400
	HTTPStatusInternalServerErr = 500
)

// 接口业务调用状态（1-成功，0-失败）
const (
	StatusSuccess = 1
	StatusFail    = 0
)

// 业务错误码
const (
	ErrCodeParamBind = 10000 // 请求参数绑定或校验失败
	ErrCodeInternal  = 10001 // 服务内部错误（业务逻辑执行异常）
)
