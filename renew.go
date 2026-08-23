package slotbroker

import (
	"context"
	"fmt"
	"time"
)

// Renew 续租指定租约。
func (b *Broker) Renew(ctx context.Context, leaseID, holder string, ttl time.Duration) (*Lease, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, ErrClosed
	}
	lr, ok := b.leases[leaseID]
	if !ok {
		return nil, ErrNotFound
	}
	if lr.lease.Holder != holder {
		return nil, ErrNotHolder
	}
	now := b.clock.Now()
	if lr.expired(now) {
		return nil, ErrLeaseExpired
	}
	pool := b.pools[lr.lease.Pool]
	if ttl <= 0 {
		ttl = pool.policy.DefaultTTL
	}
	if err := lr.renew(ttl, pool.policy.MaxRenew, now); err != nil {
		return nil, err
	}
	slot := pool.slots[lr.slotID]
	slot.ExpiresAt = lr.lease.ExpiresAt
	slot.RenewCount = lr.lease.RenewCount
	slot.LastRenewedAt = now
	b.metrics.OK()
	b.audit("renew", leaseID)
	if b.store != nil {
		_ = b.store.PutLease(persistLease(lr))
	}
	return lr.view(), nil
}

// RenewBySlot 按槽位 ID 续租。
func (b *Broker) RenewBySlot(ctx context.Context, poolName, slotID, holder string, ttl time.Duration) (*Lease, error) {
	b.mu.Lock()
	lrID := ""
	if pool, ok := b.pools[poolName]; ok {
		if slot, ok := pool.slots[slotID]; ok {
			lrID = slot.LeaseID
		}
	}
	b.mu.Unlock()
	if lrID == "" {
		return nil, fmt.Errorf("%w: slot", ErrNotFound)
	}
	return b.Renew(ctx, lrID, holder, ttl)
}
