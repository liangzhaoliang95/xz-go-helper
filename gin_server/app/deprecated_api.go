package app

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

// DeprecatedConfig 废弃接口配置
// 用于配置废弃接口的相关信息，包括废弃原因、替代接口和废弃时间
type DeprecatedConfig struct {
	Reason          string // 废弃原因（必填）
	ReplacementAPI  string // 替代接口（可选）
	DeprecatedSince string // 废弃时间（可选，格式：2024-01-01）
}

// DeprecatedAPI 废弃接口告警中间件
// 当废弃接口被调用时，打印 error 级别日志告警，但不阻断请求执行
//
// 使用示例：
//
//	// 在单个路由上应用
//	router.POST("/api/v1/oldEndpoint",
//	    app.DeprecatedAPI(app.DeprecatedConfig{
//	        Reason:          "该接口已废弃，功能已迁移到新版本",
//	        ReplacementAPI:  "/api/v2/newEndpoint",
//	        DeprecatedSince: "2024-01-01",
//	    }),
//	    controller.OldEndpointHandler,
//	)
//
//	// 在路由组上应用
//	v1Group := router.Group("/api/v1")
//	v1Group.Use(app.DeprecatedAPI(app.DeprecatedConfig{
//	    Reason:          "v1 版本接口已全部废弃",
//	    ReplacementAPI:  "/api/v2",
//	    DeprecatedSince: "2024-01-01",
//	}))
func DeprecatedAPI(config DeprecatedConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从上下文获取 logger
		logger := GetLogger(c)

		// 提取请求信息
		path := c.Request.URL.Path
		method := c.Request.Method

		// 提取调用来源信息
		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()

		// 构建日志消息
		logMsg := fmt.Sprintf(
			"[DEPRECATED API] path=%s, method=%s, reason=%s, "+
				"replacement=%s, deprecated_since=%s, client_ip=%s, user_agent=%s",
			path,
			method,
			config.Reason,
			config.ReplacementAPI,
			config.DeprecatedSince,
			clientIP,
			userAgent,
		)

		// 打印 error 级别日志
		logger.Error(logMsg)

		// 继续执行后续处理，不阻断请求
		c.Next()
	}
}
