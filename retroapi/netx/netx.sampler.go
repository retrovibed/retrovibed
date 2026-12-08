package netx

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/bytesx"
)

// Sampler counts named rows, records them every second and reports their rates over windows of that history.
// The rows are registered before Sample starts, they are reported in the order they were registered in.
type Sampler struct {
	title string
	rows  []samplerrow

	histmu  sync.Mutex // guards the samples of Sample.
	history [][]uint64
	times   []time.Time
	histpos int
}

type samplerrow struct {
	name  string
	bytes bool
	read  func() uint64
}

// NewSampler reports under title.
func NewSampler(title string) *Sampler {
	return &Sampler{title: title}
}

// Counter registers a row of events, the counter is for the caller to add to.
func (t *Sampler) Counter(name string) *atomic.Uint64 {
	c := new(atomic.Uint64)
	t.rows = append(t.rows, samplerrow{name: name, read: c.Load})
	return c
}

// Bytes registers a row of bytes, reported with their units. The counter is for the caller to add to.
func (t *Sampler) Bytes(name string) *atomic.Uint64 {
	c := new(atomic.Uint64)
	t.rows = append(t.rows, samplerrow{name: name, bytes: true, read: c.Load})
	return c
}

// Source registers a row of events counted elsewhere, read at every sample.
func (t *Sampler) Source(name string, read func() uint64) {
	t.rows = append(t.rows, samplerrow{name: name, read: read})
}

// Sample records the rows every second until ctx is done, the history Recent reports from.
func (t *Sampler) Sample(ctx context.Context) {
	// one second samples, 15 minutes of them.
	const history = 15 * 60

	tick := time.NewTicker(time.Second)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			t.histmu.Lock()
			if t.history == nil {
				t.history = make([][]uint64, history)
				for i := range t.history {
					t.history[i] = make([]uint64, len(t.rows))
				}
				t.times = make([]time.Time, history)
			}

			i := t.histpos % len(t.history)
			t.times[i] = now
			for k, r := range t.rows {
				t.history[i][k] = r.read()
			}
			t.histpos++
			t.histmu.Unlock()
		}
	}
}

// Recent describes the totals and the average and peak per second rates over each of the windows, bounded by what Sample kept.
func (t *Sampler) Recent(windows ...time.Duration) string {
	s := "=== " + t.title + " ==="
	for _, w := range windows {
		label := w.String()
		if w%time.Minute == 0 {
			label = fmt.Sprintf("%dm", w/time.Minute)
		}
		s += fmt.Sprintf("\nLast %s\n%s", label, t.rates(w))
	}
	return s
}

func (t *Sampler) rates(window time.Duration) string {
	t.histmu.Lock()
	defer t.histmu.Unlock()

	n := min(t.histpos, len(t.history))
	if n < 2 {
		return "  No samples yet."
	}

	var (
		total = make([]float64, len(t.rows))
		peak  = make([]float64, len(t.rows))
		secs  float64
	)

	newest := (t.histpos - 1) % len(t.history)
	next := newest
	for i := 2; i <= n; i++ {
		cur := (t.histpos - i) % len(t.history)
		if t.times[newest].Sub(t.times[cur]) > window {
			break
		}

		dt := t.times[next].Sub(t.times[cur]).Seconds()
		if dt <= 0 {
			next = cur
			continue
		}

		for k := range total {
			d := float64(t.history[next][k] - t.history[cur][k])
			total[k] += d
			peak[k] = max(peak[k], d/dt)
		}
		secs += dt
		next = cur
	}

	if secs <= 0 {
		return "  No samples yet."
	}

	var s string
	for k, r := range t.rows {
		if k > 0 {
			s += "\n"
		}

		if r.bytes {
			s += fmt.Sprintf("  %-13s%v total, %v/s avg, %v/s peak", r.name, bytesx.Unit(t.history[newest][k]), bytesx.Unit(total[k]/secs), bytesx.Unit(peak[k]))
			continue
		}

		s += fmt.Sprintf("  %-13s%d total, %.1f/s avg, %.0f/s peak", r.name, t.history[newest][k], total[k]/secs, peak[k])
	}
	return s
}
