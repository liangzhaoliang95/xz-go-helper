package app

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"strconv"

	"github.com/liangzhaoliang95/xz-go-helper/support"
	"github.com/liangzhaoliang95/xz-go-helper/support/http_util"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	"github.com/gin-gonic/gin"
	"github.com/go-kratos/kratos/v2/errors"
)

type HttpError struct {
	code   CODE
	errMsg string
	errObj any
}

func EnsureHttpError(err error) *HttpError {
	if err == nil {
		return nil
	}
	var httpError *HttpError
	if errors.As(err, &httpError) {
		return httpError
	}
	return NewHttpError(ErrInner, err.Error())
}

func NewHttpError(code CODE, errMsg string) *HttpError {
	return &HttpError{
		code:   code,
		errMsg: errMsg,
	}
}

func NewHttpErrorWithObj(code CODE, errMsg string, errObj any) *HttpError {
	httpError := &HttpError{
		code:   code,
		errMsg: errMsg,
	}
	if errObj != nil {
		httpError.errObj = errObj
	}
	return httpError
}

func NewGrpcError(code CODE, errMsg string) *errors.Error {
	return errors.New(
		500,
		strconv.Itoa(int(int(code))),
		errMsg,
	)
}

func NewGrpcErrorWithObj(code CODE, errMsg string, obj map[string]string) *errors.Error {
	grpcErr := errors.New(
		500,
		strconv.Itoa(int(int(code))),
		errMsg,
	)
	grpcErr.Metadata = obj
	return grpcErr
}

func (e *HttpError) Error() string {
	if e == nil {
		return "server inner error"
	}
	return e.errMsg
}

func (e *HttpError) Code() CODE {
	if e == nil {
		return ErrInner
	}
	return e.code
}

func (e *HttpError) ErrObj() any {
	if e == nil {
		return nil
	}
	return e.errObj
}

// handlePanic 处理 panic 恢复
func handlePanic(c *gin.Context, r any) {
	SetFail(c, NewHttpError(ErrInner, fmt.Sprintf("%v", r)))

	log := GetLogger(c)
	response := BuildResponse(c)
	method := c.Request.Method
	url := c.Request.URL.String()
	ip := http_util.RemoteIP(c.Request)
	params, _ := c.Get(KParams)

	// 开发环境显示错误堆栈
	if !support.IsProd() {
		response.ErrStack = fmt.Sprintf("%v", r)
	}

	// 尝试转换为 HttpError
	httpError, ok := r.(*HttpError)
	if ok {
		handleHttpError(c, response, httpError)
	} else {
		handleUnknownError(log, method, url, ip, params, r)
	}

	// 返回响应
	if !responseHandled(c) {
		c.JSON(http.StatusOK, formatResponse(c, response))
	}
	c.Abort()
	log.Info("[%s](%s)<<<<ResponseData:%s", method, url, response)
}

// Recovery 捕获 panic 并返回友好的错误响应
func Recovery(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			handlePanic(c, r)
		}
	}()
	c.Next()
}

// handleHttpError 处理已知的 HttpError
func handleHttpError(c *gin.Context, response *HttpResponse, httpError *HttpError) {
	response.Code = httpError.Code()
	if httpError.ErrObj() != nil {
		response.Obj = httpError.ErrObj()
	}
	response.ErrMsg = buildErrorMessage(httpError, c.Request.URL.Path)
}

// buildErrorMessage 根据错误码构建错误消息
func buildErrorMessage(httpError *HttpError, path string) string {
	errMsg := httpError.Error()

	switch httpError.Code() {
	case ErrInner:
		return "服务器内部错误" + errMsg
	case ErrDbMysql:
		return "数据库错误" + errMsg
	case ErrBadParam:
		if errMsg != "" {
			return "参数错误:" + errMsg
		}
		return "参数错误"
	case ErrTokenExpired:
		return "token过期"
	case Err404:
		return "请求的路径不存在,url:" + path
	default:
		return errMsg
	}
}

// handleUnknownError 处理未知类型的错误（非 HttpError）
func handleUnknownError(
	log logger.ILog,
	method, url, ip string,
	params any,
	r any,
) {
	log.Error(
		"%s:%s<<<<GinCatchError:from:%s,body:%s,Error:%v,Stack:%v",
		method,
		url,
		ip,
		params,
		r,
		logger.PanicLog(r, debug.Stack()),
	)
}

// GrpcErrConvert 将 gRPC 错误转换为 HttpError
func GrpcErrConvert(err error) *HttpError {
	if err == nil {
		return nil
	}

	grpcError := errors.FromError(err)
	errCode := parseGrpcErrorCode(grpcError.Reason)
	return NewHttpError(CODE(errCode), grpcError.Message)
}

// GrpcErr 解析 gRPC 错误，返回错误码和错误对象
// 注意：grpcError.Code 获取到的错误码都是 500，无法获取真实错误码
// 为了解决这个问题，grpcError.Reason 存放了真实的错误码
func GrpcErr(err error) (CODE, *errors.Error) {
	if err == nil {
		return ErrInner, nil
	}

	grpcError := errors.FromError(err)
	errCode := parseGrpcErrorCode(grpcError.Reason)
	return CODE(errCode), grpcError
}

// parseGrpcErrorCode 从 gRPC 错误原因中解析错误码
func parseGrpcErrorCode(reason string) int {
	if reason == "" {
		return int(ErrInner)
	}

	errCode, err := strconv.Atoi(reason)
	if err != nil {
		return int(ErrInner)
	}
	return errCode
}

// Router404 处理 404 路由，返回友好的错误信息
func Router404(c *gin.Context) {
	c.Status(http.StatusNotFound)
	c.Abort()
	panic(NewHttpError(Err404, "接口不存在"))
}
