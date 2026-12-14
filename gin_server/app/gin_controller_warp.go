package app

import (
	"context"
	"net/http"

	"github.com/liangzhaoliang95/xz-go-helper/support/database"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CoreContext 封装请求上下文，携带 dbIns、logger
type CoreContext struct {
	ginContext *gin.Context
	useWriteDB bool
	logger     logger.ILog
}

// Handler 新的 handler 函数签名
type Handler func(*CoreContext)

// WrapGinController 将新签名适配为标准 gin.HandlerFunc，兼容现有路由注册方式
func WrapGinController(h Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		ac := &CoreContext{
			ginContext: c,
			logger:     GetLogger(c),
		}
		h(ac)
	}
}

func NewCoreContext(c *gin.Context) *CoreContext {
	if c == nil {
		c = &gin.Context{}
	}
	if c.Request == nil {
		c.Request = &http.Request{}
	}

	return &CoreContext{
		ginContext: c,
		useWriteDB: true,
		logger:     GetLogger(c),
	}
}

// MustBindAndValid 绑定并校验参数（等同于 app.MustBindAndValid）
func (ac *CoreContext) MustBindAndValid(param any) {
	MustBindAndValid(ac.ginContext, param)
}

// GetDbIns 获取数据库操作句柄
func (ac *CoreContext) GetDbIns() *gorm.DB {
	if ac.useWriteDB {
		return MustGetDbConnection(ac.ginContext, database.DBType_WRITE)
	}
	return MustGetDbConnection(ac.ginContext)
}

// GetLogger 获取日志记录器
func (ac *CoreContext) GetLogger(prefix ...string) logger.ILog {
	if len(prefix) > 0 {
		return ac.logger.Append(prefix[0])
	}
	return ac.logger
}

// GetGinContext 获取 gin 上下文
func (ac *CoreContext) GetGinContext() *gin.Context {
	return ac.ginContext
}

// GetContext 获取 context
func (ac *CoreContext) GetContext() context.Context {
	return ac.ginContext.Request.Context()
}

// GetSafeContext 安全上下文，不会因为 ginContext 超时而中断
func (ac *CoreContext) GetSafeContext() *SafeContext {
	return NewSafeContextFromGinContext(ac.GetGinContext())
}

// GetCloudEnv
func (ac *CoreContext) GetCloudEnv() string {
	return GetCloudEnv(ac.ginContext)
}

// SetTraceId
func (ac *CoreContext) SetTraceId(traceId string) {
	ac.GetGinContext().Set(KTraceId, traceId)
}

// GetTraceId
func (ac *CoreContext) GetTraceId() string {
	if traceId, exists := ac.GetGinContext().Get(KTraceId); exists {
		return traceId.(string)
	}
	return GetTraceId(ac.GetContext())
}

// SetOk 成功响应
func (ac *CoreContext) SetOk(obj any) {
	SetOk(ac.ginContext, obj)
}

// SetFail 失败响应
func (ac *CoreContext) SetFail(err *HttpError) {
	SetFail(ac.ginContext, err)
}
