package access

import (
	"sync"
	"time"
)

type requestBudget struct {
	mu    sync.Mutex
	start time.Time
	used  int
}

func (b *requestBudget) allow(now time.Time, max int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.start.IsZero() || !now.Before(b.start.Add(time.Minute)) {
		b.start = now
		b.used = 0
	}
	if b.used >= max {
		return false
	}
	b.used++
	return true
}
