package logger

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanOldLogs(t *testing.T) {
	dir := t.TempDir()
	l := Logger{fileName: []byte(filepath.Join(dir, "app-"))}
	today := "app-" + time.Now().Format("2006-01-02") + ".log"
	files := []string{"app-2000-01-01.log", today, "other-2000-01-01.log", "app-unknown.log", "app-2000-01-01.log.bak"}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	l.cleanOldLogs(0)
	for i, name := range files {
		_, err := os.Stat(filepath.Join(dir, name))
		if (i == 0 && !os.IsNotExist(err)) || (i != 0 && err != nil) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
