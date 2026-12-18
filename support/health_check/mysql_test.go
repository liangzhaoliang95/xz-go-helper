package health_check

import (
	"context"
	"errors"
	"testing"
)

type fakePing struct {
	ctx context.Context
	err error
}

func (p *fakePing) PingContext(ctx context.Context) error {
	p.ctx = ctx
	return p.err
}

func TestCheckMysqlActiveReleasesContext(t *testing.T) {
	for _, err := range []error{nil, errors.New("ping failed")} {
		p := &fakePing{err: err}
		if got := CheckMysqlActive(p); got != err {
			t.Fatalf("got %v want %v", got, err)
		}
		if _, ok := p.ctx.Deadline(); !ok || p.ctx.Err() != context.Canceled {
			t.Fatal("missing timeout or cancellation")
		}
	}
}
