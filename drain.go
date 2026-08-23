package slotbroker

// drainQueueLocked 在释放槽位后为等待者分配（调用方持锁）。
func (b *Broker) drainQueueLocked(poolName string) {
	pool := b.pools[poolName]
	q := b.waitQueues[poolName]
	for {
		slot, ok := pool.popFree()
		if !ok {
			return
		}
		ticket := q.Pop()
		if ticket == nil {
			pool.pushFree(slot.ID)
			return
		}
		leaseID := b.nextLeaseID()
		now := b.clock.Now()
		ttl := pool.policy.DefaultTTL
		lr := newLeaseRecord(poolName, slot.ID, ticket.Holder, leaseID, ttl, now)
		slot.State = SlotLeased
		slot.LeaseID = leaseID
		slot.Holder = ticket.Holder
		slot.LeasedAt = now
		slot.ExpiresAt = lr.lease.ExpiresAt
		b.leases[leaseID] = lr
		b.audit("wake", leaseID)
		if b.store != nil {
			_ = b.store.PutLease(persistLease(lr))
		}
	}
}

// DrainQueue 手动触发等待队列分配。
func (b *Broker) DrainQueue(poolName string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	before := len(b.leases)
	b.drainQueueLocked(poolName)
	return len(b.leases) - before
}
