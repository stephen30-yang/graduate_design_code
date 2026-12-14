package errcode

import "fmt"

// errMsgMap 错误码 → 提示信息模板，模板中可含 fmt 占位符（如 %s、%v）
var errMsgMap = map[int]string{
	ErrCodeParamBind: "请求参数错误",
	ErrCodeInternal:  "服务内部错误",

	ErrCodeTokenMissing: "请求缺少 token",
	ErrCodeTokenInvalid: "token 无效或已过期",
}

// GetErrMsg 根据错误码取提示信息：
//   - 无占位符的模板直接返回；
//   - 含占位符的模板用 args 做 fmt.Sprintf 格式化；
//   - 未定义的错误码返回空字符串。
func GetErrMsg(code int, args ...any) string {
	tpl, ok := errMsgMap[code]
	if !ok {
		return ""
	}
	if len(args) == 0 {
		return tpl
	}
	return fmt.Sprintf(tpl, args...)
}
