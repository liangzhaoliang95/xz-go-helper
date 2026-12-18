package grace_stop

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestShutdown(t *testing.T) {
	t.Cleanup(func() { shutdownHooks = nil })
	var order string
	first, second := errors.New("first"), errors.New("second")
	RegisterShutdown(nil)
	RegisterShutdown(func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("missing deadline")
		}
		order += "1"
		return first
	})
	RegisterShutdown(func(context.Context) error { order += "2"; return second })
	Trigger()
	Trigger()
	if !Closed() {
		t.Fatal("stop channel still open")
	}
	err := Wait(time.Second)
	if order != "12" || !errors.Is(err, first) || !errors.Is(err, second) {
		t.Fatalf("order %s, error %v", order, err)
	}
}
