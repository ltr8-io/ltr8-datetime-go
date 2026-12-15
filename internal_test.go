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

// inByOffsets is what In does for a year that an int does not hold, which no 64-bit platform has.
// For the years that an int holds it must give the midnight that time.Date gives, in a zone with
// rules and in a zone with none: the old shift by cycles of 400 years did not, for a zone keeps
// its local mean time before its first rule.
func TestInByOffsetsIsTimeDate(t *testing.T) {
	zones := []*time.Location{time.UTC, time.FixedZone("", 14*3600), time.FixedZone("", -12*3600)}
	for _, name := range []string{"America/New_York", "Pacific/Apia", "Europe/London", "Australia/Lord_Howe"} {
		zone, err := time.LoadLocation(name)
		if err != nil {
			t.Skipf("no zone %s: %v", name, err)
		}
		zones = append(zones, zone)
	}
	for _, year := range []int64{minYear, minYear + 1, -1 << 31, -(1 << 30) - 1, -1 << 30, -400, -1, 0, 1900, 1918, 1945, 2026,
		1<<30 - 1, 1 << 30, 1<<31 - 1, 1 << 31, maxYear - 1, maxYear} {
		for _, md := range [][2]int{{1, 1}, {3, 1}, {3, 8}, {10, 28}, {12, 31}} {
			d, err := NewDate(year, md[0], md[1])
			if err != nil {
				t.Fatal(err)
			}
			if int64(int(year)) != year {
				continue // time.Date takes an int.
			}
			for _, zone := range zones {
				got := d.inByOffsets(zone)
				want := time.Date(int(year), time.Month(md[0]), md[1], 0, 0, 0, 0, zone)
				if !got.Equal(want) || got.Location() != zone {
					t.Errorf("%v in %v: %v, time.Date gives %v", d, zone, got, want)
				}
			}
		}
	}
}

// Where a zone changes its offset at midnight, or skips a day, the midnight is the one that
// time.Date gives, which takes a second pass over the offset.
func TestInByOffsetsAtATransition(t *testing.T) {
	for _, tc := range []struct {
		zone       string
		year       int64
		month, day int
	}{
		{"Pacific/Apia", 2011, 12, 29}, {"Pacific/Apia", 2011, 12, 30}, {"Pacific/Apia", 2011, 12, 31},
		{"America/Sao_Paulo", 2018, 11, 3}, {"America/Sao_Paulo", 2018, 11, 4}, {"America/Havana", 2018, 3, 11},
		{"Pacific/Kwajalein", 1993, 8, 21}, {"Pacific/Kiritimati", 1994, 12, 31}, {"Asia/Beirut", 2018, 3, 25},
		{"America/Sao_Paulo", 2018, 2, 17}, {"Africa/Cairo", 2023, 4, 28},
	} {
		zone, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Skipf("no zone %s: %v", tc.zone, err)
		}
		d, err := NewDate(tc.year, tc.month, tc.day)
		if err != nil {
			t.Fatal(err)
		}
		got := d.inByOffsets(zone)
		want := time.Date(int(tc.year), time.Month(tc.month), tc.day, 0, 0, 0, 0, zone)
		if !got.Equal(want) {
			t.Errorf("%s %v: %v, time.Date gives %v", tc.zone, d, got, want)
		}
	}
}
