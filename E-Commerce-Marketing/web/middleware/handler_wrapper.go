package web

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/yangnp/E-Commerce-Marketing/utils/errcode"
)

// FinalResponse 统一返回体
type FinalResponse struct {
	Status  int         `json:"status"`         // 业务状态：0-失败，1-成功
	ErrCode int         `json:"err_code"`       // 错误码
	ErrMsg  string      `json:"err_msg"`        // 错误信息
	Data    interface{} `json:"data,omitempty"` // 业务数据
}

// HandleFunc 泛型业务处理函数：接收请求体，返回响应体和错误
type HandleFunc[Req, Rsp any] func(req *Req) (Rsp, error)

// LogHook 可选的日志前置钩子（请求体可实现此接口来自定义日志）
type LogHook interface {
	BeforeLog()
}

// bind 统一参数绑定（JSON / 表单 / 路径参数）
func bind(req any, c *gin.Context) error {
	return c.ShouldBind(req)
}

func GinHandlerFunc[Req, Rsp any](fn HandleFunc[Req, Rsp]) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		req := new(Req)
		httpStatus := errcode.HTTPStatusOK
		resp := FinalResponse{
			Status: errcode.StatusSuccess,
			ErrMsg: "ok",
		}

		// 1. 参数绑定失败
		if err := bind(req, c); err != nil {
			if hook, ok := any(req).(LogHook); ok {
				hook.BeforeLog()
			}
			httpStatus = errcode.HTTPStatusBadRequest
			resp.Status = errcode.StatusFail
			resp.ErrCode = errcode.ErrCodeParamBind
			resp.ErrMsg = "param bind err: " + err.Error()
			c.JSON(httpStatus, resp)
			accessLog(c, start, httpStatus, resp.ErrCode, err, req)
			return
		}

		// 2. 业务执行出错
		result, err := fn(req)
		if err != nil {
			httpStatus = errcode.HTTPStatusInternalServerErr
			resp.Status = errcode.StatusFail
			// 业务返回的包装错误：取出业务错误码和提示信息
			var bizErr *errcode.BizError
			if errors.As(err, &bizErr) {
				resp.ErrCode = bizErr.Code
				resp.ErrMsg = bizErr.Msg
			} else {
				resp.ErrCode = errcode.ErrCodeInternal
				resp.ErrMsg = err.Error()
			}
			c.JSON(httpStatus, resp)
			accessLog(c, start, httpStatus, resp.ErrCode, err, req)
			return
		}

		// 3. 正常返回
		resp.Data = result
		c.JSON(httpStatus, resp)
		accessLog(c, start, httpStatus, resp.ErrCode, nil, req)
	}
}

func accessLog(c *gin.Context, start time.Time, status, errCode int, err error, req any) {
	cost := time.Since(start)
	zap.L().Info("access",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.Int("status", status),
		zap.Int("err_code", errCode),
		zap.Duration("cost", cost),
		zap.Any("req", req),
		zap.Error(err),
	)
}
