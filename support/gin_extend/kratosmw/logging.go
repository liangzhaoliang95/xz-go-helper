package kratosmw

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

// ServerLogging Server is an server logging middleware.
func ServerLogging(logger log.Logger) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (reply any, err error) {
			var (
				code      int32
				reason    string
				kind      string
				operation string
			)
			startTime := time.Now()
			if info, ok := transport.FromServerContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			reply, err = handler(ctx, req)
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
			}
			errCode, _ := strconv.Atoi(reason)
			level, stack := extractError(err)
			if reason == "" && level != log.LevelInfo {
				level = log.LevelError
			} else {
				level = log.LevelInfo
			}
			_ = log.WithContext(ctx, logger).Log(level,
				"kind", "server",
				"component", kind,
				"operation", operation,
				"code", errCode,
				"statusCode", code,
				"reason", reason,
				"stack", stack,
				"latency", time.Since(startTime).Seconds(),
				"params", req,
				"response", reply,
			)
			return
		}
	}
}

// ClientLogging Client is a client logging middleware.
func ClientLogging(logger log.Logger) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (reply any, err error) {
			var (
				code      int32
				reason    string
				kind      string
				operation string
			)
			startTime := time.Now()
			if info, ok := transport.FromClientContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			reply, err = handler(ctx, req)
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
			}
			errCode, _ := strconv.Atoi(reason)
			level, stack := extractError(err)
			if reason == "" && level != log.LevelInfo {
				level = log.LevelError
			} else {
				level = log.LevelInfo
			}
			_ = log.WithContext(ctx, logger).Log(
				level,
				"kind", "client",
				"component", kind,
				"operation", operation,
				"code", errCode,
				"statusCode", code,
				"reason", reason,
				"stack", stack,
				"latency", time.Since(startTime).Seconds(),
				"params", req,
				"response", reply,
			)
			return
		}
	}
}

// extractError returns the string of the error
func extractError(err error) (log.Level, string) {
	if err != nil {
		return log.LevelError, fmt.Sprintf("%+v", err)
	}
	return log.LevelInfo, ""
}
