package slotbroker

import (
	"sort"
	"time"
)

type waitQueue struct {
	tickets []*WaitTicket
	max     int
}

func newWaitQueue(max int) *waitQueue {
	if max <= 0 {
		max = 1024
	}
	return &waitQueue{max: max}
}

func (q *waitQueue) Len() int { return len(q.tickets) }

func (q *waitQueue) Enqueue(t *WaitTicket) error {
	if len(q.tickets) >= q.max {
		return ErrQueueFull
	}
	q.tickets = append(q.tickets, t)
	q.sort()
	return nil
}

func (q *waitQueue) sort() {
	sort.Slice(q.tickets, func(i, j int) bool {
		if q.tickets[i].Priority != q.tickets[j].Priority {
			return q.tickets[i].Priority > q.tickets[j].Priority
		}
		return q.tickets[i].EnqueuedAt.Before(q.tickets[j].EnqueuedAt)
	})
}

func (q *waitQueue) Pop() *WaitTicket {
	if len(q.tickets) == 0 {
		return nil
	}
	t := q.tickets[0]
	q.tickets = q.tickets[1:]
	return t
}

func (q *waitQueue) Remove(id string) bool {
	for i, t := range q.tickets {
		if t.ID == id {
			q.tickets = append(q.tickets[:i], q.tickets[i+1:]...)
			return true
		}
	}
	return false
}

func (q *waitQueue) Position(id string) int {
	for i, t := range q.tickets {
		if t.ID == id {
			return i + 1
		}
	}
	return 0
}

func (q *waitQueue) Snapshot() []WaitTicket {
	out := make([]WaitTicket, len(q.tickets))
	for i, t := range q.tickets {
		out[i] = *t
	}
	return out
}

func (q *waitQueue) pruneExpired(now time.Time) int {
	n := 0
	kept := make([]*WaitTicket, 0, len(q.tickets))
	for _, t := range q.tickets {
		if !t.Deadline.IsZero() && now.After(t.Deadline) {
			n++
			continue
		}
		kept = append(kept, t)
	}
	q.tickets = kept
	return n
}
