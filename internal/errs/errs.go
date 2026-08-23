package errs

import "errors"

var (
	ErrClosed       = errors.New("slotbroker: closed")
	ErrNotFound     = errors.New("slotbroker: not found")
	ErrInvalid      = errors.New("slotbroker: invalid argument")
	ErrNoCapacity   = errors.New("slotbroker: no capacity")
	ErrQueueFull    = errors.New("slotbroker: wait queue full")
	ErrLeaseExpired = errors.New("slotbroker: lease expired")
	ErrNotHolder    = errors.New("slotbroker: not holder")
	ErrRenewLimit   = errors.New("slotbroker: renew limit")
	ErrDuplicate    = errors.New("slotbroker: duplicate")
)
