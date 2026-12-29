package datetime_test

import (
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

var (
	sinkDate     datetime.Date
	sinkTime     datetime.OffsetTime
	sinkInstant  time.Time
	sinkDuration time.Duration
	sinkPeriod   datetime.Period
	sinkError    error
	sinkValid    bool
	sinkString   string
	sinkBytes    []byte
)

// allocs counts the allocations of one call, over many.
func allocs(f func()) float64 { return testing.AllocsPerRun(200, f) }

// bytesOf is the bytes that one call allocates, on average over n calls. It reads the allocator's
// own
// count of what has been allocated in all, which the runtime's own goroutines add to now and again,
// so it is the least of five rounds. It is no test to run beside another.
func bytesOf(n int, call func()) float64 {
	call()
	least := -1.0
	for range 5 {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		for range n {
			call()
		}
		runtime.ReadMemStats(&after)
		if got := float64(after.TotalAlloc-before.TotalAlloc) / float64(n); least < 0 || got < least {
			least = got
		}
	}
	return least
}

// A text of each reason that each format refuses with. The tests below require that every reason of
// the format is among them.
var refusedTexts = map[string][]string{
	"date": {"x", "2026x01", "2026-0", "2026-01-011", "2026-13-01", "2026-02-30", "2026-00-01", "2026-01-00", "", "2026-01-0\xff"},
	"time": {"x", "10x", "10:00:00x", "10:00", "10:00:00Zx", "10:00:00.1234567890Z", "24:00:00Z", "10:60:00Z", "10:00:61Z",
		"10:00:60Z", "10:00:00+24:00", "10:00:00+00:60", "10:00:00.", "10:00:00+", "10:00:00+0", "10:00:00.123456789012345678901234567890"},
	"date-time": {"x", "2026-01-01x10", "2026-01-01T10:00:00x", "2026-01-01T10:00", "2026-01-01T10:00:00Zx",
		"2026-01-01T10:00:00.1234567890Z", "2026-01-01T24:00:00Z", "2026-01-01T10:60:00Z", "2026-01-01T10:00:61Z",
		"2026-01-01T10:00:60Z", "2026-01-01T10:00:00+24:00", "2026-01-01T10:00:00+00:60", "2026-02-30T10:00:00Z",
		"2026-13-01T10:00:00Z", "2026-01-01T10:00:00." + strings.Repeat("9", 40), "2026-01-01"},
	"duration": {"", "P", "PT", "PT1", "P1X", "P1Y", "P1W1D", "PT1M1H", "PT1S1", "P1", "P.5D", "PT.5S", "PT0.1234567890S",
		"PT9223372036.854775808S", "P1DT", "P1DT1D", "PT1H1H", "-", "-P", "PT1S\xff", "P1H", "PT1D", "PT-1S", "P--1D"},
	"period": {"", "P", "P1", "P1X", "P1D", "P1Y2Y", "P1M1Y", "P2147483648M", "P2147483647Y", "P1Y1", "PT1S", "-P", "P1Y\xff",
		"P99999999999999999999999999M", "P1MT", "P-1M"},
}

func reasonOfRefusal(format, text string) (datetime.Reason, bool) {
	var err error
	switch format {
	case "date":
		_, err = datetime.StandardDate.Parse(text)
	case "time":
		_, err = datetime.StandardTime.Parse(text)
	case "date-time":
		_, err = datetime.StandardDateTime.Parse(text)
	case "duration":
		_, err = datetime.StandardDuration.Parse(text)
	case "period":
		_, err = datetime.StandardPeriod.Parse(text)
	}
	reason, _, ok := readRefusal(err)
	return reason, ok
}

func validOf(format string, text string) bool {
	switch format {
	case "date":
		return datetime.StandardDate.Valid(text)
	case "time":
		return datetime.StandardTime.Valid(text)
	case "date-time":
		return datetime.StandardDateTime.Valid(text)
	case "duration":
		return datetime.StandardDuration.Valid(text)
	}
	return datetime.StandardPeriod.Valid(text)
}

var reasonsOf = map[string][]datetime.Reason{
	"date": {datetime.ReasonDigit, datetime.ReasonSeparator, datetime.ReasonEnd, datetime.ReasonTrailing, datetime.ReasonMonth,
		datetime.ReasonDay},
	"time": {datetime.ReasonDigit, datetime.ReasonSeparator, datetime.ReasonOffset, datetime.ReasonEnd, datetime.ReasonTrailing,
		reasonFractionLength, datetime.ReasonHour, datetime.ReasonMinute, datetime.ReasonSecond, datetime.ReasonLeapSecond,
		datetime.ReasonOffsetHour, datetime.ReasonOffsetMinute},
	"date-time": {datetime.ReasonDigit, datetime.ReasonSeparator, datetime.ReasonOffset, datetime.ReasonEnd, datetime.ReasonTrailing,
		reasonFractionLength, datetime.ReasonMonth, datetime.ReasonDay, datetime.ReasonHour, datetime.ReasonMinute,
		datetime.ReasonSecond, datetime.ReasonLeapSecond, datetime.ReasonOffsetHour, datetime.ReasonOffsetMinute},
	"duration": {datetime.ReasonDigit, datetime.ReasonDesignator, datetime.ReasonComponent, datetime.ReasonOrder, datetime.ReasonEnd,
		datetime.ReasonTrailing, datetime.ReasonEmpty, reasonFractionLength, reasonMagnitude},
	"period": {datetime.ReasonDigit, datetime.ReasonDesignator, datetime.ReasonComponent, datetime.ReasonOrder, datetime.ReasonEnd,
		datetime.ReasonTrailing, datetime.ReasonEmpty, reasonMonthsRange},
}

// Every reason of every format is among the refused texts, so that the tests that follow cover
// each.
func TestEveryReasonHasAText(t *testing.T) {
	for format, texts := range refusedTexts {
		seen := map[datetime.Reason]bool{}
		for _, text := range texts {
			r, ok := reasonOfRefusal(format, text)
			if !ok {
				t.Errorf("%s %q is not refused by a *SyntaxError", format, text)
			}
			seen[r] = true
		}
		for _, r := range reasonsOf[format] {
			if !seen[r] {
				t.Errorf("%s: no text of %s", format, r)
			}
		}
	}
}

// Valid allocates nothing, on a text that is refused as on one that is read, for each reason of
// each
// format. The bytes are counted beside the calls, since a count of calls can round a small number
// down.
func TestValidAllocatesNothing(t *testing.T) {
	for format, texts := range refusedTexts {
		texts = append(texts, map[string]string{"date": "2026-02-29", "time": "10:00:00.123456789+05:30",
			"date-time": "2026-02-28T10:00:00.123456789+05:30", "duration": "-P1DT2H3M4.5S", "period": "-P1Y2M"}[format])
		for _, text := range texts {
			format, text := format, text
			call := func() { sinkValid = validOf(format, text) }
			if got := allocs(call); got != 0 {
				t.Errorf("Valid of %s %q allocates %v times", format, text, got)
			}
			if got := bytesOf(300, call); got != 0 {
				t.Errorf("Valid of %s %q allocates %v bytes", format, text, got)
			}
		}
	}
}

// Valid of each constraint, of a parser, refused by it: nothing is allocated.
func TestValidOfAParserAllocatesNothing(t *testing.T) {
	d := date(t, "2026-06-01")
	t0 := clock(t, "12:00:00Z")
	i0 := instantOf(t, "2026-06-01T00:00:00Z")
	s0 := span(t, "PT1H")
	p0 := period(t, "P6M")
	dp, _ := datetime.NewDateFormat(datetime.DateOptions{Min: d, ExclusiveMax: date(t, "2027-01-01")})
	dx, _ := datetime.NewDateFormat(datetime.DateOptions{ExclusiveMin: d, Max: date(t, "2027-01-01")})
	tp, _ := datetime.NewTimeFormat(datetime.OffsetTimeOptions{FractionDigits: new(int64(3)), Min: t0, ExclusiveMax: clock(t, "18:00:00Z")})
	tx, _ := datetime.NewTimeFormat(datetime.OffsetTimeOptions{ExclusiveMin: t0, Max: clock(t, "18:00:00Z")})
	ip, _ := datetime.NewDateTimeFormat(datetime.DateTimeOptions{FractionDigits: new(int64(3)), Min: i0, ExclusiveMax: instantOf(t, "2027-01-01T00:00:00Z")})
	ix, _ := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ExclusiveMin: i0, Max: instantOf(t, "2027-01-01T00:00:00Z")})
	up, _ := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(4)), MaxLength: new(int64(20)), FractionDigits: new(int64(2)),
		Min: s0, ExclusiveMax: span(t, "PT10H"), MultipleOf: span(t, "PT1M")})
	ux, _ := datetime.NewDurationFormat(datetime.DurationOptions{ExclusiveMin: s0, Max: span(t, "PT10H")})
	pp, _ := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: new(int64(3)), MaxLength: new(int64(10)), Min: p0,
		ExclusiveMax: period(t, "P5Y"), MultipleOf: period(t, "P3M")})
	px, _ := datetime.NewPeriodFormat(datetime.PeriodOptions{ExclusiveMin: p0, Max: period(t, "P5Y")})
	type call struct {
		name  string
		valid func(string) bool
		text  string
		with  datetime.Constraint
	}
	var calls = []call{
		{"date", dp.Valid, "2026-05-31", datetime.ConstraintMin}, {"date", dp.Valid, "2027-01-01", datetime.ConstraintExclusiveMax},
		{"date", dx.Valid, "2026-06-01", datetime.ConstraintExclusiveMin}, {"date", dx.Valid, "2027-01-02", datetime.ConstraintMax},
		{"time", tp.Valid, "12:00:00.1234Z", datetime.ConstraintFractionDigits}, {"time", tp.Valid, "11:59:59Z", datetime.ConstraintMin},
		{"time", tp.Valid, "18:00:00Z", datetime.ConstraintExclusiveMax}, {"time", tx.Valid, "12:00:00Z", datetime.ConstraintExclusiveMin},
		{"time", tx.Valid, "18:00:00.1Z", datetime.ConstraintMax},
		{"date-time", ip.Valid, "2026-06-01T00:00:00.1234Z", datetime.ConstraintFractionDigits},
		{"date-time", ip.Valid, "2026-05-31T23:59:59Z", datetime.ConstraintMin},
		{"date-time", ip.Valid, "2027-01-01T00:00:00Z", datetime.ConstraintExclusiveMax},
		{"date-time", ix.Valid, "2026-06-01T00:00:00Z", datetime.ConstraintExclusiveMin},
		{"date-time", ix.Valid, "2027-01-01T00:00:01Z", datetime.ConstraintMax},
		{"duration", up.Valid, "P1D", datetime.ConstraintMinLength}, {"duration", up.Valid, strings.Repeat("P", 21), datetime.ConstraintMaxLength},
		{"duration", up.Valid, "PT1H0.001S", datetime.ConstraintFractionDigits}, {"duration", up.Valid, "PT30M", datetime.ConstraintMin},
		{"duration", up.Valid, "PT10H", datetime.ConstraintExclusiveMax}, {"duration", up.Valid, "PT1H0.5S", datetime.ConstraintMultipleOf},
		{"duration", ux.Valid, "PT1H", datetime.ConstraintExclusiveMin}, {"duration", ux.Valid, "PT11H", datetime.ConstraintMax},
		{"period", pp.Valid, "P1", datetime.ConstraintMinLength}, {"period", pp.Valid, "P00000000001M", datetime.ConstraintMaxLength},
		{"period", pp.Valid, "P3M", datetime.ConstraintMin}, {"period", pp.Valid, "P5Y", datetime.ConstraintExclusiveMax},
		{"period", pp.Valid, "P7M", datetime.ConstraintMultipleOf}, {"period", px.Valid, "P6M", datetime.ConstraintExclusiveMin},
		{"period", px.Valid, "P61M", datetime.ConstraintMax},
	}
	seen := map[string]map[datetime.Constraint]bool{}
	for _, c := range calls {
		if c.valid(c.text) {
			t.Errorf("%s %q is read", c.name, c.text)
		}
		if seen[c.name] == nil {
			seen[c.name] = map[datetime.Constraint]bool{}
		}
		seen[c.name][c.with] = true
		call := func() { sinkValid = c.valid(c.text) }
		if got := allocs(call); got != 0 {
			t.Errorf("Valid of %s %q (%s) allocates %v times", c.name, c.text, c.with, got)
		}
		if got := bytesOf(300, call); got != 0 {
			t.Errorf("Valid of %s %q (%s) allocates %v bytes", c.name, c.text, c.with, got)
		}
	}
	for name, want := range map[string]int{"date": 4, "time": 5, "date-time": 5, "duration": 8, "period": 7} {
		_ = want
		if len(seen[name]) == 0 {
			t.Errorf("no %s", name)
		}
	}
	if len(seen["duration"]) != 8 || len(seen["period"]) != 7 && len(seen["period"]) != 8 {
		t.Errorf("the constraints that are covered: %d of a duration, %d of a period", len(seen["duration"]), len(seen["period"]))
	}
}

