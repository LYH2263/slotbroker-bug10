package slotbroker

import (
	"fmt"
	"sort"
)

type slotPool struct {
	name     string
	policy   PoolPolicy
	slots    map[string]*Slot
	freeList []string
}

func newSlotPool(name string, capacity int, policy PoolPolicy) (*slotPool, error) {
	if name == "" || capacity <= 0 {
		return nil, fmt.Errorf("%w: pool", ErrInvalid)
	}
	if policy.DefaultTTL <= 0 {
		policy.DefaultTTL = 30 * 1e9 // filled by caller normally
	}
	p := &slotPool{
		name:     name,
		policy:   policy,
		slots:    make(map[string]*Slot, capacity),
		freeList: make([]string, 0, capacity),
	}
	for i := 0; i < capacity; i++ {
		id := fmt.Sprintf("%s-slot-%d", name, i+1)
		p.slots[id] = &Slot{ID: id, Pool: name, State: SlotFree}
		p.freeList = append(p.freeList, id)
	}
	return p, nil
}

func (p *slotPool) Info() PoolInfo {
	free, leased := 0, 0
	for _, s := range p.slots {
		switch s.State {
		case SlotFree:
			free++
		case SlotLeased:
			leased++
		}
	}
	return PoolInfo{
		Name:       p.name,
		Capacity:   len(p.slots),
		Free:       free,
		Leased:     leased,
		DefaultTTL: p.policy.DefaultTTL,
		MaxRenew:   p.policy.MaxRenew,
	}
}

func (p *slotPool) popFree() (*Slot, bool) {
	if len(p.freeList) == 0 {
		return nil, false
	}
	id := p.freeList[0]
	p.freeList = p.freeList[1:]
	s := p.slots[id]
	return s, true
}

func (p *slotPool) pushFree(id string) {
	p.freeList = append(p.freeList, id)
	sort.Strings(p.freeList)
}

func (p *slotPool) markLeased(s *Slot, leaseID, holder string) {
	s.State = SlotLeased
	s.LeaseID = leaseID
	s.Holder = holder
}

func (p *slotPool) markFree(s *Slot) {
	s.State = SlotFree
	s.LeaseID = ""
	s.Holder = ""
	s.RenewCount = 0
	p.pushFree(s.ID)
}
