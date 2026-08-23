package slotbroker

import (
	"context"
	"fmt"
	"time"
)

// Acquire 申请槽位；无空闲时入队等待。
func (b *Broker) Acquire(ctx context.Context, poolName, holder string, priority int) (*AcquireResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, ErrClosed
	}
	pool, ok := b.pools[poolName]
	if !ok {
		return nil, fmt.Errorf("%w: pool %s", ErrNotFound, poolName)
	}
	if holder == "" {
		return nil, fmt.Errorf("%w: holder", ErrInvalid)
	}
	slot, free := pool.popFree()
	if free {
		leaseID := b.nextLeaseID()
		now := b.clock.Now()
		ttl := pool.policy.DefaultTTL
		lr := newLeaseRecord(poolName, slot.ID, holder, leaseID, ttl, now)
		slot.State = SlotLeased
		slot.LeaseID = leaseID
		slot.Holder = holder
		slot.LeasedAt = now
		slot.ExpiresAt = lr.lease.ExpiresAt
		b.leases[leaseID] = lr
		b.metrics.OK()
		b.audit("acquire", leaseID)
		if b.store != nil {
			_ = b.store.PutLease(persistLease(lr))
		}
		return &AcquireResult{Lease: lr.view(), Immediate: true}, nil
	}
	q := b.waitQueues[poolName]
	ticket := &WaitTicket{
		ID:         b.nextTicketID(),
		Pool:       poolName,
		Holder:     holder,
		Priority:   priority,
		EnqueuedAt: b.clock.Now(),
	}
	if err := q.Enqueue(ticket); err != nil {
		b.metrics.Fail()
		return nil, err
	}
	b.metrics.Drop()
	b.audit("wait+", ticket.ID)
	return &AcquireResult{
		WaitTicket: ticket,
		Immediate:  false,
		QueuePos:   q.Position(ticket.ID),
	}, nil
}

// AcquireWithDeadline 带等待截止时间的申请。
func (b *Broker) AcquireWithDeadline(ctx context.Context, poolName, holder string, priority int, deadline time.Time) (*AcquireResult, error) {
	res, err := b.Acquire(ctx, poolName, holder, priority)
	if err != nil || res.Immediate {
		return res, err
	}
	res.WaitTicket.Deadline = deadline
	return res, nil
}

// TryAcquire 仅尝试立即分配，不排队。
func (b *Broker) TryAcquire(ctx context.Context, poolName, holder string) (*Lease, error) {
	res, err := b.Acquire(ctx, poolName, holder, 0)
	if err != nil {
		return nil, err
	}
	if !res.Immediate {
		b.mu.Lock()
		b.waitQueues[poolName].Remove(res.WaitTicket.ID)
		b.mu.Unlock()
		return nil, ErrNoCapacity
	}
	return res.Lease, nil
}
