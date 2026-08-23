package slotbroker

import "time"

type leaseRecord struct {
	lease  Lease
	slotID string
}

func (lr *leaseRecord) view() *Lease {
	cp := lr.lease
	return &cp
}

func newLeaseRecord(pool, slotID, holder, leaseID string, ttl time.Duration, now time.Time) *leaseRecord {
	exp := now.Add(ttl)
	return &leaseRecord{
		slotID: slotID,
		lease: Lease{
			ID:         leaseID,
			Pool:       pool,
			SlotID:     slotID,
			Holder:     holder,
			AcquiredAt: now,
			ExpiresAt:  exp,
			TTL:        ttl,
		},
	}
}

func (lr *leaseRecord) renew(ttl time.Duration, maxRenew int, now time.Time) error {
	if maxRenew > 0 && lr.lease.RenewCount >= maxRenew {
		return ErrRenewLimit
	}
	lr.lease.RenewCount++
	lr.lease.ExpiresAt = now.Add(ttl)
	lr.lease.TTL = ttl
	return nil
}

func (lr *leaseRecord) expired(now time.Time) bool {
	return !lr.lease.ExpiresAt.IsZero() && !now.Before(lr.lease.ExpiresAt)
}
