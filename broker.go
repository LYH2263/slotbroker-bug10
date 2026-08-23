package slotbroker

import (
	"sync"
	"time"

	"github.com/LYH2263/go-slotbroker/internal/audit"
	"github.com/LYH2263/go-slotbroker/internal/clock"
	"github.com/LYH2263/go-slotbroker/internal/metrics"
	"github.com/LYH2263/go-slotbroker/internal/persist"
)

// Broker 是槽位租赁经纪核心。
type Broker struct {
	mu         sync.Mutex
	closed     bool
	opts       Options
	clock      clock.Clock
	pools      map[string]*slotPool
	waitQueues map[string]*waitQueue
	leases     map[string]*leaseRecord
	metrics    metrics.Counters
	store      persist.Store
	auditor    *audit.Logger
	sweepEvery time.Duration
	nextLease  uint64
	nextTicket uint64
}

// New 构造经纪实例。
func New(opts Options, options ...Option) (*Broker, error) {
	opts = opts.withDefaults()
	b := &Broker{
		opts:       opts,
		clock:      clock.System{},
		pools:      make(map[string]*slotPool),
		waitQueues: make(map[string]*waitQueue),
		leases:     make(map[string]*leaseRecord),
		sweepEvery: opts.SweepEvery,
	}
	for _, opt := range options {
		opt(b)
	}
	if opts.AuditPath != "" {
		al, err := audit.Open(opts.AuditPath)
		if err != nil {
			return nil, err
		}
		b.auditor = al
	}
	if opts.DataDir != "" {
		st, err := persist.OpenDir(opts.DataDir)
		if err != nil {
			return nil, err
		}
		b.store = st
	}
	return b, nil
}

func (b *Broker) audit(kind, ref string) {
	if b.auditor != nil {
		_ = b.auditor.Log(kind, ref)
	}
}

func (b *Broker) nextLeaseID() string {
	b.nextLease++
	return formatID("lease", b.nextLease)
}

func (b *Broker) nextTicketID() string {
	b.nextTicket++
	return formatID("wait", b.nextTicket)
}

func formatID(prefix string, n uint64) string {
	const digits = "0123456789"
	var buf [32]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = digits[n%10]
		n /= 10
	}
	if i == len(buf) {
		i--
		buf[i] = '0'
	}
	copy(buf[i-1-len(prefix):i-1], prefix)
	buf[i-1] = '-'
	return string(buf[i-1-len(prefix):])
}
