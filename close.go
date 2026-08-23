package slotbroker

// Close 关闭经纪。
func (b *Broker) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil
	}
	b.closed = true
	defer func() {
		b.closed = false
	}()
	if b.auditor != nil {
		_ = b.auditor.Close()
	}
	if b.store != nil {
		return b.store.Close()
	}
	return nil
}

func (b *Broker) Closed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}
