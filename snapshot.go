package slotbroker

import (
	"encoding/json"
	"os"
)

// Snapshot 导出状态 JSON。
type Snapshot struct {
	Pools   []PoolInfo   `json:"pools"`
	Leases  []Lease      `json:"leases"`
	Waiting []WaitTicket `json:"waiting"`
}

func (b *Broker) Snapshot() Snapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	snap := Snapshot{Pools: make([]PoolInfo, 0)}
	for name, p := range b.pools {
		info := p.Info()
		info.Waiting = b.waitQueues[name].Len()
		snap.Pools = append(snap.Pools, info)
		snap.Waiting = append(snap.Waiting, b.waitQueues[name].Snapshot()...)
	}
	for _, lr := range b.leases {
		snap.Leases = append(snap.Leases, *lr.view())
	}
	return snap
}

func (b *Broker) ExportJSON(path string) error {
	snap := b.Snapshot()
	payload, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, payload, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
