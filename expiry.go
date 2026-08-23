package slotbroker

import "context"

// SweepExpired 回收过期租约并唤醒等待者。
func (b *Broker) SweepExpired(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return 0, ErrClosed
	}
	now := b.clock.Now()
	n := 0
	expired := make([]*leaseRecord, 0)
	for _, lr := range b.leases {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		if lr.expired(now) {
			expired = append(expired, lr)
		}
	}
	for _, lr := range expired {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		pool := b.pools[lr.lease.Pool]
		slot := pool.slots[lr.slotID]
		pool.markFree(slot)
		delete(b.leases, lr.lease.ID)
		n++
		b.audit("expire", lr.lease.ID)
		b.drainQueueLocked(lr.lease.Pool)
	}
	for name, q := range b.waitQueues {
		if dropped := q.pruneExpired(now); dropped > 0 {
			b.audit("wait-expire", name)
		}
	}
	return n, nil
}

// StartSweeper 后台定期清扫（调用方负责 ctx 取消）。
func (b *Broker) StartSweeper(ctx context.Context) {
	ticker := b.clock.NewTicker(b.sweepEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C():
			_, _ = b.SweepExpired(ctx)
		}
	}
}
