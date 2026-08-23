package slotbroker

import "time"

// SlotState 槽位占用状态。
type SlotState int

const (
	SlotFree SlotState = iota
	SlotLeased
)

func (s SlotState) String() string {
	switch s {
	case SlotFree:
		return "free"
	case SlotLeased:
		return "leased"
	default:
		return "unknown"
	}
}

// Slot 单个可租资源槽位。
type Slot struct {
	ID            string
	Pool          string
	State         SlotState
	LeaseID       string
	Holder        string
	LeasedAt      time.Time
	ExpiresAt     time.Time
	RenewCount    int
	LastRenewedAt time.Time
}

// Lease 对外可见的租约视图。
type Lease struct {
	ID         string
	Pool       string
	SlotID     string
	Holder     string
	AcquiredAt time.Time
	ExpiresAt  time.Time
	RenewCount int
	TTL        time.Duration
}

// WaitTicket 等待队列中的申请单。
type WaitTicket struct {
	ID         string
	Pool       string
	Holder     string
	Priority   int
	EnqueuedAt time.Time
	Deadline   time.Time
}

// PoolInfo 槽位池元数据。
type PoolInfo struct {
	Name       string
	Capacity   int
	Free       int
	Leased     int
	Waiting    int
	DefaultTTL time.Duration
	MaxRenew   int
}

// AcquireResult 分配结果。
type AcquireResult struct {
	Lease      *Lease
	WaitTicket *WaitTicket
	Immediate  bool
	QueuePos   int
}

// BrokerStats 运行统计。
type BrokerStats struct {
	Pools          int
	TotalSlots     int
	FreeSlots      int
	LeasedSlots    int
	Waiting        int
	AcquireOK      int64
	AcquireQueued  int64
	RenewOK        int64
	ReleaseOK      int64
	ExpiredReclaim int64
}

// PoolPolicy 池级策略。
type PoolPolicy struct {
	DefaultTTL   time.Duration
	MaxRenew     int
	MaxWaitQueue int
	FairQueue    bool
}
