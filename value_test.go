package datetime_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

const (
	minYear = -292277022399
	maxYear = 292277024626
)

// The making of a date: a day that does not exist, year 0000 and its 29th of February, and the
// years that a Date holds and the first beyond each end.
func TestNewDate(t *testing.T) {
	for _, tc := range []struct {
		year       int64
		month, day int
		field      datetime.Field // The refused field, or none.
	}{
		{2026, 1, 31, ""}, {2026, 2, 29, datetime.FieldDay}, {2024, 2, 29, ""}, {1900, 2, 29, datetime.FieldDay}, {2000, 2, 29, ""},
		{0, 2, 29, ""}, {0, 2, 30, datetime.FieldDay}, {-1, 2, 29, datetime.FieldDay}, {-4, 2, 29, ""}, {-100, 2, 29, datetime.FieldDay},
		{-400, 2, 29, ""}, {1, 1, 0, datetime.FieldDay}, {1, 0, 1, datetime.FieldMonth}, {1, 13, 1, datetime.FieldMonth}, {1, 1, 32, datetime.FieldDay},
		{2026, 4, 31, datetime.FieldDay}, {2026, 12, 31, ""}, {9999, 12, 31, ""}, {10000, 1, 1, ""},
		{minYear, 1, 1, ""}, {maxYear, 12, 31, ""}, {minYear - 1, 1, 1, datetime.FieldYear}, {maxYear + 1, 1, 1, datetime.FieldYear},
		{math.MinInt64, 1, 1, datetime.FieldYear}, {math.MaxInt64, 12, 31, datetime.FieldYear}, {2026, math.MinInt, 1, datetime.FieldMonth},
		{2026, 1, math.MaxInt, datetime.FieldDay},
	} {
		d, err := datetime.NewDate(tc.year, tc.month, tc.day)
		if tc.field == "" {
			if err != nil || d.Year() != tc.year || d.Month() != tc.month || d.Day() != tc.day {
				t.Errorf("%d-%d-%d: %v, %v", tc.year, tc.month, tc.day, d, err)
			}
			continue
		}
		refusal, ok := err.(*datetime.RangeError)
		if !ok || refusal.Field != tc.field || d != (datetime.Date{}) {
			t.Errorf("%d-%d-%d: %v, %v, want a *RangeError of %s", tc.year, tc.month, tc.day, d, err, tc.field)
		}
	}
}

func TestTheZeroValues(t *testing.T) {
	var d datetime.Date
	if d.Year() != 0 || d.Month() != 1 || d.Day() != 1 || d.String() != "0000-01-01" {
		t.Errorf("the zero Date is %v", d)
	}
	var o datetime.OffsetTime
	if o.String() != "00:00:00+00:00" || o.UnknownOffset() || o.OffsetMinutes() != 0 {
		t.Errorf("the zero OffsetTime is %v", o)
	}
	var p datetime.Period
	if p.String() != "P0M" || p.Months() != 0 {
		t.Errorf("the zero Period is %v", p)
	}
	if want, _ := datetime.NewDate(0, 1, 1); d != want {
		t.Error("the zero Date is not 0000-01-01")
	}
	if want, _ := datetime.NewOffsetTime(0, 0, 0, 0, 0, false); o != want {
		t.Error("the zero OffsetTime is not 00:00:00Z")
	}
	if got, err := dateText(d); got != "0000-01-01" || err != nil {
		t.Errorf("%q, %v", got, err)
	}
}

