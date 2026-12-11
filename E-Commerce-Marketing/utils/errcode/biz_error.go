package errcode

// BizError 业务错误：包装原始 error，同时携带业务错误码和提示信息。
// 业务函数返回该类型，上层用 errors.As 取出 Code 与 Msg。
type BizError struct {
	Code int    // 业务错误码，取自 code.go 的 ErrCodeXxx 常量
	Msg  string // 提示信息，由 GetErrMsg 按 code 生成
	Err  error  // 被包装的原始错误
}

// Error 实现 error 接口
func (e *BizError) Error() string {
	if e.Err != nil {
		return e.Msg + ": " + e.Err.Error()
	}
	return e.Msg
}

// Unwrap 暴露被包装的原始 error，使 errors.Is / errors.As 可穿透
func (e *BizError) Unwrap() error {
	return e.Err
}

// NewBizError 构造业务错误，msg 由 code 对应的模板 + args 生成
func NewBizError(code int, err error, args ...any) *BizError {
	return &BizError{
		Code: code,
		Msg:  GetErrMsg(code, args...),
		Err:  err,
	}
}
