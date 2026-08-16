// Command focus-timer summarizes pomodoro work-session logs.
package main

import (
	"flag"
	"fmt"
	"os"

	"focus-timer/internal/report"
	"focus-timer/internal/session"
)

const usage = "usage: focus-timer -log <csv> [-task name] [-top N]"

func main() {
	logPath := flag.String("log", "", "path to sessions CSV log (required)")
	task := flag.String("task", "", "only count sessions of this task (optional)")
	top := flag.Int("top", 3, "number of top tasks to show")
	flag.Parse()

	if *logPath == "" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	ss, err := session.ParseSessions(*logPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "focus-timer: %v\n", err)
		os.Exit(1)
	}

	ss = session.ByTask(ss, *task)
	fmt.Print(report.Render(ss, *top))
}
