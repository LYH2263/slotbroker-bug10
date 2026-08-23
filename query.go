package slotbroker

// Lease 查询租约。
func (b *Broker) Lease(leaseID string) (*Lease, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	lr, ok := b.leases[leaseID]
	if !ok {
		return nil, ErrNotFound
	}
	return lr.view(), nil
}

// ListLeases 列出活跃租约（副本视图）。
func (b *Broker) ListLeases(poolName string) []*Lease {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]*Lease, 0)
	for _, lr := range b.leases {
		if poolName != "" && lr.lease.Pool != poolName {
			continue
		}
		out = append(out, lr.view())
	}
	return out
}

// ListSlots 返回池内槽位快照。
func (b *Broker) ListSlots(poolName string) ([]Slot, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	pool, ok := b.pools[poolName]
	if !ok {
		return nil, ErrNotFound
	}
	out := make([]Slot, 0, len(pool.slots))
	for _, s := range pool.slots {
		cp := *s
		out = append(out, cp)
	}
	return out, nil
}

// WaitQueue 返回等待队列快照。
func (b *Broker) WaitQueue(poolName string) ([]WaitTicket, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	q, ok := b.waitQueues[poolName]
	if !ok {
		return nil, ErrNotFound
	}
	return q.Snapshot(), nil
}
