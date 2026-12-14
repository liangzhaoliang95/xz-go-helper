package app

type CODE uint32

// 通用状态码
const (
	Ok                  CODE = 0
	ErrWrongToken       CODE = 1  // 签名结果不匹配
	ErrTokenExpired     CODE = 2  // token过期
	ErrTokenPermission  CODE = 3  // token权限不足
	ErrTokenMiss        CODE = 4  // token缺失
	ErrNoServer         CODE = 10 // 无可用服务器
	ErrInner            CODE = 11 // 服务器内部错误
	ErrBadParam         CODE = 13 // 参数错误
	Err404              CODE = 14 // 找不到对象
	ErrDbMysql          CODE = 15 // mysql错误
	ErrCapture          CODE = 16 // 图形验证码验证失败
	ErrWrongUserType    CODE = 17 // 用户类型错误
	ErrSignParams       CODE = 18 // 签名参数错误
	ErrCallApiRpcClient CODE = 19 // 调用api失败
)

func ErrInnerMsg(errMsg string) *HttpError {
	return NewHttpError(ErrInner, errMsg)
}

var (
	HttpErrorTokenWrong      = NewHttpError(ErrWrongToken, "signature miss match or token error")
	HttpErrorTokenExpired    = NewHttpError(ErrTokenExpired, "token expired")
	HttpErrorTokenPermission = NewHttpError(ErrTokenPermission, "token permission error")
	HttpErrorTokenMiss       = NewHttpError(ErrTokenMiss, "token miss")
	HttpErrorTokenGen        = NewHttpError(ErrInner, "token generate failed")
	HttpErrorInner           = NewHttpError(ErrInner, "server inner error")
	HttpErrorParam           = NewHttpError(ErrBadParam, "param error")
	HttpErrorNotFound        = NewHttpError(Err404, "object not found")
	HttpRouteNotFound        = NewHttpError(Err404, "route not found")
	HttpErrorNoSuchUser      = NewHttpError(ErrNoSuchUser, "用户不存在,账号或密码错误")
	HttpErrDbErr             = NewHttpError(ErrDbMysql, "数据库错误")
)

// 登录相关错误 100-199
const (
	ErrNoSuchUser CODE = 101 // 用户不存在
)
