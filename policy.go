package slotbroker

import "time"

// DefaultPoolPolicy 返回合理默认策略。
func DefaultPoolPolicy() PoolPolicy {
	return PoolPolicy{
		DefaultTTL:   30 * time.Second,
		MaxRenew:     8,
		MaxWaitQueue: 256,
		FairQueue:    true,
	}
}

// ValidatePolicy 校验池策略。
func ValidatePolicy(p PoolPolicy) error {
	if p.DefaultTTL <= 0 {
		return ErrInvalid
	}
	if p.MaxWaitQueue < 0 {
		return ErrInvalid
	}
	return nil
}
