package session

import (
	"os"
	"path/filepath"
	"testing"
)

const validCSV = `date,start_min,duration_min,task,interrupted
2024-05-01,540,25,coding,0
2024-05-01,600,25,coding,1
2024-05-02,540,25,reading,0
2024-05-04,540,50,coding,0
`

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sessions.csv")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp csv: %v", err)
	}
	return p
}

// A well-formed log parses into sessions with every field mapped,
// including a log whose first header cell carries a UTF-8 BOM.
func TestParseSessionsValid(t *testing.T) {
	ss, err := ParseSessions(writeTemp(t, validCSV))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ss) != 4 {
		t.Fatalf("got %d sessions, want 4", len(ss))
	}
	first := ss[0]
	if first.Date != "2024-05-01" || first.StartMin != 540 || first.DurationMin != 25 {
		t.Errorf("first session fields wrong: %+v", first)
	}
	if first.Task != "coding" || first.Interrupted {
		t.Errorf("first session task/interrupted wrong: %+v", first)
	}
	if !ss[1].Interrupted {
		t.Errorf("second session interrupted is false, want true")
	}

	bomPath := writeTemp(t, "\ufeff"+validCSV)
	bss, err := ParseSessions(bomPath)
	if err != nil {
		t.Fatalf("BOM-prefixed log fails to parse: %v", err)
	}
	if len(bss) != 4 {
		t.Errorf("BOM log got %d sessions, want 4", len(bss))
	}
}

// Malformed inputs each yield an error: empty file, header-only file,
// wrong column count, bad date, non-integer numbers, interrupted not 0/1.
func TestParseSessionsErrors(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"empty file", ""},
		{"header only", "date,start_min,duration_min,task,interrupted\n"},
		{"missing column", "date,start_min,duration_min,task\n2024-05-01,540,25,coding\n"},
		{"extra column", "date,start_min,duration_min,task,interrupted,x\n2024-05-01,540,25,coding,0,x\n"},
		{"bad date", "date,start_min,duration_min,task,interrupted\n2024-5-1,540,25,coding,0\n"},
		{"non-integer start", "date,start_min,duration_min,task,interrupted\n2024-05-01,9:00,25,coding,0\n"},
		{"non-integer duration", "date,start_min,duration_min,task,interrupted\n2024-05-01,540,abc,coding,0\n"},
		{"interrupted out of range", "date,start_min,duration_min,task,interrupted\n2024-05-01,540,25,coding,2\n"},
		{"interrupted non-integer", "date,start_min,duration_min,task,interrupted\n2024-05-01,540,25,coding,yes\n"},
		{"bad header name", "date,start,duration_min,task,interrupted\n2024-05-01,540,25,coding,0\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseSessions(writeTemp(t, tc.body)); err == nil {
				t.Errorf("input %q parsed without error, want error", tc.name)
			}
		})
	}

	if _, err := ParseSessions(filepath.Join(t.TempDir(), "missing.csv")); err == nil {
		t.Errorf("missing file parsed without error, want error")
	}
}

// ByTask keeps only sessions of the named task; an empty name keeps all.
func TestByTask(t *testing.T) {
	ss, err := ParseSessions(writeTemp(t, validCSV))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	coding := ByTask(ss, "coding")
	if len(coding) != 3 {
		t.Errorf("coding filter got %d sessions, want 3", len(coding))
	}
	for _, s := range coding {
		if s.Task != "coding" {
			t.Errorf("filter leaked task %q", s.Task)
		}
	}

	if got := ByTask(ss, "writing"); len(got) != 0 {
		t.Errorf("unknown task filter got %d sessions, want 0", len(got))
	}

	all := ByTask(ss, "")
	if len(all) != len(ss) {
		t.Errorf("empty filter got %d sessions, want %d", len(all), len(ss))
	}
	all[0].Task = "mutated"
	if ss[0].Task == "mutated" {
		t.Errorf("ByTask returned the backing array, want a copy")
	}
}

// Streak reports the longest run of consecutive dates; duplicates and
// gaps collapse correctly.
func TestStreak(t *testing.T) {
	ss := []Session{
		{Date: "2024-05-01"},
		{Date: "2024-05-01"}, // same-day duplicate counts once
		{Date: "2024-05-02"},
		{Date: "2024-05-03"},
		{Date: "2024-05-06"},
		{Date: "2024-05-07"},
	}
	if got := Streak(ss); got != 3 {
		t.Errorf("Streak = %d, want 3", got)
	}
	if got := Streak(nil); got != 0 {
		t.Errorf("Streak(nil) = %d, want 0", got)
	}
	if got := Streak(ss[:1]); got != 1 {
		t.Errorf("single day Streak = %d, want 1", got)
	}
}
