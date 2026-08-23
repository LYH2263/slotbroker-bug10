package slotbroker

import (
	"context"
	"fmt"
)

// Release 归还租约并尝试满足等待队列。
func (b *Broker) Release(ctx context.Context, leaseID, holder string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrClosed
	}
	lr, ok := b.leases[leaseID]
	if !ok {
		return ErrNotFound
	}
	if lr.lease.Holder != holder {
		return ErrNotHolder
	}
	pool := b.pools[lr.lease.Pool]
	slot := pool.slots[lr.slotID]
	pool.markFree(slot)
	delete(b.leases, leaseID)
	b.metrics.OK()
	b.audit("release", leaseID)
	b.drainQueueLocked(lr.lease.Pool)
	return nil
}

// ForceRelease 管理用途：强制释放租约。
func (b *Broker) ForceRelease(ctx context.Context, leaseID string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrClosed
	}
	lr, ok := b.leases[leaseID]
	if !ok {
		return ErrNotFound
	}
	pool := b.pools[lr.lease.Pool]
	slot := pool.slots[lr.slotID]
	pool.markFree(slot)
	delete(b.leases, leaseID)
	b.audit("force-release", leaseID)
	b.drainQueueLocked(lr.lease.Pool)
	return nil
}

// CancelWait 取消等待单。
func (b *Broker) CancelWait(ctx context.Context, ticketID, holder string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for name, q := range b.waitQueues {
		for _, t := range q.tickets {
			if t.ID != ticketID {
				continue
			}
			if t.Holder != holder {
				return ErrNotHolder
			}
			if !q.Remove(ticketID) {
				return ErrNotFound
			}
			b.audit("wait-", name+":"+ticketID)
			return nil
		}
	}
	return fmt.Errorf("%w: ticket", ErrNotFound)
}
