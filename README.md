# meeting-lead-time-report

Go command line tool and library. Give it a CSV with the columns meeting_id, booked_on and held_on (dates as yyyy-mm-dd) and it reports the lead time of each meeting: held_on minus booked_on in whole calendar days. The output gives the number of meetings, the median lead time (one decimal; with an even count it is the mean of the two middle values), the p90 (nearest rank: the ceil(0.9 * n)-th smallest value), the longest lead time, the share of meetings held within N days of booking, and a distribution table with each distinct number of days, its count and its share of all meetings (one decimal), in ascending order. N is set by you with -within. The tool reads no clock and makes no network calls. The meeting_id values are compared trimmed and without letter case, and a repeated id is an error.

Part of the [OneGTMLab](https://www.onegtmlab.dev) free GTM tools. Background on the idea: [growth playbooks](https://www.onegtmlab.dev/growth-playbooks).

## Install

```
go install github.com/jaizendra-netizen/meeting-lead-time-report/cmd/meeting-lead-time-report@latest
```

## Use

Usage: meeting-lead-time-report -within 7 FILE.csv. The CSV needs the columns meeting_id, booked_on and held_on (any order, any letter case in the header); other columns are ignored. -within defaults to 7 and is set by you; a meeting held exactly N days after booking counts as within N days. Exit code 0 when the report ran, 1 on an error: a missing file, a missing column, an empty meeting_id, a date that is not a real yyyy-mm-dd date, a meeting held before it was booked (the message names the row, the line and the meeting), a duplicate meeting_id, -within below 0, or no rows. In the sample the ten lead times are 0, 1, 1, 2, 3, 5, 7, 7, 9 and 14 days, so the median is (3 + 5) / 2 = 4.0, the p90 is the 9th smallest value, 9, the longest is 14 and 8 of 10 meetings (80.0%) were held within 7 days.

```
$ go run ./cmd/meeting-lead-time-report -within 7 sample.csv
meetings: 10
median lead time: 4.0 days
p90 lead time (nearest rank): 9 days
longest lead time: 14 days
held within 7 days (set by you): 8 of 10 (80.0%)

lead days  meetings   share
        0         1   10.0%
        1         2   20.0%
        2         1   10.0%
        3         1   10.0%
        5         1   10.0%
        7         2   20.0%
        9         1   10.0%
       14         1   10.0%
```

## Test

```
go test ./...
go vet ./...
```

Offline, no network calls, no dependencies beyond the language runtime. MIT licensed.
