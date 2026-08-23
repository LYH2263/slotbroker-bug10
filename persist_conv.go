package slotbroker

import "github.com/LYH2263/go-slotbroker/internal/persist"

func persistLease(lr *leaseRecord) persist.LeaseRecord {
	return persist.LeaseRecord{
		ID:         lr.lease.ID,
		Pool:       lr.lease.Pool,
		SlotID:     lr.slotID,
		Holder:     lr.lease.Holder,
		AcquiredAt: lr.lease.AcquiredAt,
		ExpiresAt:  lr.lease.ExpiresAt,
		RenewCount: lr.lease.RenewCount,
	}
}
