// Package session parses pomodoro work-session CSV logs and provides
// basic filtering and streak helpers.
package session

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Session is one pomodoro work session read from the log.
type Session struct {
	Date        string
	StartMin    int
	DurationMin int
	Task        string
	Interrupted bool
}

var wantHeader = []string{"date", "start_min", "duration_min", "task", "interrupted"}

// ParseSessions reads the CSV log at path and returns all data rows.
// The file must contain the exact 5-column header; a leading UTF-8 BOM on
// the first header cell is tolerated. Any malformed row, a header-only
// file, or a fully empty file yields an error.
func ParseSessions(path string) ([]Session, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s: file is empty, missing header", path)
	}

	header := records[0]
	// The first cell may carry a UTF-8 BOM; strip it before matching.
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}
	if len(header) != len(wantHeader) {
		return nil, fmt.Errorf("%s: header has %d columns, want %d", path, len(header), len(wantHeader))
	}
	for i, h := range wantHeader {
		if header[i] != h {
			return nil, fmt.Errorf("%s: header column %d is %q, want %q", path, i+1, header[i], h)
		}
	}
	if len(records) == 1 {
		return nil, fmt.Errorf("%s: no data rows after header", path)
	}

	ss := make([]Session, 0, len(records)-1)
	for i, rec := range records[1:] {
		s, err := parseRow(rec)
		if err != nil {
			return nil, fmt.Errorf("%s: row %d: %w", path, i+2, err)
		}
		ss = append(ss, s)
	}
	return ss, nil
}

// parseRow converts one CSV record into a Session.
func parseRow(rec []string) (Session, error) {
	var s Session
	if len(rec) != len(wantHeader) {
		return s, fmt.Errorf("%d columns, want %d", len(rec), len(wantHeader))
	}
	if _, err := time.Parse("2006-01-02", rec[0]); err != nil {
		return s, fmt.Errorf("date %q is not YYYY-MM-DD", rec[0])
	}
	s.Date = rec[0]

	start, err := strconv.Atoi(rec[1])
	if err != nil {
		return s, fmt.Errorf("start_min %q is not an integer", rec[1])
	}
	s.StartMin = start

	dur, err := strconv.Atoi(rec[2])
	if err != nil {
		return s, fmt.Errorf("duration_min %q is not an integer", rec[2])
	}
	s.DurationMin = dur

	s.Task = rec[3]

	iv, err := strconv.Atoi(rec[4])
	if err != nil || (iv != 0 && iv != 1) {
		return s, fmt.Errorf("interrupted %q is not 0 or 1", rec[4])
	}
	s.Interrupted = iv == 1
	return s, nil
}

// ByTask returns a copy of ss filtered to the given task name.
// An empty task name returns a copy of every session.
func ByTask(ss []Session, task string) []Session {
	out := make([]Session, 0, len(ss))
	for _, s := range ss {
		if task == "" || s.Task == task {
			out = append(out, s)
		}
	}
	return out
}

// Streak returns the length of the longest run of consecutive calendar
// days (each day having at least one session). Sessions sharing a date
// count once.
func Streak(ss []Session) int {
	seen := make(map[string]struct{}, len(ss))
	for _, s := range ss {
		seen[s.Date] = struct{}{}
	}
	dates := make([]string, 0, len(seen))
	for d := range seen {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	best, cur := 0, 0
	var prev time.Time
	for i, d := range dates {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			continue
		}
		if i > 0 && t.Sub(prev) == 24*time.Hour {
			cur++
		} else {
			cur = 0
		}
		if cur > best {
			best = cur
		}
		prev = t
	}
	return best
}
