package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("cronpeek", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	tz := fs.String("tz", "", "IANA time zone, e.g. America/New_York (default: local)")
	count := fs.Int("count", 5, "number of upcoming runs to print")
	utc := fs.Bool("utc", false, "print runs in UTC")
	from := fs.String("from", "", "reference time RFC3339 (default: now)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: cronpeek [flags] <cron expression>")
		return 2
	}
	if *count < 1 || *count > 100 {
		fmt.Fprintln(os.Stderr, "count must be between 1 and 100")
		return 2
	}
	loc := time.Local
	if *tz != "" {
		l, err := time.LoadLocation(*tz)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unknown time zone %q: %v\n", *tz, err)
			return 2
		}
		loc = l
	}
	start := time.Now()
	if *from != "" {
		parsed, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid --from (want RFC3339): %v\n", err)
			return 2
		}
		start = parsed
	}
	sched, err := ParseSchedule(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid cron expression: %v\n", err)
		return 2
	}
	displayLoc := loc
	if *utc {
		displayLoc = time.UTC
	}
	runs := sched.Next(start, loc, *count)
	if len(runs) == 0 {
		fmt.Fprintln(os.Stderr, "no matching runs within 5 years; check day-of-month and month combinations")
		return 1
	}
	fmt.Printf("%d upcoming run(s) [%s]\n", len(runs), displayLoc.String())
	for i, r := range runs {
		shown := r.Time.In(displayLoc)
		note := ""
		if r.Ambiguous && displayLoc == loc {
			note = "  (DST fold: local wall time repeats)"
		}
		fmt.Printf("%2d. %s%s\n", i+1, shown.Format("2006-01-02 15:04:05 MST -07:00"), note)
	}
	return 0
}