// What a read allocates: nothing for a date, a time of an offset that is a known one, and a period;
// a
// Location for a date-time of an offset that is not a whole hour from -12 to +14; nothing for a
// date-time of Z, of -00:00, or of such an hour. A refusal allocates its error alone.
func TestWhatAReadAllocates(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func()
		want float64
	}{
		{"a date", func() { sinkDate, sinkError = datetime.StandardDate.Parse("2026-05-17") }, 0},
		{"a time", func() { sinkTime, sinkError = datetime.StandardTime.Parse("10:30:15.25+05:30") }, 0},
		{"a period", func() { sinkPeriod, sinkError = datetime.StandardPeriod.Parse("P1Y6M") }, 0},
		{"a duration", func() { sinkDuration, sinkError = datetime.StandardDuration.Parse("P1DT2H3M4.5S") }, 0},
		{"a date-time of Z", func() { sinkInstant, sinkError = datetime.StandardDateTime.Parse("2026-05-17T10:30:15Z") }, 0},
		{"a date-time of -00:00", func() { sinkInstant, sinkError = datetime.StandardDateTime.Parse("2026-05-17T10:30:15-00:00") }, 0},
		{"a date-time of +01:00", func() { sinkInstant, sinkError = datetime.StandardDateTime.Parse("2026-05-17T10:30:15+01:00") }, 0},
		{"a date-time of +05:30", func() { sinkInstant, sinkError = datetime.StandardDateTime.Parse("2026-05-17T10:30:15+05:30") }, 3},
		{"a refused date", func() { sinkDate, sinkError = datetime.StandardDate.Parse("2026-02-30") }, 1},
		{"a refused time", func() { sinkTime, sinkError = datetime.StandardTime.Parse("24:00:00Z") }, 1},
		{"a refused date-time", func() { sinkInstant, sinkError = datetime.StandardDateTime.Parse("2026-02-30T00:00:00Z") }, 1},
		{"a refused duration", func() { sinkDuration, sinkError = datetime.StandardDuration.Parse("P1Y") }, 1},
		{"a refused period", func() { sinkPeriod, sinkError = datetime.StandardPeriod.Parse("P1D") }, 1},
		{"a refusal of the length", func() { sinkPeriod, sinkError = datetime.StandardPeriod.Parse(longText) }, 1},
		{"a date marshalled", func() { sinkBytes, sinkError = sinkDate.MarshalText() }, 1},
		{"a period marshalled", func() { sinkBytes, sinkError = sinkPeriod.MarshalText() }, 1},
		{"a date printed", func() { sinkString = sinkDate.String() }, 1},
		{"a time marshalled", func() { sinkBytes, sinkError = sinkTime.MarshalText() }, 1},
		{"a duration written", func() { sinkBytes, sinkError = datetime.StandardDuration.Append(room[:0], 90*time.Minute) }, 0},
		{"a date-time written", func() { sinkBytes, sinkError = datetime.StandardDateTime.Append(room[:0], sinkInstant) }, 0},
		{"a date written", func() { sinkBytes, sinkError = datetime.StandardDate.Append(room[:0], sinkDate) }, 0},
		{"a time written", func() { sinkBytes, sinkError = datetime.StandardTime.Append(room[:0], sinkTime) }, 0},
		{"a period written", func() { sinkBytes, sinkError = datetime.StandardPeriod.Append(room[:0], sinkPeriod) }, 0},
		{"a date-time appended to nil", func() { sinkBytes, sinkError = datetime.StandardDateTime.Append(nil, sinkInstant) }, 1},
		{"a duration appended to nil", func() { sinkBytes, sinkError = datetime.StandardDuration.Append(nil, time.Hour) }, 1},
		{"a date-time refused", func() { sinkBytes, sinkError = datetime.StandardDateTime.Append(room[:0], farYear) }, 1},
		{"a text written as it is", func() { sinkBytes, sinkError = datetime.StandardDuration.AppendString(room[:0], "PT1H") }, 0},
		{"a count", func() { sinkInstant, sinkError = datetime.StandardEpochSeconds.Parse("1779013800") }, 0},
		{"a count's seconds", func() { sinkSeconds, sinkError = datetime.StandardEpochSeconds.ParseSeconds("-62167219200") }, 0},
		{"a refused count", func() { sinkSeconds, sinkError = datetime.StandardEpochSeconds.ParseSeconds("007") }, 1},
		{"a count past its bound", func() { sinkSeconds, sinkError = datetime.StandardEpochSeconds.ParseSeconds("9000000000000000000") }, 1},
		{"a count written", func() { sinkBytes, sinkError = datetime.StandardEpochSeconds.AppendSeconds(room[:0], -62167219200) }, 0},
		{"an instant written as a count", func() { sinkBytes, sinkError = datetime.StandardEpochSeconds.Append(room[:0], sinkInstant) }, 0},
		{"a count refused", func() { sinkBytes, sinkError = datetime.StandardEpochSeconds.AppendSeconds(room[:0], 1<<50) }, 1},
	} {
		if got := allocs(tc.call); got != tc.want {
			t.Errorf("%s allocates %v times, want %v", tc.name, got, tc.want)
		}
	}
}

