package report

import (
	"strings"
	"testing"

	"focus-timer/internal/session"
)

func sample() []session.Session {
	return []session.Session{
		{Date: "2024-05-01", StartMin: 540, DurationMin: 25, Task: "coding", Interrupted: false},
		{Date: "2024-05-01", StartMin: 600, DurationMin: 25, Task: "reading", Interrupted: true},
		{Date: "2024-05-02", StartMin: 540, DurationMin: 50, Task: "coding", Interrupted: false},
		{Date: "2024-05-03", StartMin: 540, DurationMin: 25, Task: "writing", Interrupted: true},
		{Date: "2024-05-04", StartMin: 540, DurationMin: 25, Task: "review", Interrupted: false},
	}
}

// Render lists totals, streak, interrupt rate, and the requested number
// of top tasks; topN <= 0 falls back to 3.
func TestRender(t *testing.T) {
	out := Render(sample(), 2)
	for _, sub := range []string{
		"sessions: 5",
		"total focus minutes: 150",
		"longest streak: 4 days",
		"interrupt rate: 40.0%",
		"top tasks:",
		"1. coding",
		"2. reading",
	} {
		if !strings.Contains(out, sub) {
			t.Errorf("report missing %q; got:\n%s", sub, out)
		}
	}
	if strings.Contains(out, "3. ") {
		t.Errorf("report shows a third task despite topN=2:\n%s", out)
	}
}

// A zero or negative topN renders exactly three task lines by default,
// and empty input renders placeholder text without panicking.
func TestRenderDefaults(t *testing.T) {
	out := Render(sample(), 0)
	taskLines := strings.Count(out, "min  ")
	if taskLines != 3 {
		t.Errorf("topN=0 renders %d task lines, want 3:\n%s", taskLines, out)
	}

	empty := Render(nil, -1)
	if !strings.Contains(empty, "sessions: 0") || !strings.Contains(empty, "(none)") {
		t.Errorf("empty render unexpected:\n%s", empty)
	}
	if !strings.Contains(empty, "interrupt rate: 0.0%") {
		t.Errorf("empty render interrupt rate unexpected:\n%s", empty)
	}
}
