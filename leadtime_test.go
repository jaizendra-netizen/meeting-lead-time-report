package leadtime

import (
	"os"
	"strings"
	"testing"
)

func parse(t *testing.T, s string) []Meeting {
	t.Helper()
	m, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func parseErr(t *testing.T, s, want string) {
	t.Helper()
	_, err := Parse(strings.NewReader(s))
	if err == nil {
		t.Fatalf("expected an error containing %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not contain %q", err, want)
	}
}

// Hand-checked against sample.csv:
// lead times in days: 0, 1, 1, 2, 3 (30 Jan to 2 Feb), 5, 7, 7 (27 Feb to 6 Mar,
// February 2026 has 28 days), 9, 14 -> 10 meetings.
// Median = mean of the 5th and 6th values (3 and 5) = 4.0.
// p90 = ceil(0.9 * 10) = 9th smallest = 9. Longest = 14.
// Within 7 days: 0, 1, 1, 2, 3, 5, 7, 7 = 8 of 10 = 80.0%.
// Distribution: 0:1 (10.0%), 1:2 (20.0%), 2:1 (10.0%), 3:1 (10.0%), 5:1 (10.0%),
// 7:2 (20.0%), 9:1 (10.0%), 14:1 (10.0%).
func TestSampleNumbers(t *testing.T) {
	f, err := os.Open("sample.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Analyse(m, 7)
	if err != nil {
		t.Fatal(err)
	}
	if s.Meetings != 10 || s.Median != 4.0 || s.P90 != 9 || s.Longest != 14 || s.WithinCount != 8 {
		t.Errorf("summary %+v", s)
	}
	if s.WithinShare() != 80.0 {
		t.Errorf("within share %v", s.WithinShare())
	}
	wantDays := []int{0, 1, 2, 3, 5, 7, 9, 14}
	wantCount := []int{1, 2, 1, 1, 1, 2, 1, 1}
	if len(s.Distribution) != len(wantDays) {
		t.Fatalf("distribution %+v", s.Distribution)
	}
	for i, b := range s.Distribution {
		if b.Days != wantDays[i] || b.Count != wantCount[i] {
			t.Errorf("bucket %d: %+v", i, b)
		}
	}
	rep := Report(s)
	for _, want := range []string{"median lead time: 4.0 days", "p90 lead time (nearest rank): 9 days", "held within 7 days (set by you): 8 of 10 (80.0%)"} {
		if !strings.Contains(rep, want) {
			t.Errorf("report lacks %q:\n%s", want, rep)
		}
	}
}

func TestWithinBoundary(t *testing.T) {
	m := parse(t, "meeting_id,booked_on,held_on\na,2026-01-01,2026-01-08\nb,2026-01-01,2026-01-09\n")
	s, _ := Analyse(m, 7)
	if s.WithinCount != 1 {
		t.Errorf("7 days is within 7, 8 days is not: %+v", s)
	}
	s, _ = Analyse(m, 0)
	if s.WithinCount != 0 {
		t.Errorf("within 0: %+v", s)
	}
}

func TestDaysAcrossYearAndLeapDay(t *testing.T) {
	m := parse(t, "meeting_id,booked_on,held_on\na,2026-12-31,2027-01-01\nb,2028-02-28,2028-03-01\n")
	if m[0].Days != 1 {
		t.Errorf("year end: %d", m[0].Days)
	}
	if m[1].Days != 2 {
		t.Errorf("leap day: %d", m[1].Days)
	}
}

func TestPercentile90NearestRank(t *testing.T) {
	// 1..10: ceil(9) = 9th smallest = 9. 1..11: ceil(9.9) = 10th smallest = 10.
	v := []int{10, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	if p := Percentile90(v); p != 9 {
		t.Errorf("n=10: %d", p)
	}
	v = append(v, 11)
	if p := Percentile90(v); p != 10 {
		t.Errorf("n=11: %d", p)
	}
	if p := Percentile90([]int{4}); p != 4 {
		t.Errorf("n=1: %d", p)
	}
}

func TestMedianOddAndEven(t *testing.T) {
	if m := Median([]int{9, 1, 5}); m != 5 {
		t.Errorf("odd: %v", m)
	}
	if m := Median([]int{1, 2, 4, 9}); m != 3 {
		t.Errorf("even: %v", m)
	}
}

func TestColumnsAnyOrderAnyCase(t *testing.T) {
	m := parse(t, "Held_On, MEETING_ID ,booked_on,extra\n2026-02-03,a1,2026-02-01,x\n")
	if len(m) != 1 || m[0].ID != "a1" || m[0].Days != 2 {
		t.Errorf("got %+v", m)
	}
}

func TestErrors(t *testing.T) {
	parseErr(t, "", "the file is empty")
	parseErr(t, "meeting_id,booked_on\na,2026-01-01\n", "missing column(s): held_on")
	parseErr(t, "meeting_id,booked_on,held_on\n", "no data rows")
	parseErr(t, "meeting_id,booked_on,held_on\na,2026-01-01,2026-01-02\nb,01/02/2026,2026-01-05\n", "row 2 (line 3): meeting \"b\", booked_on: bad date \"01/02/2026\"")
	parseErr(t, "meeting_id,booked_on,held_on\na,2026-01-01,2026-02-30\n", "held_on: bad date \"2026-02-30\"")
	parseErr(t, "meeting_id,booked_on,held_on\na,2026-1-1,2026-01-05\n", "bad date \"2026-1-1\"")
	parseErr(t, "meeting_id,booked_on,held_on\na,2026-01-05,\n", "held_on: bad date \"\"")
	parseErr(t, "meeting_id,booked_on,held_on\na,2026-01-10,2026-01-09\n", "row 1 (line 2): meeting \"a\" was held on 2026-01-09, before it was booked on 2026-01-10")
	parseErr(t, "meeting_id,booked_on,held_on\nA,2026-01-01,2026-01-02\na,2026-01-01,2026-01-03\n", "duplicate meeting_id \"a\"")
	parseErr(t, "meeting_id,booked_on,held_on\n,2026-01-01,2026-01-02\n", "the meeting_id is empty")
}

func TestBadWithin(t *testing.T) {
	m := parse(t, "meeting_id,booked_on,held_on\na,2026-01-01,2026-01-02\n")
	if _, err := Analyse(m, -1); err == nil || !strings.Contains(err.Error(), "-within") {
		t.Errorf("within -1: %v", err)
	}
	if _, err := Analyse(nil, 7); err == nil {
		t.Error("no meetings must be an error")
	}
}
