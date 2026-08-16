// Package report renders a plain-text focus report from sessions.
package report

import (
	"fmt"
	"strings"

	"focus-timer/internal/session"
	"focus-timer/internal/stat"
)

// Render builds the multi-line text report: totals, longest streak,
// overall interrupt rate, and the top N tasks by total minutes.
// A topN of 0 or less falls back to 3.
func Render(ss []session.Session, topN int) string {
	if topN <= 0 {
		topN = 3
	}
	interrupted := 0
	for _, s := range ss {
		if s.Interrupted {
			interrupted++
		}
	}
	rate := 0.0
	if len(ss) > 0 {
		rate = float64(interrupted) / float64(len(ss))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "sessions: %d\n", len(ss))
	fmt.Fprintf(&b, "total focus minutes: %d\n", stat.TotalMinutes(ss))
	fmt.Fprintf(&b, "longest streak: %d days\n", session.Streak(ss))
	fmt.Fprintf(&b, "interrupt rate: %.1f%%\n", rate*100)

	b.WriteString("top tasks:\n")
	breakdown := stat.TaskBreakdown(ss)
	if len(breakdown) == 0 {
		b.WriteString("  (none)\n")
	}
	if topN > len(breakdown) {
		topN = len(breakdown)
	}
	for i, ts := range breakdown[:topN] {
		fmt.Fprintf(&b, "%d. %-12s %4d min  %d sessions  %.1f%% interrupted\n",
			i+1, ts.Task, ts.TotalMin, ts.Count, ts.InterruptRate*100)
	}
	return b.String()
}