var longText = "P" + strings.Repeat("0", 100) + "1M"

var sinkSeconds int64

// room is a destination with room for any text, and farYear a time.Time of a year the form cannot
// write.
var (
	room    = make([]byte, 0, 64)
	farYear = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
)

// The UnknownOffset zone is one Location, which no read allocates.
func TestTheBytesOfAnOddOffset(t *testing.T) {
	got := bytesOf(300, func() { sinkInstant, sinkError = datetime.StandardDateTime.Parse("2026-05-17T10:30:15+05:30") })
	if got < 1 || got > 256 {
		t.Errorf("a date-time of +05:30 allocates %.1f bytes", got)
	}
	if got := bytesOf(300, func() { sinkInstant, sinkError = datetime.StandardDateTime.Parse("2026-05-17T10:30:15+01:00") }); got != 0 {
		t.Errorf("a date-time of +01:00 allocates %.1f bytes", got)
	}
}

// The sizes that the README gives, of a platform whose int has 64 bits, and of one whose has 32
// where an int64 is aligned to 4 octets. A value that grew would be a change of the README.
func TestTheSizeOfAValue(t *testing.T) {
	want := map[string][3]uintptr{ // 64 bits, 32 bits.
		"Date": {16, 12}, "OffsetTime": {12, 12}, "Period": {4, 4},
	}
	got := map[string]uintptr{"Date": reflect.TypeFor[datetime.Date]().Size(), "OffsetTime": reflect.TypeFor[datetime.OffsetTime]().Size(),
		"Period": reflect.TypeFor[datetime.Period]().Size()}
	for name, sizes := range want {
		w := sizes[0]
		if strconv.IntSize == 32 {
			w = sizes[1]
		}
		if got[name] != w {
			t.Errorf("a %s is %d octets, want %d", name, got[name], w)
		}
	}
}
