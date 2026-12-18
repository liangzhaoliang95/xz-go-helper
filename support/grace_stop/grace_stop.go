package grace_stop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// ShutdownFunc 在收到停机信号后会被依次执行，用于做资源回收或服务关闭。
type ShutdownFunc func(context.Context) error

var (
	stopCh        = make(chan struct{})
	stopOnce      sync.Once
	monitorOnce   sync.Once
	hooksMu       sync.RWMutex
	shutdownHooks []ShutdownFunc
)

// MonitorStop 阻塞至收到停止信号或调用 Trigger。
func MonitorStop() {
	monitorOnce.Do(func() {
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
		defer signal.Stop(signals)
		select {
		case sig := <-signals:
			fmt.Printf("process will stop gracefully for sig[%s]\n", sig)
			Trigger()
		case <-stopCh:
		}
	})
}

// RegisterShutdown 注册在接收到停机信号后需要执行的收尾逻辑。
func RegisterShutdown(fn ShutdownFunc) {
	if fn == nil {
		return
	}
	hooksMu.Lock()
	shutdownHooks = append(shutdownHooks, fn)
	hooksMu.Unlock()
}

// Wait 会阻塞直至收到停机信号，然后依次执行注册的 ShutdownFunc。
// timeout 大于 0 时，会为所有 ShutdownFunc 共用一个带超时的 Context。
func Wait(timeout time.Duration) error {
	<-stopCh

	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	hooksMu.RLock()
	hooks := make([]ShutdownFunc, len(shutdownHooks))
	copy(hooks, shutdownHooks)
	hooksMu.RUnlock()

	var err error
	for _, h := range hooks {
		if e := h(ctx); e != nil {
			err = errors.Join(err, e)
		}
	}
	return err
}

// Closed 返回 stop 通道是否已经关闭。
func Closed() bool {
	select {
	case <-stopCh:
		return true
	default:
		return false
	}
}

// GetStopChan 返回 stop 通道，方便业务自行监听。
func GetStopChan() <-chan struct{} {
	return stopCh
}

// Trigger 主动触发停机逻辑，常用于测试或手动关闭。
func Trigger() {
	stopOnce.Do(func() {
		close(stopCh)
	})
}