// The making of a time: each field at its edge and one past it, an offset of +-23:59 and one past
// it, and an unknown offset that is not 0.
func TestNewOffsetTime(t *testing.T) {
	for _, tc := range []struct {
		hour, minute, second, nanosecond, offset int
		unknown                                  bool
		field                                    datetime.Field
	}{
		{0, 0, 0, 0, 0, false, ""}, {23, 59, 59, 999_999_999, 1439, false, ""}, {23, 59, 59, 999_999_999, -1439, false, ""},
		{12, 0, 0, 0, 0, true, ""}, {24, 0, 0, 0, 0, false, datetime.FieldHour}, {-1, 0, 0, 0, 0, false, datetime.FieldHour},
		{0, 60, 0, 0, 0, false, datetime.FieldMinute}, {0, -1, 0, 0, 0, false, datetime.FieldMinute}, {0, 0, 60, 0, 0, false, datetime.FieldSecond},
		{0, 0, -1, 0, 0, false, datetime.FieldSecond}, {0, 0, 0, 1_000_000_000, 0, false, datetime.FieldNanosecond},
		{0, 0, 0, -1, 0, false, datetime.FieldNanosecond}, {0, 0, 0, 0, 1440, false, datetime.FieldOffsetMinutes},
		{0, 0, 0, 0, -1440, false, datetime.FieldOffsetMinutes}, {0, 0, 0, 0, 1, true, datetime.FieldUnknownOffset},
		{0, 0, 0, 0, -1, true, datetime.FieldUnknownOffset}, {0, 0, 0, 0, 0, false, ""},
		{math.MaxInt, 0, 0, 0, 0, false, datetime.FieldHour}, {0, 0, 0, math.MinInt, 0, false, datetime.FieldNanosecond},
		{0, 0, 0, 0, math.MaxInt, false, datetime.FieldOffsetMinutes}, {0, 0, 0, 0, math.MinInt, false, datetime.FieldOffsetMinutes},
		{24, 60, 60, -1, 9999, true, datetime.FieldHour},
	} {
		v, err := datetime.NewOffsetTime(tc.hour, tc.minute, tc.second, tc.nanosecond, tc.offset, tc.unknown)
		if tc.field == "" {
			if err != nil || v.Hour() != tc.hour || v.Minute() != tc.minute || v.Second() != tc.second ||
				v.Nanosecond() != tc.nanosecond || v.OffsetMinutes() != tc.offset || v.UnknownOffset() != tc.unknown {
				t.Errorf("%+v: %v, %v", tc, v, err)
			}
			continue
		}
		refusal, ok := err.(*datetime.RangeError)
		if !ok || refusal.Field != tc.field || v != (datetime.OffsetTime{}) {
			t.Errorf("%+v: %v, %v, want a *RangeError of %s", tc, v, err, tc.field)
		}
	}
}

// A value that does not change: the accessors answer what was made, and a copy is equal. Two that
// are equal have one hash, which a map shows.
func TestValuesAreImmutableAndHashAlike(t *testing.T) {
	a, _ := datetime.NewDate(2026, 5, 17)
	b, _ := datetime.StandardDate.Parse("2026-05-17")
	m := map[datetime.Date]int{a: 1}
	m[b]++
	if len(m) != 1 || m[a] != 2 || a != b {
		t.Errorf("%v", m)
	}
	x, _ := datetime.StandardTime.Parse("10:00:00+05:30")
	y, _ := datetime.NewOffsetTime(10, 0, 0, 0, 330, false)
	n := map[datetime.OffsetTime]int{x: 1}
	n[y]++
	if len(n) != 1 || x != y {
		t.Errorf("%v", n)
	}
	p, _ := datetime.StandardPeriod.Parse("P1Y")
	q, _ := datetime.StandardPeriod.Parse("P12M")
	r := map[datetime.Period]int{p: 1}
	r[q]++
	if len(r) != 1 || p != q || p != datetime.NewPeriod(12) {
		t.Errorf("%v", r)
	}
	// The copy of a value changes with nothing: the methods take the value, and no field is
	// exported.
	c := a
	_ = c.String()
	if c != a {
		t.Error("a method changed the date")
	}
}

