/**
 * @author  zhaoliang.liang
 * @date  2024/1/31 0031 12:50
 */

package app

import (
	"context"

	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetTraceIdContext(traceId string) context.Context {
	ctx := context.Background()
	var tid = ""
	if traceId != "" {
		tid = traceId
	} else {
		tid = util.GenObjectId()
	}
	return context.WithValue(ctx, KTraceId, tid)
}

func GetSafeGoContext(c *gin.Context) context.Context {
	if c == nil {
		return GetTraceIdContext("")
	}
	ctx := context.WithValue(
		context.Background(),
		KTraceId,
		GetTraceId(c.Request.Context()),
	)
	return ctx
}

func GetSafeGoContextFromCtx(ctx context.Context) context.Context {
	return context.WithValue(
		context.Background(),
		KTraceId,
		GetTraceId(ctx),
	)
}

type SafeContext struct {
	context context.Context
}

func NewSafeContextFromGinContext(c *gin.Context) *SafeContext {
	ctx := GetSafeGoContext(c)
	return &SafeContext{context: ctx}
}

func (sctx *SafeContext) GetContext() context.Context {
	return sctx.context
}

func (sctx *SafeContext) GetDbIns() *gorm.DB {
	return MustGetDbConnectionFromCtx(sctx.context)
}

func (sctx *SafeContext) GetLogger(prefix ...string) logger.ILog {
	logIns := GetLoggerFromCtx(sctx.context)
	if len(prefix) > 0 {
		return logIns.Append(prefix[0])
	}
	return logIns
}
