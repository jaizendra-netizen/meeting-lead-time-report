package main

import (
	"flag"
	"fmt"
	"os"

	leadtime "github.com/jaizendra-netizen/meeting-lead-time-report"
)

func main() {
	fs := flag.NewFlagSet("meeting-lead-time-report", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	within := fs.Int("within", 7, "report the share of meetings held within this many days of booking (set by you)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: meeting-lead-time-report [-within N] FILE.csv\nThe CSV has the columns meeting_id, booked_on and held_on (yyyy-mm-dd). More: https://www.onegtmlab.dev/growth-playbooks")
		fs.PrintDefaults()
	}
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(1)
	}
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(1)
	}
	if *within < 0 {
		fmt.Fprintf(os.Stderr, "error: bad -within %d: it must be a whole number of 0 or more\n", *within)
		os.Exit(1)
	}
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer f.Close()
	meetings, err := leadtime.Parse(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	s, err := leadtime.Analyse(meetings, *within)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(leadtime.Report(s))
}
