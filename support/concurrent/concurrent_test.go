package concurrent

import (
	"sync"
	"testing"
	"time"
)

func TestSafeStringSliceSnapshot(t *testing.T) {
	var s SafeStringSlice
	if s.GetSlice() != nil {
		t.Fatal("zero value should return nil")
	}
	s.Append("first")
	snapshot := s.GetSlice()
	snapshot[0] = "changed"
	if s.GetSlice()[0] != "first" {
		t.Fatal("snapshot aliases internal data")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				s.Append("item")
				_ = s.GetSlice()
			}
		})
	}
	wg.Wait()
	if n := len(s.GetSlice()); n != 401 {
		t.Fatalf("got %d items", n)
	}
}

func TestTryLock(t *testing.T) {
	m := NewMutex()
	if !m.TryLock() || m.TryLock() {
		t.Fatal("invalid lock state")
	}
	m.Unlock()
	if !m.TryLock() {
		t.Fatal("unable to acquire released mutex")
	}
	m.Unlock()
}

func TestPoolKeepsQueuedTasksAfterPanic(t *testing.T) {
	p := NewPool(1, 1, 1)
	defer close(p.work)
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	p.Schedule(func() {
		close(started)
		<-release
		panic("failed task")
	})
	<-started
	p.Schedule(func() { close(done) })
	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("queued task lost after panic")
	}
}
