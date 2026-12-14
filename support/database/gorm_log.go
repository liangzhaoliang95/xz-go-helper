package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/middleware/tracing"
	glog "gorm.io/gorm/logger"
)

var ErrRecordNotFound = errors.New("record not found")

const (
	// contextDeadlineExceeded 用于错误降级的关键字
	contextDeadlineExceeded = "context deadline exceeded"
)

// LogLevel log level
const (
	// Silent silent log level
	Silent glog.LogLevel = iota + 1
	// Error error log level
	Error
	// Warn warn log level
	Warn
	// Info info log level
	Info
)

// Writer log writer interface
type Writer interface {
	Printf(context.Context, glog.LogLevel, string, ...any)
}

// Config logger config
type Config struct {
	SlowThreshold             time.Duration
	IgnoreRecordNotFoundError bool
	ParameterizedQueries      bool
	LogLevel                  glog.LogLevel
}

// Interface logger interface

var (
	GormDefaultLogger = New(&LogWriter{}, Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  Info,
		IgnoreRecordNotFoundError: true,
	})

	// 日志格式字符串
	infoStr      = "%s"
	warnStr      = "%s"
	errStr       = "%s"
	traceStr     = "%s [%.3fms] [rows:%v] %s"
	traceWarnStr = "%s %s [%.3fms] [rows:%v] %s"
	traceErrStr  = "%s %s [%.3fms] [rows:%v] %s"
)

// New initialize logger
func New(writer Writer, config Config) glog.Interface {
	return &GormLogger{
		Writer: writer,
		Config: config,
	}
}

type GormLogger struct {
	Writer
	Config
}

// LogMode log mode
func (l *GormLogger) LogMode(level glog.LogLevel) glog.Interface {
	newlogger := *l
	newlogger.LogLevel = level
	return &newlogger
}

// Info print info
func (l *GormLogger) Info(ctx context.Context, msg string, data ...any) {
	if l.LogLevel >= Info {
		l.Printf(
			ctx,
			Info,
			infoStr+msg,
			append([]any{gormCaller()}, data...)...)
	}
}

// Warn print warn messages
func (l *GormLogger) Warn(ctx context.Context, msg string, data ...any) {
	if l.LogLevel >= Warn {
		l.Printf(
			ctx,
			Warn,
			warnStr+msg,
			append([]any{gormCaller()}, data...)...)
	}
}

// Error print error messages
func (l *GormLogger) Error(ctx context.Context, msg string, data ...any) {
	if l.LogLevel >= Error {
		l.Printf(
			ctx,
			Error,
			errStr+msg,
			append([]any{gormCaller()}, data...)...)
	}
}

// isGormErr 检查错误是否匹配目标错误
func isGormErr(err, target error) bool {
	if target == nil {
		return err == nil
	}
	if err == nil {
		return false
	}
	return errors.Is(err, target) || err.Error() == target.Error()
}

// Trace print sql message
func (l *GormLogger) Trace(
	ctx context.Context,
	begin time.Time,
	fc func() (string, int64),
	err error,
) {
	if l.LogLevel <= Silent {
		return
	}

	elapsed := time.Since(begin)
	elapsedMs := float64(elapsed.Nanoseconds()) / 1e6
	caller := gormCaller()

	switch {
	case err != nil && l.LogLevel >= Error && (!isGormErr(err, ErrRecordNotFound) || !l.IgnoreRecordNotFoundError):
		sql, rows := fc()
		rowsStr := formatRows(rows)
		l.Printf(ctx, Error, traceErrStr, caller, err, elapsedMs, rowsStr, sql)
	case elapsed > l.SlowThreshold && l.SlowThreshold != 0 && l.LogLevel >= Warn:
		sql, rows := fc()
		slowLog := fmt.Sprintf("SLOW_SQL>=%v", l.SlowThreshold)
		rowsStr := formatRows(rows)
		l.Printf(ctx, Warn, traceWarnStr, caller, slowLog, elapsedMs, rowsStr, sql)
	case l.LogLevel == Info:
		sql, rows := fc()
		rowsStr := formatRows(rows)
		l.Printf(ctx, Info, traceStr, caller, elapsedMs, rowsStr, sql)
	}
}

// gormCaller returns the application callsite that triggered the GORM operation.
//
// gorm.io/gorm/utils.FileWithLineNum only skips GORM's own frames. Because this
// project wraps GORM's logger with adapterLog, the first non-GORM frame becomes
// adapterLog/GormLog.go, which hides the real DAO/service line. Scan the stack and
// skip both GORM internals and this logging adapter so SQL logs point at the code
// that actually executed the query.
func gormCaller() string {
	for i := 2; i < 25; i++ {
		_, file, line, ok := runtime.Caller(i)
		if !ok {
			continue
		}
		if shouldSkipCallerFile(file) {
			continue
		}
		return file + ":" + strconv.FormatInt(int64(line), 10)
	}
	return ""
}

func shouldSkipCallerFile(file string) bool {
	file = strings.ReplaceAll(file, "\\", "/")
	return strings.Contains(file, "/gorm.io/gorm") ||
		strings.Contains(file, "/ginmw/adapterLog/") ||
		strings.Contains(file, "/runtime/")
}

func (l *GormLogger) ParamsFilter(
	ctx context.Context,
	sql string,
	params ...any,
) (string, []any) {
	if l.Config.ParameterizedQueries {
		return sql, nil
	}
	return sql, params
}

// LogWriter 实现 GORM 日志写入接口
type LogWriter struct{}

func (l *LogWriter) Printf(
	ctx context.Context,
	level glog.LogLevel,
	str string,
	opts ...any,
) {
	traceId := getTraceId(ctx)

	// 检查是否包含 "context deadline exceeded"，如果包含则降级为 warn
	if level == Error {
		level = downgradeErrorLevel(str, opts)
	}

	// 构建日志消息
	logMsg := fmt.Sprintf("[TID:%s] %s", traceId, str)

	switch level {
	case Info:
		logger.Info(logMsg, opts...)
	case Warn:
		logger.Warn(logMsg, opts...)
	case Error:
		logger.Error(logMsg, opts...)
	default:
		logger.Info(logMsg, opts...)
	}
}

// downgradeErrorLevel 检查错误信息中是否包含 "context deadline exceeded"，如果包含则降级为 warn
func downgradeErrorLevel(str string, opts []any) glog.LogLevel {
	// 检查 str 中是否包含（不区分大小写）
	if strings.Contains(strings.ToLower(str), contextDeadlineExceeded) {
		return Warn
	}

	// 检查 opts 中是否包含
	for _, opt := range opts {
		var errMsg string
		switch v := opt.(type) {
		case error:
			errMsg = v.Error()
		case string:
			errMsg = v
		case fmt.Stringer:
			errMsg = v.String()
		default:
			continue
		}
		// 不区分大小写检查
		if strings.Contains(strings.ToLower(errMsg), contextDeadlineExceeded) {
			return Warn
		}
	}

	return Error
}

// formatRows 格式化行数显示
func formatRows(rows int64) any {
	if rows == -1 {
		return "-"
	}
	return rows
}

func getTraceId(ctx context.Context) string {
	traceId := ctx.Value("traceId")
	if traceId != nil {
		return fmt.Sprintf("%s", traceId)
	}
	if traceId = tracing.TraceID()(ctx); traceId != "" {
		return fmt.Sprintf("%s", traceId)
	}
	return ""
}