// The order of two dates, and of two times by their time of day at UTC: two that differ as written
// and are level, and the day that an offset carries a time into.
func TestOrder(t *testing.T) {
	date := func(s string) datetime.Date { d, err := datetime.StandardDate.Parse(s); must(t, err); return d }
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"2026-01-01", "2026-01-02", -1}, {"2026-01-02", "2026-01-01", 1}, {"2026-01-01", "2026-01-01", 0},
		{"2026-01-31", "2026-02-01", -1}, {"2025-12-31", "2026-01-01", -1}, {"0000-01-01", "9999-12-31", -1},
		{"2026-03-01", "2026-02-28", 1}, {"0001-01-01", "0000-12-31", 1},
	} {
		if got := date(tc.a).Compare(date(tc.b)); got != tc.want {
			t.Errorf("%s against %s: %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
	lo, _ := datetime.NewDate(minYear, 1, 1)
	hi, _ := datetime.NewDate(maxYear, 12, 31)
	if lo.Compare(hi) != -1 || hi.Compare(lo) != 1 || lo.Compare(lo) != 0 {
		t.Error("the order of the first and the last date")
	}
	clock := func(s string) datetime.OffsetTime {
		o, err := datetime.StandardTime.Parse(s)
		must(t, err)
		return o
	}
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"10:00:00Z", "11:00:00+01:00", 0}, {"10:00:00Z", "10:00:00-00:00", 0}, {"10:00:00Z", "10:00:00+00:00", 0},
		{"10:00:00Z", "10:00:00+01:00", 1}, {"01:00:00+02:00", "22:30:00Z", 1}, {"22:30:00Z", "01:00:00+02:00", -1},
		{"00:00:00+23:59", "00:02:00Z", -1}, {"00:00:00+23:59", "00:01:00Z", 0}, {"00:00:00-23:59", "23:59:00Z", 0}, {"12:00:00.000000001Z", "12:00:00Z", 1},
		{"12:00:00.5+00:30", "11:30:00.5Z", 0}, {"00:00:00Z", "00:00:00-01:00", -1},
	} {
		if got := clock(tc.a).Compare(clock(tc.b)); got != tc.want {
			t.Errorf("%s against %s: %d, want %d", tc.a, tc.b, got, tc.want)
		}
		if got := clock(tc.b).Compare(clock(tc.a)); got != -tc.want {
			t.Errorf("%s against %s: %d, want %d", tc.b, tc.a, got, -tc.want)
		}
	}
	// Level and not equal.
	if a, b := clock("10:00:00Z"), clock("11:00:00+01:00"); a == b || a.Compare(b) != 0 {
		t.Error("10:00:00Z and 11:00:00+01:00 are level and two values")
	}
	if a, b := clock("10:00:00Z"), clock("10:00:00+00:00"); a == b || a.Compare(b) != 0 {
		t.Error("Z and +00:00 are level and two values under the default")
	}
	if a, b := clock("10:00:00Z"), clock("10:00:00-00:00"); a != b {
		t.Error("Z and -00:00 are one value under the default")
	}
	for _, tc := range []struct {
		a, b datetime.Period
		want int
	}{
		{datetime.NewPeriod(1), datetime.NewPeriod(2), -1}, {datetime.NewPeriod(-1), datetime.NewPeriod(-2), 1},
		{datetime.NewPeriod(0), datetime.NewPeriod(0), 0}, {datetime.NewPeriod(math.MinInt32), datetime.NewPeriod(math.MaxInt32), -1},
	} {
		if got := tc.a.Compare(tc.b); got != tc.want {
			t.Errorf("%v against %v: %d", tc.a, tc.b, got)
		}
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Two date-times further apart than 64 bits of nanoseconds are ordered by the host's Compare, which
// answers by the instant, and not by Sub or UnixNano, which saturate and wrap.
func TestTwoDateTimesFurtherApartThan64BitsOfNanoseconds(t *testing.T) {
	first, err := datetime.StandardDateTime.Parse("0000-01-01T00:00:00Z")
	must(t, err)
	last, err := datetime.StandardDateTime.Parse("9999-12-31T23:59:59.999999999Z")
	must(t, err)
	if first.Compare(last) != -1 || last.Compare(first) != 1 || !first.Before(last) || !last.After(first) {
		t.Error("the order of the first and the last date-time")
	}
	// What the host does in silence: Sub stops at 292 years and UnixNano wraps outside 1678 to
	// 2262.
	if got := last.Sub(first); got != math.MaxInt64 {
		t.Errorf("Sub of 10,000 years is %v, which the README says stops at 292 years", got)
	}
	if first.Sub(last) != math.MinInt64 {
		t.Error("Sub of -10,000 years does not stop")
	}
	later, _ := datetime.StandardDateTime.Parse("2263-01-01T00:00:00Z")
	if later.UnixNano() > 0 {
		t.Errorf("UnixNano of 2263 is %d, which the README says is wrong outside 1678 to 2262", later.UnixNano())
	}
	earlier, _ := datetime.StandardDateTime.Parse("1677-01-01T00:00:00Z")
	if earlier.UnixNano() < 0 {
		t.Errorf("UnixNano of 1677 is %d, which the README says is wrong", earlier.UnixNano())
	}
}

// The date of a time.Time is the date in its own offset, in 64 bits: the extremes of the range
// that a time.Time holds, and a year that an int of 32 bits cannot hold.
func TestDateOf(t *testing.T) {
	plus14 := time.FixedZone("", 14*3600)
	minus12 := time.FixedZone("", -12*3600)
	for _, tc := range []struct {
		t    time.Time
		want string
	}{
		{time.Date(2026, 5, 17, 23, 30, 0, 0, time.UTC), "2026-05-17"},
		{time.Date(2026, 5, 17, 23, 30, 0, 0, minus12), "2026-05-17"},
		{time.Date(2026, 5, 17, 0, 0, 0, 0, plus14), "2026-05-17"},
		{time.Date(2026, 5, 17, 0, 30, 0, 0, plus14).UTC(), "2026-05-16"},
		{time.Date(0, 2, 29, 12, 0, 0, 0, time.UTC), "0000-02-29"},
		{time.Date(0, 1, 1, 0, 0, 0, 0, time.FixedZone("", 3600)), "0000-01-01"},
		{time.Date(0, 1, 1, 0, 0, 0, 0, time.FixedZone("", 3600)).UTC(), "-0001-12-31"},
		{time.Date(9999, 12, 31, 23, 59, 59, 999_999_999, time.UTC), "9999-12-31"},
		{time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), "+10000-01-01"},
		{time.Time{}, "0001-01-01"},
		{time.Unix(0, 0).UTC(), "1970-01-01"},
		{time.Unix(-1, 0).UTC(), "1969-12-31"},
	} {
		d := datetime.DateOf(tc.t)
		if d.String() != tc.want {
			t.Errorf("%v: %v, want %s", tc.t, d, tc.want)
		}
	}
	// The ends of the range of a time.Time, in every offset: DateOf gives what the Date method
	// gives.
	for _, loc := range []*time.Location{time.UTC, plus14, minus12} {
		for _, u := range []int64{math.MaxInt64, math.MaxInt64 - 86400*400, math.MaxInt64 - 86400*366*2000,
			math.MinInt64, math.MinInt64 + 86400*400, math.MinInt64 + 86400*366*2000, 1 << 62, -1 << 62} {
			tm := time.Unix(u, 999_999_999).In(loc)
			y, m, d := tm.Date()
			got := datetime.DateOf(tm)
			if int64(int(got.Year())) != got.Year() {
				continue // On a platform whose int has 32 bits, the host's Date wraps and DateOf does not.
			}
			if got.Year() != int64(y) || got.Month() != int(m) || got.Day() != d {
				t.Errorf("%d in %v: %v, but Date gives %d-%d-%d", u, loc, got, y, m, d)
			}
		}
	}
	// The case that was wrong: a year past those that the host's fields hold gave a year at the
	// other end and no refusal.
	far := int64(292277026600)
	wrapped := time.Date(int(far), 6, 1, 0, 0, 0, 0, time.UTC)
	y, m, d := wrapped.Date()
	if got := datetime.DateOf(wrapped); int64(int(far)) == far && got.Year() != int64(y) || got.Month() != int(m) || got.Day() != d {
		t.Errorf("DateOf of a time past the range is %v, and Date gives %d-%d-%d", got, y, m, d)
	}
}

// A Date is its midnight in a location. Where the year is beyond the host's exact reach, and where
// it is beyond an int of 32 bits, the midnight is the one that the calendar gives and the date
// comes back from it.
func TestDateIn(t *testing.T) {
	zones := []*time.Location{time.UTC, time.FixedZone("", 14*3600), time.FixedZone("", -12*3600),
		time.FixedZone("", 23*3600+59*60), time.FixedZone("", -(23*3600 + 59*60)), datetime.UnknownOffset()}
	years := []int64{minYear, minYear + 1, minYear + 400, -1 << 38, -1 << 31, -(1 << 30) - 1, -(1 << 30), -1 << 29, -400, -1, 0,
		1, 1970, 2026, 9999, 10000, 1 << 29, 1<<30 - 1, 1 << 30, 1<<31 - 1, 1 << 31, 1 << 33, maxYear - 400, maxYear - 1, maxYear}
	for _, year := range years {
		for _, month := range []int{1, 2, 12} {
			for _, day := range []int{1, 28, daysInTheMonth(year, month)} {
				d, err := datetime.NewDate(year, month, day)
				if err != nil {
					t.Fatalf("%d-%d-%d: %v", year, month, day, err)
				}
				for _, zone := range zones {
					midnight := d.In(zone)
					_, offset := midnight.Zone()
					if want := daysSinceEpoch(year, month, day)*86400 - int64(offset); midnight.Unix() != want {
						t.Errorf("%d-%d-%d in %v: unix %d, want %d", year, month, day, zone, midnight.Unix(), want)
					}
					if midnight.Location() != zone {
						t.Errorf("%d-%d-%d: the location is %v, not %v", year, month, day, midnight.Location(), zone)
					}
					if back := datetime.DateOf(midnight); back != d {
						t.Errorf("%d-%d-%d in %v: back is %v", year, month, day, zone, back)
					}
					if midnight.Nanosecond() != 0 {
						t.Errorf("%d-%d-%d: a fraction", year, month, day)
					}
				}
			}
		}
	}
	testDateInNamedZones(t)
	defer func() {
		if r := recover(); r == nil {
			t.Error("In of a nil location did not panic")
		}
	}()
	d, _ := datetime.NewDate(2026, 1, 1)
	d.In(nil)
}

// daysSinceEpoch and daysInTheMonth are the calendar again, apart from the library's: by a count
// of days from year 0 that uses no table of the library.
func daysSinceEpoch(year int64, month, day int) int64 {
	// Days from 0000-03-01 in 400-year cycles of 146097 days, then within the cycle.
	y := year
	m := int64(month)
	if m < 3 {
		y--
		m += 12
	}
	cycles := y / 400
	if y%400 < 0 {
		cycles--
	}
	inCycle := y - cycles*400
	days := cycles*146097 + inCycle*365 + inCycle/4 - inCycle/100 + (153*(m-3)+2)/5 + int64(day) - 1
	return days - 719468
}

func daysInTheMonth(year int64, month int) int {
	switch month {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	}
	return 31
}

func TestTheCalendarOfTheTestsAgreesWithTheHosts(t *testing.T) {
	for _, tc := range []struct {
		year       int
		month, day int
	}{{1970, 1, 1}, {2026, 5, 17}, {0, 2, 29}, {-1, 12, 31}, {9999, 12, 31}, {1900, 3, 1}, {2000, 2, 29}} {
		host := time.Date(tc.year, time.Month(tc.month), tc.day, 0, 0, 0, 0, time.UTC).Unix() / 86400
		if got := daysSinceEpoch(int64(tc.year), tc.month, tc.day); got != host {
			t.Errorf("%+v: %d, the host's %d", tc, got, host)
		}
	}
}

func TestString(t *testing.T) {
	for _, tc := range []struct {
		year       int64
		month, day int
		want       string
	}{
		{2026, 5, 17, "2026-05-17"}, {0, 1, 1, "0000-01-01"}, {9999, 12, 31, "9999-12-31"}, {10000, 1, 1, "+10000-01-01"},
		{-1, 12, 31, "-0001-12-31"}, {-4, 2, 29, "-0004-02-29"}, {-12345, 1, 2, "-12345-01-02"},
		{maxYear, 12, 31, "+292277024626-12-31"}, {minYear, 1, 1, "-292277022399-01-01"},
	} {
		d, err := datetime.NewDate(tc.year, tc.month, tc.day)
		must(t, err)
		if d.String() != tc.want {
			t.Errorf("%q, want %q", d.String(), tc.want)
		}
		text, err := dateText(d)
		if 0 <= tc.year && tc.year <= 9999 {
			if err != nil || text != tc.want {
				t.Errorf("Text %q, %v", text, err)
			}
		} else if _, ok := err.(*datetime.TextError); !ok || text != "" {
			t.Errorf("Text of year %d: %q, %v", tc.year, text, err)
		}
	}
	if s := fmt.Sprint(datetime.NewPeriod(18)); s != "P1Y6M" {
		t.Errorf("%q", s)
	}
}

// In a zone with rules, a year at either end and at 2^30 is the midnight that time.Date gives
// where the year is one that an int holds, and the midnight of the zone's offset at the instant
// where it is not. A zone keeps its local mean time before its first rule, so no year is moved by
// whole cycles: New York at the year -2^31 was 00:03:58 -0456 LMT, and Apia and London gave the
// day before.
func testDateInNamedZones(t *testing.T) {
	for _, name := range []string{"America/New_York", "Pacific/Apia", "Europe/London", "Australia/Lord_Howe",
		"Asia/Kolkata", "Pacific/Kiritimati"} {
		zone, err := time.LoadLocation(name)
		if err != nil {
			t.Skipf("no zone %s: %v", name, err)
		}
		for _, year := range []int64{minYear, minYear + 1, -1 << 31, -(1 << 30) - 1, -1 << 30, -(1 << 30) + 1, -1, 0, 1900,
			2026, 1<<30 - 1, 1 << 30, 1<<30 + 1, 1 << 31, maxYear - 1, maxYear} {
			for _, md := range [][2]int{{1, 1}, {3, 1}, {7, 1}, {12, 31}} {
				d, err := datetime.NewDate(year, md[0], md[1])
				if err != nil {
					t.Fatal(err)
				}
				got := d.In(zone)
				if back := datetime.DateOf(got); back != d {
					t.Errorf("%s %v: the date in %s is %v", name, d, got, back)
				}
				if h, m, s := got.Clock(); h != 0 || m != 0 || s != 0 {
					t.Errorf("%s %v: %v is not midnight", name, d, got)
				}
				if int64(int(year)) == year {
					if want := time.Date(int(year), time.Month(md[0]), md[1], 0, 0, 0, 0, zone); !got.Equal(want) {
						t.Errorf("%s %v: %v, time.Date gives %v", name, d, got, want)
					}
				}
			}
		}
	}
}

// The order of two times is the order of their dates, at both ends of the years, in a zone of the
// largest offsets, and the first date past each end is refused.
func TestDateOrderMatchesTime(t *testing.T) {
	ref := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, off := range []int{0, 14 * 3600, -12 * 3600, 23*3600 + 59*60, -(23*3600 + 59*60)} {
		zone := time.FixedZone("", off)
		first, _ := datetime.NewDate(minYear, 1, 1)
		last, _ := datetime.NewDate(maxYear, 12, 31)
		if !first.In(zone).Before(ref) || !last.In(zone).After(ref) {
			t.Errorf("offset %d: the order of the first and last dates against 2000 is wrong", off)
		}
		if !first.In(zone).Before(last.In(zone)) {
			t.Errorf("offset %d: first is not before last", off)
		}
		for _, d := range []datetime.Date{first, last} {
			if back := datetime.DateOf(d.In(zone)); back != d {
				t.Errorf("offset %d: %v reads back as %v", off, d, back)
			}
			y, m, day := d.In(zone).Date()
			if int64(int(d.Year())) != d.Year() {
				continue // The host's Date answers an int.
			}
			if int64(y) != d.Year() || int(m) != d.Month() || day != d.Day() {
				t.Errorf("offset %d: %v reads back as %d-%d-%d", off, d, y, m, day)
			}
		}
	}
}
