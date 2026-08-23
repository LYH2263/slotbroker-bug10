package slotbroker_test

import (
	"context"
	"sync"
	"testing"
	"time"

	sb "github.com/LYH2263/go-slotbroker"
	"github.com/LYH2263/go-slotbroker/internal/clock"
)

type stepClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *stepClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func (c *stepClock) NewTicker(d time.Duration) clock.Ticker {
	return noopTicker{}
}

type noopTicker struct{}

func (noopTicker) C() <-chan time.Time { return make(chan time.Time) }
func (noopTicker) Stop()               {}

func defaultPol() sb.PoolPolicy {
	return sb.DefaultPoolPolicy()
}

func newBroker(t *testing.T, opts ...sb.Option) *sb.Broker {
	t.Helper()
	brk, err := sb.New(sb.Options{}, opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = brk.Close() })
	return brk
}

func newBrokerClock(t *testing.T, start time.Time) (*sb.Broker, *stepClock) {
	t.Helper()
	sc := &stepClock{t: start}
	brk, err := sb.New(sb.Options{}, sb.WithClock(sc))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = brk.Close() })
	return brk, sc
}

func regPool(t *testing.T, brk *sb.Broker, name string, cap int, pol sb.PoolPolicy) {
	t.Helper()
	if err := brk.RegisterPool(name, cap, pol); err != nil {
		t.Fatal(err)
	}
}

func acquireImmediate(t *testing.T, brk *sb.Broker, pool, holder string) *sb.Lease {
	t.Helper()
	res, err := brk.Acquire(context.Background(), pool, holder, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Immediate || res.Lease == nil {
		t.Fatal("want immediate lease")
	}
	return res.Lease
}
