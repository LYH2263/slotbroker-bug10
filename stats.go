package slotbroker

// Stats 汇总经纪统计。
func (b *Broker) Stats() BrokerStats {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := BrokerStats{Pools: len(b.pools)}
	for name, p := range b.pools {
		info := p.Info()
		st.TotalSlots += info.Capacity
		st.FreeSlots += info.Free
		st.LeasedSlots += info.Leased
		st.Waiting += b.waitQueues[name].Len()
	}
	st.AcquireOK = b.metrics.OKCount()
	st.AcquireQueued = b.metrics.DropCount()
	st.RenewOK = b.metrics.FailCount()
	return st
}

// Health 健康检查。
type Health struct {
	OK      bool `json:"ok"`
	Closed  bool `json:"closed"`
	Pools   int  `json:"pools"`
	Leased  int  `json:"leased"`
	Waiting int  `json:"waiting"`
}

func (b *Broker) Health() Health {
	b.mu.Lock()
	defer b.mu.Unlock()
	waiting := 0
	leased := 0
	for name, p := range b.pools {
		info := p.Info()
		leased += info.Leased
		waiting += b.waitQueues[name].Len()
	}
	return Health{
		OK:      !b.closed,
		Closed:  b.closed,
		Pools:   len(b.pools),
		Leased:  leased,
		Waiting: waiting,
	}
}
