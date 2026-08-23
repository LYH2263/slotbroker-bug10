package slotbroker

import "github.com/LYH2263/go-slotbroker/internal/errs"

var (
	ErrClosed       = errs.ErrClosed
	ErrNotFound     = errs.ErrNotFound
	ErrInvalid      = errs.ErrInvalid
	ErrNoCapacity   = errs.ErrNoCapacity
	ErrQueueFull    = errs.ErrQueueFull
	ErrLeaseExpired = errs.ErrLeaseExpired
	ErrNotHolder    = errs.ErrNotHolder
	ErrRenewLimit   = errs.ErrRenewLimit
	ErrDuplicate    = errs.ErrDuplicate
)
