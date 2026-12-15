package datetime

import (
	"math"
	"testing"
	"time"
)

// civilOf adds the offset to a count of seconds that may be the greatest or the least of an int64,
// and so it splits the count into days first. At either end of what a time.Time holds, in the
// greatest and the least offset, the year is the true one, past the range of a Date and not
// wrapped to the other side of it: a Date refuses it as a year either way, so only the fields
// themselves tell a sum that wraps from one that does not.
func TestCivilOfAtBothEndsOfTheRange(t *testing.T) {
	for _, tc := range []struct {
		name   string
		t      time.Time
		past   bool // The year is past maxYear, and otherwise before minYear.
		offset int
	}{
		{"the last instant", time.Unix(math.MaxInt64, 999_999_999).UTC(), true, 0},
		{"the last instant at +14:00", time.Unix(math.MaxInt64, 0).In(time.FixedZone("", 14*3600)), true, 14 * 3600},
		{"the last instant at +23:59:59", time.Unix(math.MaxInt64, 0).In(time.FixedZone("", 86399)), true, 86399},
		{"the last second before it at +23:59", time.Unix(math.MaxInt64-86400, 0).In(time.FixedZone("", 1439*60)), true, 1439 * 60},
		{"the first instant", time.Unix(math.MinInt64, 0).UTC(), false, 0},
		{"the first instant at -12:00", time.Unix(math.MinInt64, 0).In(time.FixedZone("", -12*3600)), false, -12 * 3600},
		{"the first instant at -23:59:59", time.Unix(math.MinInt64, 0).In(time.FixedZone("", -86399)), false, -86399},
	} {
		year, month, day, hour, minute, second, _, offset := civilOf(tc.t)
		if tc.past && year < maxYear || !tc.past && year > minYear {
			t.Errorf("%s: the year is %d", tc.name, year)
		}
		if offset != tc.offset || month < 1 || month > 12 || day < 1 || day > 31 || hour < 0 || hour > 23 ||
			minute < 0 || minute > 59 || second < 0 || second > 59 {
			t.Errorf("%s: %d-%d-%d %d:%d:%d, offset %d", tc.name, year, month, day, hour, minute, second, offset)
		}
	}
	// What time.Time holds, and the calendar says alike where the host is right.
	year, month, day, hour, minute, second, _, _ := civilOf(time.Unix(math.MaxInt64, 0).UTC())
	if year != 292277026596 || month != 12 || day != 4 || hour != 15 || minute != 30 || second != 7 {
		t.Errorf("the last second is %d-%d-%d %d:%d:%d", year, month, day, hour, minute, second)
	}
	year, month, day, hour, minute, second, _, _ = civilOf(time.Unix(math.MinInt64, 0).UTC())
	if year != -292277022657 || month != 1 || day != 27 || hour != 8 || minute != 29 || second != 52 {
		t.Errorf("the first second is %d-%d-%d %d:%d:%d", year, month, day, hour, minute, second)
	}
}
