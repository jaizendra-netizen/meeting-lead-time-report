// Package leadtime reports how many calendar days pass between booking a
// meeting and holding it.
//
// Dates are read as yyyy-mm-dd only. The package never reads the clock and
// makes no network calls. The "within N days" window is a number you set.
package leadtime

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Meeting is one row of the input.
type Meeting struct {
	ID     string
	Booked time.Time
	Held   time.Time
	Days   int // whole calendar days from booked to held
	// Row is the data row number (the first line after the header is row 1).
	Row int
}

// Bucket is one distinct lead time in the distribution.
type Bucket struct {
	Days  int
	Count int
}

// Summary is the result of Analyse.
type Summary struct {
	Within       int
	Meetings     int
	Median       float64
	P90          int
	Longest      int
	WithinCount  int
	Distribution []Bucket
}

// WithinShare is the share of meetings held within the window, in percent.
func (s *Summary) WithinShare() float64 {
	return share(s.WithinCount, s.Meetings)
}

func share(n, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) * 100 / float64(total)
}

// ParseDate reads yyyy-mm-dd and nothing else.
func ParseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) != 10 {
		return time.Time{}, fmt.Errorf("bad date %q: use yyyy-mm-dd", s)
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("bad date %q: use yyyy-mm-dd", s)
	}
	return t, nil
}

// DaysBetween is the number of whole calendar days from a to b.
func DaysBetween(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	a0 := time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)
	b0 := time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC)
	return int(math.Round(b0.Sub(a0).Hours() / 24))
}

// Parse reads the CSV. Errors name the data row (the first line after the
// header is row 1) and the line number in the file. A meeting held before it
// was booked is an error, and so is a repeated meeting_id (compared trimmed
// and without letter case).
func Parse(r io.Reader) ([]Meeting, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if err == io.EOF {
		return nil, errors.New("the file is empty: expected a header line with the columns meeting_id, booked_on and held_on")
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read the header: %v", err)
	}
	col := map[string]int{}
	for i, h := range header {
		h = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		if _, seen := col[h]; !seen {
			col[h] = i
		}
	}
	var missing []string
	for _, need := range []string{"meeting_id", "booked_on", "held_on"} {
		if _, ok := col[need]; !ok {
			missing = append(missing, need)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing column(s): %s (the header needs meeting_id, booked_on and held_on)", strings.Join(missing, ", "))
	}
	var out []Meeting
	seen := map[string]int{}
	row := 0
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		line, _ := cr.FieldPos(0)
		if err != nil {
			return nil, fmt.Errorf("row %d (line %d): %v", row+1, line, err)
		}
		row++
		get := func(name string) string {
			i := col[name]
			if i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		id := get("meeting_id")
		if id == "" {
			return nil, fmt.Errorf("row %d (line %d): the meeting_id is empty", row, line)
		}
		booked, err := ParseDate(get("booked_on"))
		if err != nil {
			return nil, fmt.Errorf("row %d (line %d): meeting %q, booked_on: %v", row, line, id, err)
		}
		held, err := ParseDate(get("held_on"))
		if err != nil {
			return nil, fmt.Errorf("row %d (line %d): meeting %q, held_on: %v", row, line, id, err)
		}
		days := DaysBetween(booked, held)
		if days < 0 {
			return nil, fmt.Errorf("row %d (line %d): meeting %q was held on %s, before it was booked on %s", row, line, id, held.Format("2006-01-02"), booked.Format("2006-01-02"))
		}
		key := strings.ToLower(id)
		if first, dup := seen[key]; dup {
			return nil, fmt.Errorf("row %d (line %d): duplicate meeting_id %q (already on row %d)", row, line, id, first)
		}
		seen[key] = row
		out = append(out, Meeting{ID: id, Booked: booked, Held: held, Days: days, Row: row})
	}
	if len(out) == 0 {
		return nil, errors.New("no data rows: the file has a header but no meetings")
	}
	return out, nil
}

// Median is the middle value, or the mean of the two middle values when the
// count is even. It returns 0 for no values.
func Median(v []int) float64 {
	if len(v) == 0 {
		return 0
	}
	c := append([]int(nil), v...)
	sort.Ints(c)
	n := len(c)
	if n%2 == 1 {
		return float64(c[n/2])
	}
	return float64(c[n/2-1]+c[n/2]) / 2
}

// Percentile90 is the nearest-rank 90th percentile: the ceil(0.9 * n)-th
// smallest value. It returns 0 for no values.
func Percentile90(v []int) int {
	n := len(v)
	if n == 0 {
		return 0
	}
	c := append([]int(nil), v...)
	sort.Ints(c)
	rank := (9*n + 9) / 10 // ceil(0.9 * n) with whole numbers
	return c[rank-1]
}

// Analyse summarises the lead times. within must be 0 or more.
func Analyse(meetings []Meeting, within int) (*Summary, error) {
	if within < 0 {
		return nil, fmt.Errorf("bad -within %d: it must be a whole number of 0 or more", within)
	}
	if len(meetings) == 0 {
		return nil, errors.New("no meetings to analyse")
	}
	s := &Summary{Within: within, Meetings: len(meetings)}
	days := make([]int, 0, len(meetings))
	counts := map[int]int{}
	for _, m := range meetings {
		days = append(days, m.Days)
		counts[m.Days]++
		if m.Days > s.Longest {
			s.Longest = m.Days
		}
		if m.Days <= within {
			s.WithinCount++
		}
	}
	s.Median = Median(days)
	s.P90 = Percentile90(days)
	for d, c := range counts {
		s.Distribution = append(s.Distribution, Bucket{Days: d, Count: c})
	}
	sort.Slice(s.Distribution, func(i, j int) bool { return s.Distribution[i].Days < s.Distribution[j].Days })
	return s, nil
}

func one(v float64) string {
	return strconv.FormatFloat(math.Round(v*10)/10, 'f', 1, 64)
}

// Report renders the totals and the distribution as plain text. Percentages
// have one decimal.
func Report(s *Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "meetings: %d\n", s.Meetings)
	fmt.Fprintf(&b, "median lead time: %s days\n", one(s.Median))
	fmt.Fprintf(&b, "p90 lead time (nearest rank): %d days\n", s.P90)
	fmt.Fprintf(&b, "longest lead time: %d days\n", s.Longest)
	fmt.Fprintf(&b, "held within %d days (set by you): %d of %d (%s%%)\n", s.Within, s.WithinCount, s.Meetings, one(s.WithinShare()))
	fmt.Fprintf(&b, "\n%9s  %8s  %6s\n", "lead days", "meetings", "share")
	for _, k := range s.Distribution {
		fmt.Fprintf(&b, "%9d  %8d  %5s%%\n", k.Days, k.Count, one(share(k.Count, s.Meetings)))
	}
	return b.String()
}
