package slotbroker

import (
	"time"

	"github.com/LYH2263/go-slotbroker/internal/audit"
	"github.com/LYH2263/go-slotbroker/internal/clock"
	"github.com/LYH2263/go-slotbroker/internal/persist"
)

type Option func(*Broker)

func WithClock(c clock.Clock) Option {
	return func(b *Broker) { b.clock = c }
}

func WithStore(s persist.Store) Option {
	return func(b *Broker) { b.store = s }
}

func WithAuditor(a *audit.Logger) Option {
	return func(b *Broker) { b.auditor = a }
}

func WithSweepInterval(d time.Duration) Option {
	return func(b *Broker) { b.sweepEvery = d }
}

type Options struct {
	DataDir      string
	AuditPath    string
	SweepEvery   time.Duration
	DefaultTTL   time.Duration
	MaxWaitQueue int
}

func (o Options) withDefaults() Options {
	if o.SweepEvery <= 0 {
		o.SweepEvery = 5 * time.Second
	}
	if o.DefaultTTL <= 0 {
		o.DefaultTTL = 30 * time.Second
	}
	if o.MaxWaitQueue <= 0 {
		o.MaxWaitQueue = 1024
	}
	return o
}
