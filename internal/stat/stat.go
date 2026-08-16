// Package stat computes focus-time statistics over session slices.
package stat

import (
	"sort"

	"focus-timer/internal/session"
)

// TaskStat aggregates all sessions of one task.
type TaskStat struct {
	Task         string
	TotalMin     int
	Count        int
	InterruptRate float64
}

// DailyFocus maps each date to the summed focus minutes of that day.
func DailyFocus(ss []session.Session) map[string]int {
	m := make(map[string]int, len(ss))
	for _, s := range ss {
		m[s.Date] += s.DurationMin
	}
	return m
}

// TaskBreakdown aggregates sessions per task, sorted by TotalMin
// descending; tasks with equal TotalMin keep first-appearance order.
func TaskBreakdown(ss []session.Session) []TaskStat {
	type entry struct {
		stat TaskStat
	}
	idx := make(map[string]*entry, len(ss))
	list := make([]*entry, 0, len(ss))
	for _, s := range ss {
		e, ok := idx[s.Task]
		if !ok {
			e = &entry{stat: TaskStat{Task: s.Task}}
			idx[s.Task] = e
			list = append(list, e)
		}
		e.stat.TotalMin += s.DurationMin
		e.stat.Count++
		if s.Interrupted {
			e.stat.InterruptRate++
		}
	}
	// Collect in first-appearance order so the stable sort below keeps
	// ties deterministic.
	out := make([]TaskStat, 0, len(list))
	for _, e := range list {
		if e.stat.Count > 0 {
			e.stat.InterruptRate /= float64(e.stat.Count)
		}
		out = append(out, e.stat)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].TotalMin > out[j].TotalMin
	})
	return out
}

// TotalMinutes sums the duration of every session.
func TotalMinutes(ss []session.Session) int {
	total := 0
	for _, s := range ss {
		total += s.DurationMin
	}
	return total
}
