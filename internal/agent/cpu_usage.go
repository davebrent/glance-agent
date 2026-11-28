package agent

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

const (
	cpuShortWindow = 60
	cpuLongWindow  = 15 * cpuShortWindow
)

// cpuUsage keeps one utilisation sample per second for the last 15 minutes.
type cpuUsage struct {
	mu      sync.RWMutex
	samples [cpuLongWindow]float64
	next    int
	count   int
	sum1    float64
	sum15   float64
}

func (u *cpuUsage) run(ctx context.Context) {
	for ctx.Err() == nil {
		// A nonzero interval measures busy CPU time over the preceding second.
		percent, err := cpu.PercentWithContext(ctx, time.Second, false)
		if ctx.Err() != nil {
			return
		}
		if err != nil || len(percent) != 1 {
			slog.Debug("Could not sample CPU utilisation", "error", err, "sample_count", len(percent))
			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return
			}
			continue
		}
		u.add(percent[0])
	}
}

func (u *cpuUsage) add(percent float64) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.count >= cpuShortWindow {
		u.sum1 -= u.samples[(u.next+cpuLongWindow-cpuShortWindow)%cpuLongWindow]
	}
	if u.count == cpuLongWindow {
		u.sum15 -= u.samples[u.next]
	} else {
		u.count++
	}

	u.samples[u.next] = percent
	u.next = (u.next + 1) % cpuLongWindow
	u.sum1 += percent
	u.sum15 += percent
}

func (u *cpuUsage) averages() (uint8, uint8, bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	if u.count == 0 {
		return 0, 0, false
	}

	shortCount := min(u.count, cpuShortWindow)
	return uint8(u.sum1 / float64(shortCount)), uint8(u.sum15 / float64(u.count)), true
}
