package slotbroker

import "fmt"

// RegisterPool 注册命名槽位池。
func (b *Broker) RegisterPool(name string, capacity int, policy PoolPolicy) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrClosed
	}
	if _, ok := b.pools[name]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, name)
	}
	if policy.DefaultTTL <= 0 {
		policy.DefaultTTL = b.opts.DefaultTTL
	}
	if policy.MaxWaitQueue <= 0 {
		policy.MaxWaitQueue = b.opts.MaxWaitQueue
	}
	pool, err := newSlotPool(name, capacity, policy)
	if err != nil {
		return err
	}
	b.pools[name] = pool
	b.waitQueues[name] = newWaitQueue(policy.MaxWaitQueue)
	b.audit("pool+", name)
	return nil
}

// Pool 返回池信息。
func (b *Broker) Pool(name string) (PoolInfo, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	p, ok := b.pools[name]
	if !ok {
		return PoolInfo{}, ErrNotFound
	}
	info := p.Info()
	info.Waiting = b.waitQueues[name].Len()
	return info, nil
}

// ListPools 列出所有池。
func (b *Broker) ListPools() []PoolInfo {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]PoolInfo, 0, len(b.pools))
	for name, p := range b.pools {
		info := p.Info()
		info.Waiting = b.waitQueues[name].Len()
		out = append(out, info)
	}
	return out
}
