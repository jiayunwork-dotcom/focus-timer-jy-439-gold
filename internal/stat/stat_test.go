package stat

import (
	"testing"

	"focus-timer/internal/session"
)

func sample() []session.Session {
	return []session.Session{
		{Date: "2024-05-01", DurationMin: 25, Task: "coding", Interrupted: false},
		{Date: "2024-05-01", DurationMin: 25, Task: "reading", Interrupted: true},
		{Date: "2024-05-02", DurationMin: 50, Task: "coding", Interrupted: false},
		{Date: "2024-05-03", DurationMin: 25, Task: "writing", Interrupted: true},
	}
}

// DailyFocus sums duration minutes per date across sessions.
func TestDailyFocus(t *testing.T) {
	m := DailyFocus(sample())
	want := map[string]int{"2024-05-01": 50, "2024-05-02": 50, "2024-05-03": 25}
	if len(m) != len(want) {
		t.Fatalf("DailyFocus got %d dates, want %d", len(m), len(want))
	}
	for d, min := range want {
		if m[d] != min {
			t.Errorf("DailyFocus[%s] = %d, want %d", d, m[d], min)
		}
	}
	if got := DailyFocus(nil); len(got) != 0 {
		t.Errorf("DailyFocus(nil) = %v, want empty", got)
	}
}

// TaskBreakdown sorts by total minutes descending and keeps
// first-appearance order for ties; interrupt rate is per-task share.
func TestTaskBreakdownOrder(t *testing.T) {
	got := TaskBreakdown(sample())
	if len(got) != 3 {
		t.Fatalf("got %d tasks, want 3", len(got))
	}
	wantOrder := []string{"coding", "reading", "writing"}
	for i, ts := range got {
		if ts.Task != wantOrder[i] {
			t.Errorf("position %d is %q, want %q", i, ts.Task, wantOrder[i])
		}
	}
	coding := got[0]
	if coding.TotalMin != 75 || coding.Count != 2 || coding.InterruptRate != 0 {
		t.Errorf("coding stat wrong: %+v", coding)
	}
	reading := got[1]
	if reading.TotalMin != 25 || reading.Count != 1 || reading.InterruptRate != 1 {
		t.Errorf("reading stat wrong: %+v", reading)
	}
	writing := got[2]
	if writing.InterruptRate != 1 {
		t.Errorf("writing interrupt rate = %v, want 1", writing.InterruptRate)
	}
}

// Tied tasks keep the order in which they first appeared in the input.
func TestTaskBreakdownStableTies(t *testing.T) {
	ss := []session.Session{
		{Date: "2024-05-01", DurationMin: 25, Task: "alpha"},
		{Date: "2024-05-01", DurationMin: 25, Task: "beta"},
		{Date: "2024-05-02", DurationMin: 25, Task: "alpha"},
		{Date: "2024-05-02", DurationMin: 25, Task: "beta"},
	}
	got := TaskBreakdown(ss)
	if got[0].Task != "alpha" || got[1].Task != "beta" {
		t.Errorf("tie order = %q,%q; want alpha,beta", got[0].Task, got[1].Task)
	}
}

// TotalMinutes sums every session duration.
func TestTotalMinutes(t *testing.T) {
	if got := TotalMinutes(sample()); got != 125 {
		t.Errorf("TotalMinutes = %d, want 125", got)
	}
	if got := TotalMinutes(nil); got != 0 {
		t.Errorf("TotalMinutes(nil) = %d, want 0", got)
	}
}
