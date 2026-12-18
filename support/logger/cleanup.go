package logger

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const defaultRetainDays = 30

// CleanOldLogs 删除超过 retainDays 天的日志文件。
// 日志文件名格式为 {prefix}2006-01-02.log，prefix 由 SetLogFile 中的 logDir+filename 拼接而来。
func CleanOldLogs(retainDays int) {
	lg.cleanOldLogs(retainDays)
}

// StartLogCleanupLoop 启动时立即清理一次，之后每 24 小时清理一次，直到 ctx 取消。
func StartLogCleanupLoop(ctx context.Context, retainDays int) {
	go func() {
		CleanOldLogs(retainDays)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				CleanOldLogs(retainDays)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (l *Logger) cleanOldLogs(retainDays int) {
	if retainDays <= 0 {
		retainDays = defaultRetainDays
	}
	l.mu.Lock()
	prefix := string(l.fileName)
	l.mu.Unlock()

	if prefix == "" {
		// 未配置文件日志，无需清理
		return
	}

	dir := filepath.Dir(prefix)
	// fileName 存的是 logDir/filePrefix，文件名前缀是 base 部分
	filePrefix := filepath.Base(prefix)

	cutoff := time.Now().AddDate(0, 0, -retainDays)

	entries, err := os.ReadDir(dir)
	if err != nil {
		Error("日志清理：读取目录失败 dir=%s err=%v", dir, err)
		return
	}

	removed := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, filePrefix) || !strings.HasSuffix(name, ".log") {
			continue
		}
		// 提取日期部分：去掉前缀和 ".log" 后缀
		datePart := strings.TrimPrefix(name, filePrefix)
		datePart = strings.TrimSuffix(datePart, ".log")
		t, err := time.ParseInLocation("2006-01-02", datePart, time.Local)
		if err != nil {
			continue
		}
		if t.Before(cutoff) {
			path := filepath.Join(dir, name)
			if err := os.Remove(path); err != nil {
				Error("日志清理：删除文件失败 path=%s err=%v", path, err)
			} else {
				removed++
				Info("日志清理：已删除过期日志 %s", path)
			}
		}
	}

	if removed > 0 {
		Info("日志清理完成，共删除 %d 个过期日志文件（保留近 %d 天）", removed, retainDays)
	} else {
		Info("日志清理完成，无过期日志文件（保留近 %d 天）", retainDays)
	}
}
