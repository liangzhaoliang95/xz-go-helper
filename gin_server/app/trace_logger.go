/**
 * @author  zhaoliang.liang
 * @date  2023/12/23 0023 10:39
 */

package app

import (
	"context"
	"fmt"

	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	"github.com/gin-gonic/gin"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
)

func GetLogger(c *gin.Context) logger.ILog {
	var traceId string
	if c != nil && c.Request != nil {
		traceId = GetTraceId(c.Request.Context())
	} else {
		traceId = GetTraceId(context.TODO())
	}
	return logger.LogPrefix("[TID:" + traceId + "]")
}

func GetLoggerFromCtx(ctx context.Context) logger.ILog {
	traceId := GetTraceId(ctx)
	return logger.LogPrefix("[TID:" + traceId + "]")
}

func GetTraceId(ctx context.Context) string {
	traceId := ctx.Value(KTraceId)
	if traceId != nil {
		return fmt.Sprintf("%s", traceId)
	}
	if traceId = tracing.TraceID()(ctx); traceId != "" {
		return fmt.Sprintf("%s", traceId)
	}
	return ""
}
