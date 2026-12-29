package datetime_test

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// What a caller hands a write is not trusted: a zero value, a value no read gives, fields that make
// no value, a text that is no UTF-8. These tests hold every write and every check of the five
// formats to what a caller relies on, of such values and of generated ones.

// aWrite is one write, its check, and the read that says whether the text written is the value.
type aWrite struct {
	name  string
	write func(dst []byte) ([]byte, error)
	check func() bool
	// again reads the text written and says whether it gives the value written back.
	again func(text string) bool
}

// prefix is what dst holds before a write: a character beyond U+FFFF among it, so that a write
// that counts from the start of dst, or rewrites it, is seen.
const prefix = "ab\U0001F600"

// spare fills the capacity of dst past its length, so that a write into it is seen.
const spare = 0xA5

// askWrite holds one write to the rules: it does not panic, nor does its check; the check answers
// true exactly where the write writes; a refused write answers dst as it was given, its length, its
// contents and its array, and writes nothing past its length either; a write keeps what dst held,
// and what it appends reads back as the value written. It answers whether the write wrote.
func askWrite(t *testing.T, w aWrite) bool {
	t.Helper()
	buf := make([]byte, 64)
	for i := range buf {
		buf[i] = spare
	}
	dst := append(buf[:0], prefix...)
	var out []byte
	var err error
	if r := recovered(func() { out, err = w.write(dst) }); r != nil {
		t.Errorf("%s: panics: %v", w.name, r)
		return false
	}
	var checked bool
	if r := recovered(func() { checked = w.check() }); r != nil {
		t.Errorf("%s: its check panics: %v", w.name, r)
		return false
	}
	if checked != (err == nil) {
		t.Errorf("%s: the check answers %v, the write %v", w.name, checked, err)
	}
	if string(buf[:len(prefix)]) != prefix {
		t.Errorf("%s: dst below its length is %q", w.name, buf[:len(prefix)])
	}
	if err != nil {
		if len(out) != len(prefix) || cap(out) != cap(dst) || &out[0] != &buf[0] {
			t.Errorf("%s: refused, it answers %d octets of capacity %d, not dst", w.name, len(out), cap(out))
		}
		for i := len(prefix); i < len(buf); i++ {
			if buf[i] != spare {
				t.Errorf("%s: refused, it wrote %q past the length of dst", w.name, buf[len(prefix):])
				break
			}
		}
		return false
	}
	if len(out) < len(prefix) || string(out[:len(prefix)]) != prefix {
		t.Errorf("%s: wrote %q, which does not keep what dst held", w.name, out)
		return true
	}
	if text := string(out[len(prefix):]); w.again != nil && !w.again(text) {
		t.Errorf("%s: wrote %q, which is not read back as the value written", w.name, text)
	}
	return true
}

func recovered(call func()) (r any) {
	defer func() { r = recover() }()
	call()
	return nil
}

// The fields of a time.Time as the date-time format writes them: in its own offset, and the mark of
// the unknown offset.
type dateTimeFields struct {
	year                                                     int64
	month, day, hour, minute, second, nanosecond, offsetMins int
	unknown                                                  bool
}

func fieldsOfTime(t time.Time) dateTimeFields {
	year, month, day := t.Date()
	hour, minute, second := t.Clock()
	_, offset := t.Zone()
	return dateTimeFields{int64(year), int(month), day, hour, minute, second, t.Nanosecond(), offset / 60,
		t.Location() == datetime.UnknownOffset()}
}

func dateTimeFieldsOf(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
	unknown bool) dateTimeFields {
	return dateTimeFields{year, month, day, hour, minute, second, nanosecond, offsetMinutes, unknown}
}

type clockFields struct {
	hour, minute, second, nanosecond, offsetMinutes int
	unknown                                         bool
}

func timeFieldsOf(hour, minute, second, nanosecond, offsetMinutes int, unknown bool) clockFields {
	return clockFields{hour, minute, second, nanosecond, offsetMinutes, unknown}
}

type dateFields struct {
	year       int64
	month, day int
}

func dateFieldsOf(year int64, month, day int) dateFields { return dateFields{year, month, day} }

// The writes of each format, of a value, of its parts and of a text.

func dateWrites(f *datetime.DateFormat, name string, d datetime.Date) []aWrite {
	return []aWrite{{name + " Append " + d.String(),
		func(dst []byte) ([]byte, error) { return f.Append(dst, d) },
		func() bool { return f.Writable(d) },
		func(s string) bool { again, err := f.Parse(s); return err == nil && again == d }}}
}

func dateFieldWrites(f *datetime.DateFormat, name string, year int64, month, day int) []aWrite {
	want := dateFields{year, month, day}
	return []aWrite{{fmt.Sprintf("%s AppendFields %d %d %d", name, year, month, day),
		func(dst []byte) ([]byte, error) { return f.AppendFields(dst, year, month, day) },
		func() bool { return f.WritableFields(year, month, day) },
		func(s string) bool {
			got, err := datetime.ParseDateValue(f, s, dateFieldsOf)
			return err == nil && got == want
		}}}
}

func timeWrites(f *datetime.TimeFormat, name string, v datetime.OffsetTime) []aWrite {
	return []aWrite{{name + " Append " + v.String(),
		func(dst []byte) ([]byte, error) { return f.Append(dst, v) },
		func() bool { return f.Writable(v) },
		func(s string) bool { again, err := f.Parse(s); return err == nil && again == v }}}
}

func timeFieldWrites(f *datetime.TimeFormat, name string, hour, minute, second, nanosecond, offset int,
	unknown bool) []aWrite {
	want := clockFields{hour, minute, second, nanosecond, offset, unknown}
	return []aWrite{{fmt.Sprintf("%s AppendFields %v", name, want),
		func(dst []byte) ([]byte, error) {
			return f.AppendFields(dst, hour, minute, second, nanosecond, offset, unknown)
		},
		func() bool { return f.WritableFields(hour, minute, second, nanosecond, offset, unknown) },
		func(s string) bool {
			got, err := datetime.ParseTimeValue(f, s, timeFieldsOf)
			return err == nil && got == want
		}}}
}

func dateTimeWrites(f *datetime.DateTimeFormat, name string, v time.Time) []aWrite {
	want := fieldsOfTime(v)
	return []aWrite{{fmt.Sprintf("%s Append %v", name, want),
		func(dst []byte) ([]byte, error) { return f.Append(dst, v) },
		func() bool { return f.Writable(v) },
		func(s string) bool {
			got, err := datetime.ParseDateTimeValue(f, s, dateTimeFieldsOf)
			again, err2 := f.Parse(s)
			return err == nil && err2 == nil && got == want && again.Equal(v)
		}}}
}

func dateTimeFieldWrites(f *datetime.DateTimeFormat, name string, want dateTimeFields) []aWrite {
	w := want
	return []aWrite{{fmt.Sprintf("%s AppendFields %v", name, want),
		func(dst []byte) ([]byte, error) {
			return f.AppendFields(dst, w.year, w.month, w.day, w.hour, w.minute, w.second, w.nanosecond, w.offsetMins,
				w.unknown)
		},
		func() bool {
			return f.WritableFields(w.year, w.month, w.day, w.hour, w.minute, w.second, w.nanosecond, w.offsetMins,
				w.unknown)
		},
		func(s string) bool {
			got, err := datetime.ParseDateTimeValue(f, s, dateTimeFieldsOf)
			return err == nil && got == want
		}}}
}

func durationWrites(f *datetime.DurationFormat, name string, n int64) []aWrite {
	d := time.Duration(n)
	return []aWrite{
		{fmt.Sprintf("%s Append %d", name, n),
			func(dst []byte) ([]byte, error) { return f.Append(dst, d) },
			func() bool { return f.Writable(d) },
			func(s string) bool { again, err := f.Parse(s); return err == nil && again == d }},
		{fmt.Sprintf("%s AppendNanoseconds %d", name, n),
			func(dst []byte) ([]byte, error) { return f.AppendNanoseconds(dst, n) },
			func() bool { return f.WritableNanoseconds(n) },
			func(s string) bool { again, err := f.ParseNanoseconds(s); return err == nil && again == n }},
	}
}

func periodWrites(f *datetime.PeriodFormat, name string, months int32) []aWrite {
	p := datetime.NewPeriod(months)
	return []aWrite{
		{fmt.Sprintf("%s Append %d", name, months),
			func(dst []byte) ([]byte, error) { return f.Append(dst, p) },
			func() bool { return f.Writable(p) },
			func(s string) bool { again, err := f.Parse(s); return err == nil && again == p }},
		{fmt.Sprintf("%s AppendMonths %d", name, months),
			func(dst []byte) ([]byte, error) { return f.AppendMonths(dst, months) },
			func() bool { return f.WritableMonths(months) },
			func(s string) bool { again, err := f.ParseMonths(s); return err == nil && again == months }},
	}
}

func epochWrites(f *datetime.EpochSecondsFormat, name string, n int64) []aWrite {
	return []aWrite{{fmt.Sprintf("%s AppendSeconds %d", name, n),
		func(dst []byte) ([]byte, error) { return f.AppendSeconds(dst, n) },
		func() bool { return f.WritableSeconds(n) },
		func(s string) bool { again, err := f.ParseSeconds(s); return err == nil && again == n }}}
}

func epochTimeWrites(f *datetime.EpochSecondsFormat, name string, v time.Time) []aWrite {
	return []aWrite{{fmt.Sprintf("%s Append %v", name, fieldsOfTime(v)),
		func(dst []byte) ([]byte, error) { return f.Append(dst, v) },
		func() bool { return f.Writable(v) },
		func(s string) bool {
			again, err := f.Parse(s)
			return err == nil && again.Equal(v) && again.Location() == datetime.UnknownOffset()
		}}}
}

// stringWrite is the write of a text as given, which appends the text exactly or refuses.
func stringWrite(name, text string, appendString func([]byte, string) ([]byte, error),
	writable func(string) bool) aWrite {
	return aWrite{fmt.Sprintf("%s AppendString %q", name, truncated(text)),
		func(dst []byte) ([]byte, error) { return appendString(dst, text) },
		func() bool { return writable(text) },
		func(s string) bool { return s == text }}
}

func truncated(s string) string {
	if len(s) > 24 {
		return s[:24] + "..."
	}
	return s
}

func aDate(t *testing.T, year int64, month, day int) datetime.Date {
	t.Helper()
	d, err := datetime.NewDate(year, month, day)
	must(t, err)
	return d
}

func aTime(t *testing.T, hour, minute, second, nanosecond, offset int, unknown bool) datetime.OffsetTime {
	t.Helper()
	v, err := datetime.NewOffsetTime(hour, minute, second, nanosecond, offset, unknown)
	must(t, err)
	return v
}

// The formats asked: each standard one, and one of options that narrow it and change its spelling.
type askedFormats struct {
	date     map[string]*datetime.DateFormat
	time     map[string]*datetime.TimeFormat
	dateTime map[string]*datetime.DateTimeFormat
	duration map[string]*datetime.DurationFormat
	period   map[string]*datetime.PeriodFormat
	count    map[string]*datetime.EpochSecondsFormat
}

func formatsToAsk(t *testing.T) askedFormats {
	t.Helper()
	lo, hi := aDate(t, 2000, 1, 1), aDate(t, 2030, 12, 31)
	date, err := datetime.NewDateFormat(datetime.DateOptions{Min: &lo, Max: &hi})
	must(t, err)
	tlo, thi := aTime(t, 6, 0, 0, 0, 0, false), aTime(t, 18, 0, 0, 0, 0, false)
	tm, err := datetime.NewTimeFormat(datetime.OffsetTimeOptions{ZReading: datetime.ZReadingRFC3339,
		FractionDigits: new(int64(3)), Min: &tlo, ExclusiveMax: &thi})
	must(t, err)
	dlo, dhi := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	dt, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339,
		FractionDigits: new(int64(0)), ExclusiveMin: &dlo, Max: &dhi})
	must(t, err)
	ulo, uhi, ustep := -time.Hour, 100*time.Hour, time.Millisecond
	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(4)),
		MaxLength: new(int64(10)), FractionDigits: new(int64(3)), Min: &ulo, Max: &uhi, MultipleOf: &ustep})
	must(t, err)
	plo, phi, pstep := datetime.NewPeriod(-120), datetime.NewPeriod(1200), datetime.NewPeriod(3)
	pe, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: new(int64(3)),
		MaxLength: new(int64(5)), Min: &plo, Max: &phi, MultipleOf: &pstep})
	must(t, err)
	co, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{AllowLeadingZeros: true,
		MinLength: new(int64(2)), MaxLength: new(int64(12)), MaxDigits: new(int64(10)),
		Min: new(int64(-999999999999999)), ExclusiveMax: new(int64(999999999999))})
	must(t, err)
	return askedFormats{
		date:     map[string]*datetime.DateFormat{"StandardDate": datetime.StandardDate, "a date format of bounds": date},
		time:     map[string]*datetime.TimeFormat{"StandardTime": datetime.StandardTime, "a time format of options": tm},
		dateTime: map[string]*datetime.DateTimeFormat{"StandardDateTime": datetime.StandardDateTime, "a date-time format of options": dt},
		duration: map[string]*datetime.DurationFormat{"StandardDuration": datetime.StandardDuration, "a duration format of options": du},
		period:   map[string]*datetime.PeriodFormat{"StandardPeriod": datetime.StandardPeriod, "a period format of options": pe},
		count: map[string]*datetime.EpochSecondsFormat{"StandardEpochSeconds": datetime.StandardEpochSeconds,
			"a count format of options": co},
	}
}

// texts that no format reads, and some that one does, for the writes of a text.
var untrustedTexts = []string{"", "\xff", "\xed\xa0\x80", "\xe2\x82", "\U0001F600", "2026-01-01\x00", "2026-01-01",
	"10:00:00Z", "2026-01-01T10:00:00Z", "PT1H", "P1Y", "P1Y\xff", "2026-01-01T10:00:00\xffZ",
	strings.Repeat("9", 1<<16), "P" + strings.Repeat("0", 600) + "1Y", "PT" + strings.Repeat("\U0001F600", 100) + "1S"}

// Every write and every check of the five formats, of values no read gives, of the extremes of each
// host type and of fields that make no value, neither panics nor writes where its check says it
// does not; a refused write leaves dst as it was given and writes nothing past its length; what is
// written reads back as the value written.
func TestAWriteOfAnyValueNeverPanics(t *testing.T) {
	fs := formatsToAsk(t)
	var writes []aWrite
	dates := []datetime.Date{{}, aDate(t, 9999, 12, 31), aDate(t, 10000, 1, 1), aDate(t, -1, 12, 31),
		aDate(t, -292277022399, 1, 1), aDate(t, 292277024626, 12, 31), aDate(t, 2024, 2, 29)}
	type ymd struct {
		y    int64
		m, d int
	}
	dateParts := []ymd{{math.MinInt64, math.MinInt, math.MinInt}, {math.MaxInt64, math.MaxInt, math.MaxInt},
		{2026, 0, 1}, {2026, 13, 1}, {2026, 2, 29}, {2024, 2, 29}, {10000, 1, 1}, {-1, 12, 31}, {0, 1, 1},
		{2026, 1, -1}, {2026, 1, 0}, {9999, 12, 31}}
	times := []datetime.OffsetTime{{}, aTime(t, 23, 59, 59, 999999999, 1439, false),
		aTime(t, 0, 0, 0, 0, -1439, false), aTime(t, 12, 0, 0, 0, 0, true), aTime(t, 12, 0, 0, 0, 0, false),
		aTime(t, 12, 0, 0, 1, 0, false)}
	timeParts := []clockFields{{math.MinInt, math.MinInt, math.MinInt, math.MinInt, math.MinInt, true},
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt, false}, {24, 0, 0, 0, 0, false},
		{0, 60, 0, 0, 0, false}, {0, 0, 60, 0, 0, false}, {0, 0, 0, 1e9, 0, false}, {0, 0, 0, -1, 0, false},
		{0, 0, 0, 0, 1440, false}, {0, 0, 0, 0, -1440, false}, {0, 0, 0, 0, 60, true},
		{23, 59, 59, 999999999, 1439, false}, {0, 0, 0, 0, 0, true}, {10, 0, 0, 0, 0, false}}
	instants := []time.Time{{}, time.Unix(math.MaxInt64, 0), time.Unix(math.MinInt64, 0), time.Unix(0, math.MinInt64),
		time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(-1, 12, 31, 23, 59, 59, 0, datetime.UnknownOffset()),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 86400)),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", -86400)),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 59)),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", math.MaxInt32)),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", math.MinInt32)),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("GMT", 0)), time.Now(),
		time.Date(9999, 12, 31, 23, 59, 59, 999999999, datetime.UnknownOffset()),
		time.Date(0, 1, 1, 0, 0, 0, 0, time.FixedZone("", 3600)),
		time.Date(2050, 6, 1, 12, 0, 0, 0, time.FixedZone("", 86340))}
	dateTimeParts := []dateTimeFields{
		{math.MinInt64, math.MinInt, math.MinInt, math.MinInt, math.MinInt, math.MinInt, math.MinInt, math.MinInt, true},
		{math.MaxInt64, math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt, false},
		{10000, 1, 1, 0, 0, 0, 0, 0, false}, {-1, 12, 31, 23, 59, 59, 0, 0, false}, {2026, 2, 29, 0, 0, 0, 0, 0, false},
		{2026, 1, 1, 24, 0, 0, 0, 0, false}, {2026, 1, 1, 0, 0, 0, 0, 1440, false}, {2026, 1, 1, 0, 0, 0, 0, 60, true},
		{2026, 1, 1, 0, 0, 0, 0, 1439, false}, {0, 1, 1, 0, 0, 0, 0, 60, false}, {2050, 1, 1, 0, 0, 0, 0, 0, true}}
	nanos := []int64{0, 1, -1, math.MinInt64, math.MinInt64 + 1, math.MaxInt64, 1e18, int64(time.Hour), -int64(time.Hour)}
	months := []int32{0, 1, -1, math.MinInt32, math.MaxInt32, 3, 1200, -120}
	for name, f := range fs.date {
		for _, d := range dates {
			writes = append(writes, dateWrites(f, name, d)...)
		}
		for _, p := range dateParts {
			writes = append(writes, dateFieldWrites(f, name, p.y, p.m, p.d)...)
		}
		for _, s := range untrustedTexts {
			writes = append(writes, stringWrite(name, s, f.AppendString, f.WritableString))
		}
	}
	for name, f := range fs.time {
		for _, v := range times {
			writes = append(writes, timeWrites(f, name, v)...)
		}
		for _, p := range timeParts {
			writes = append(writes, timeFieldWrites(f, name, p.hour, p.minute, p.second, p.nanosecond, p.offsetMinutes,
				p.unknown)...)
		}
		for _, s := range untrustedTexts {
			writes = append(writes, stringWrite(name, s, f.AppendString, f.WritableString))
		}
	}
	for name, f := range fs.dateTime {
		for _, v := range instants {
			writes = append(writes, dateTimeWrites(f, name, v)...)
		}
		for _, p := range dateTimeParts {
			writes = append(writes, dateTimeFieldWrites(f, name, p)...)
		}
		for _, s := range untrustedTexts {
			writes = append(writes, stringWrite(name, s, f.AppendString, f.WritableString))
		}
	}
	for name, f := range fs.duration {
		for _, n := range nanos {
			writes = append(writes, durationWrites(f, name, n)...)
		}
		for _, s := range untrustedTexts {
			writes = append(writes, stringWrite(name, s, f.AppendString, f.WritableString))
		}
	}
	for name, f := range fs.period {
		for _, m := range months {
			writes = append(writes, periodWrites(f, name, m)...)
		}
		for _, s := range untrustedTexts {
			writes = append(writes, stringWrite(name, s, f.AppendString, f.WritableString))
		}
	}
	counts := []int64{0, -1, 7, math.MinInt64, math.MaxInt64, -62167219200, -62167219201, 253402300799,
		253402300800, 999999999999, -999999999999999, -1000000000000000, 1e15}
	for name, f := range fs.count {
		for _, n := range counts {
			writes = append(writes, epochWrites(f, name, n)...)
		}
		for _, v := range instants {
			writes = append(writes, epochTimeWrites(f, name, v)...)
		}
		for _, v := range []time.Time{time.Unix(5, 1), time.Unix(-5, 999999999), time.Unix(0, 0).In(time.UTC)} {
			writes = append(writes, epochTimeWrites(f, name, v)...)
		}
		for _, s := range append(untrustedTexts, "-0", "007", "-", "+1", "1.5", "0000000000000001") {
			writes = append(writes, stringWrite(name, s, f.AppendString, f.WritableString))
		}
	}
	wrote, refused := 0, 0
	for _, w := range writes {
		if askWrite(t, w) {
			wrote++
		} else {
			refused++
		}
	}
	if wrote == 0 || refused == 0 {
		t.Errorf("%d written and %d refused: the values do not reach both answers", wrote, refused)
	}
}

// Of generated values, every write and its check answer alike, and what is written reads back: the
// check of a write is asked of values on both sides of every judgement, and not only of a list.
func TestAWriteCheckAgreesOverGeneratedValues(t *testing.T) {
	fs := formatsToAsk(t)
	r := rand.New(rand.NewPCG(20261229, 1))
	near := func(n int) int { return r.IntN(2*n+3) - n - 1 }
	wrote, refused := 0, 0
	ask := func(ws []aWrite) {
		for _, w := range ws {
			if askWrite(t, w) {
				wrote++
			} else {
				refused++
			}
		}
	}
	for range 4000 {
		year := int64(near(12000))
		month, day := r.IntN(15)-1, r.IntN(34)-1
		hour, minute, second, nanosecond := r.IntN(26)-1, r.IntN(62)-1, r.IntN(62)-1, r.IntN(1e9+2)-1
		if r.IntN(2) == 0 {
			nanosecond = r.IntN(1000) * 1e6
		}
		offset := near(1441)
		unknown := offset == 0 && r.IntN(2) == 0
		seconds := r.Int64N(2*400000000000) - 400000000000
		zone := time.FixedZone("", near(90000))
		if r.IntN(3) == 0 {
			zone = time.FixedZone("", near(1440)*60)
		}
		instant := time.Unix(seconds, int64(nanosecond)).In(zone)
		if r.IntN(5) == 0 {
			instant = instant.In(datetime.UnknownOffset())
		}
		n := r.Int64()
		if r.IntN(2) == 0 {
			n = r.Int64N(2*int64(200*time.Hour)) - int64(200*time.Hour)
		}
		if r.IntN(3) == 0 {
			n = n / int64(time.Millisecond) * int64(time.Millisecond)
		}
		m := int32(r.Uint32())
		if r.IntN(2) == 0 {
			m = int32(near(2000))
		}
		for name, f := range fs.date {
			if d, err := datetime.NewDate(year, month, day); err == nil {
				ask(dateWrites(f, name, d))
			}
			ask(dateFieldWrites(f, name, year, month, day))
		}
		for name, f := range fs.time {
			if v, err := datetime.NewOffsetTime(hour, minute, second, nanosecond, offset, unknown); err == nil {
				ask(timeWrites(f, name, v))
			}
			ask(timeFieldWrites(f, name, hour, minute, second, nanosecond, offset, unknown))
		}
		for name, f := range fs.dateTime {
			ask(dateTimeWrites(f, name, instant))
			ask(dateTimeFieldWrites(f, name, dateTimeFields{year, month, day, hour, minute, second, nanosecond, offset,
				unknown}))
		}
		for name, f := range fs.duration {
			ask(durationWrites(f, name, n))
		}
		for name, f := range fs.period {
			ask(periodWrites(f, name, m))
		}
		count := seconds
		if r.IntN(3) == 0 {
			count = r.Int64()
		}
		for name, f := range fs.count {
			ask(epochWrites(f, name, count))
			ask(epochTimeWrites(f, name, instant))
		}
		if t.Failed() {
			return
		}
	}
	if wrote < 1000 || refused < 1000 {
		t.Errorf("%d written and %d refused: the values do not reach both answers often", wrote, refused)
	}
}

// A check of a write makes no error and allocates nothing, of a value it admits and of one it
// refuses, of a value, its parts and a text.
func TestAWriteCheckAllocatesNothing(t *testing.T) {
	fs := formatsToAsk(t)
	at := time.Date(2026, 5, 17, 10, 30, 0, 0, time.FixedZone("", 19800))
	far := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	checks := map[string]func(){}
	for name, f := range fs.date {
		for i, d := range []datetime.Date{aDate(t, 2026, 5, 17), aDate(t, 10000, 1, 1)} {
			checks[fmt.Sprintf("%s Writable %d", name, i)] = func() { sinkValid = f.Writable(d) }
		}
		checks[name+" WritableFields"] = func() { sinkValid = f.WritableFields(2026, 2, 30) }
		checks[name+" WritableString"] = func() { sinkValid = f.WritableString("2026-02-30") }
	}
	for name, f := range fs.time {
		v := aTime(t, 10, 0, 0, 123456789, 0, true)
		checks[name+" Writable"] = func() { sinkValid = f.Writable(v) }
		checks[name+" WritableFields"] = func() { sinkValid = f.WritableFields(10, 0, 0, 1, 0, false) }
		checks[name+" WritableFields of no time"] = func() { sinkValid = f.WritableFields(24, 0, 0, 0, 0, false) }
		checks[name+" WritableString"] = func() { sinkValid = f.WritableString("10:00:00.5Z") }
	}
	for name, f := range fs.dateTime {
		checks[name+" Writable"] = func() { sinkValid = f.Writable(at) }
		checks[name+" Writable far"] = func() { sinkValid = f.Writable(far) }
		checks[name+" WritableFields"] = func() { sinkValid = f.WritableFields(2026, 1, 1, 0, 0, 0, 5, 330, false) }
		checks[name+" WritableFields of no date"] = func() {
			sinkValid = f.WritableFields(2026, 2, 30, 0, 0, 0, 0, 0, false)
		}
		checks[name+" WritableFields of no time"] = func() {
			sinkValid = f.WritableFields(2026, 1, 1, 0, 0, 0, 0, 60, true)
		}
		checks[name+" WritableString"] = func() { sinkValid = f.WritableString("2026-01-01T00:00:00.5+05:30") }
	}
	for name, f := range fs.duration {
		checks[name+" Writable"] = func() { sinkValid = f.Writable(26*time.Hour + 1) }
		checks[name+" WritableNanoseconds"] = func() { sinkValid = f.WritableNanoseconds(math.MinInt64) }
		checks[name+" WritableNanoseconds short"] = func() { sinkValid = f.WritableNanoseconds(1) }
		checks[name+" WritableString"] = func() { sinkValid = f.WritableString("PT" + "1H") }
		checks[name+" WritableString long"] = func() { sinkValid = f.WritableString(longDuration) }
	}
	for name, f := range fs.period {
		checks[name+" Writable"] = func() { sinkValid = f.Writable(datetime.NewPeriod(7)) }
		checks[name+" WritableMonths"] = func() { sinkValid = f.WritableMonths(math.MinInt32) }
		checks[name+" WritableString"] = func() { sinkValid = f.WritableString("P1Y\xff") }
	}
	for name, f := range fs.count {
		checks[name+" WritableSeconds"] = func() { sinkValid = f.WritableSeconds(1779013800) }
		checks[name+" WritableSeconds past"] = func() { sinkValid = f.WritableSeconds(math.MinInt64) }
		checks[name+" Writable"] = func() { sinkValid = f.Writable(at) }
		checks[name+" Writable of a fraction"] = func() { sinkValid = f.Writable(time.Unix(1, 5)) }
		checks[name+" WritableString"] = func() { sinkValid = f.WritableString("0000000000000001") }
	}
	for name, check := range checks {
		if got := allocs(check); got != 0 {
			t.Errorf("%s allocates %v times", name, got)
		}
	}
}

var longDuration = "PT" + strings.Repeat("\U0001F600", 300) + "1S"

// A refusal's index counts the octets of the whole text given, from its start, where the range
// read is after a character beyond U+FFFF and an octet that is no UTF-8, and before others: of a
// range of a string and of octets, of each read that answers a refusal.
func TestAnIndexCountsTheOctetsOfTheWholeText(t *testing.T) {
	const before, after = "\U0001F600\xff", "\xff\u00e9"
	for _, tc := range []struct {
		text   string
		reason datetime.Reason
		index  int
		reads  func(s string, from, to int) []error
	}{
		{"2026-13-01", datetime.ReasonMonth, 5, func(s string, from, to int) []error {
			f := datetime.StandardDate
			_, e1 := f.ParseRange(s, from, to)
			_, e2 := f.ParseBytes([]byte(s), from, to)
			_, e3 := f.ParseStringRange(s, from, to)
			_, e4 := f.ParseStringBytes([]byte(s), from, to)
			_, e5 := datetime.ParseDateValueRange(f, s, from, to, dateFieldsOf)
			_, e6 := datetime.ParseDateValueBytes(f, []byte(s), from, to, dateFieldsOf)
			return []error{e1, e2, e3, e4, e5, e6}
		}},
		{"10:61:00Z", datetime.ReasonMinute, 3, func(s string, from, to int) []error {
			f := datetime.StandardTime
			_, e1 := f.ParseRange(s, from, to)
			_, e2 := f.ParseBytes([]byte(s), from, to)
			_, e3 := f.ParseStringRange(s, from, to)
			_, e4 := f.ParseStringBytes([]byte(s), from, to)
			_, e5 := datetime.ParseTimeValueRange(f, s, from, to, timeFieldsOf)
			_, e6 := datetime.ParseTimeValueBytes(f, []byte(s), from, to, timeFieldsOf)
			return []error{e1, e2, e3, e4, e5, e6}
		}},
		{"2026-01-01T10:00:00Zx", datetime.ReasonTrailing, 20, func(s string, from, to int) []error {
			f := datetime.StandardDateTime
			_, e1 := f.ParseRange(s, from, to)
			_, e2 := f.ParseBytes([]byte(s), from, to)
			_, e3 := f.ParseStringRange(s, from, to)
			_, e4 := f.ParseStringBytes([]byte(s), from, to)
			_, e5 := datetime.ParseDateTimeValueRange(f, s, from, to, dateTimeFieldsOf)
			_, e6 := datetime.ParseDateTimeValueBytes(f, []byte(s), from, to, dateTimeFieldsOf)
			return []error{e1, e2, e3, e4, e5, e6}
		}},
		{"PT1H1H", datetime.ReasonOrder, 5, func(s string, from, to int) []error {
			f := datetime.StandardDuration
			_, e1 := f.ParseRange(s, from, to)
			_, e2 := f.ParseBytes([]byte(s), from, to)
			_, e3 := f.ParseStringRange(s, from, to)
			_, e4 := f.ParseStringBytes([]byte(s), from, to)
			_, e5 := f.ParseNanosecondsRange(s, from, to)
			_, e6 := f.ParseNanosecondsBytes([]byte(s), from, to)
			_, e7 := datetime.ParseDurationValueRange(f, s, from, to, durationValue)
			_, e8 := datetime.ParseDurationValueBytes(f, []byte(s), from, to, durationValue)
			return []error{e1, e2, e3, e4, e5, e6, e7, e8}
		}},
		{"P1Y2Y", datetime.ReasonOrder, 4, func(s string, from, to int) []error {
			f := datetime.StandardPeriod
			_, e1 := f.ParseRange(s, from, to)
			_, e2 := f.ParseBytes([]byte(s), from, to)
			_, e3 := f.ParseStringRange(s, from, to)
			_, e4 := f.ParseStringBytes([]byte(s), from, to)
			_, e5 := f.ParseMonthsRange(s, from, to)
			_, e6 := f.ParseMonthsBytes([]byte(s), from, to)
			_, e7 := datetime.ParsePeriodValueRange(f, s, from, to, periodValue)
			_, e8 := datetime.ParsePeriodValueBytes(f, []byte(s), from, to, periodValue)
			return []error{e1, e2, e3, e4, e5, e6, e7, e8}
		}},
		{"-00", datetime.ReasonDigit, 2, func(s string, from, to int) []error {
			f := datetime.StandardEpochSeconds
			_, e1 := f.ParseRange(s, from, to)
			_, e2 := f.ParseBytes([]byte(s), from, to)
			_, e3 := f.ParseStringRange(s, from, to)
			_, e4 := f.ParseStringBytes([]byte(s), from, to)
			_, e5 := f.ParseSecondsRange(s, from, to)
			_, e6 := f.ParseSecondsBytes([]byte(s), from, to)
			_, e7 := datetime.ParseEpochSecondsValueRange(f, s, from, to, func(n int64) int64 { return n })
			_, e8 := datetime.ParseEpochSecondsValueBytes(f, []byte(s), from, to, func(n int64) int64 { return n })
			return []error{e1, e2, e3, e4, e5, e6, e7, e8}
		}},
	} {
		whole := before + tc.text + after
		from, to := len(before), len(before)+len(tc.text)
		for i, err := range tc.reads(whole, from, to) {
			var e *datetime.SyntaxError
			if !errors.As(err, &e) || e.Reason != tc.reason || e.Index != from+tc.index {
				t.Errorf("%q, read %d: %v, want %s at %d", tc.text, i, err, tc.reason, from+tc.index)
			}
		}
	}
}

// A read of octets keeps no reference into the array it was given: the text it answers is the
// caller's octets as they were, whatever the caller does to the array after.
func TestAReadOfOctetsKeepsNoReference(t *testing.T) {
	type stringRead func(b []byte) (string, error)
	for text, read := range map[string]stringRead{
		"2026-01-01": func(b []byte) (string, error) { return datetime.StandardDate.ParseStringBytes(b, 0, len(b)) },
		"10:00:00Z":  func(b []byte) (string, error) { return datetime.StandardTime.ParseStringBytes(b, 0, len(b)) },
		"2026-01-01T10:00:00Z": func(b []byte) (string, error) {
			return datetime.StandardDateTime.ParseStringBytes(b, 0, len(b))
		},
		"PT1H": func(b []byte) (string, error) { return datetime.StandardDuration.ParseStringBytes(b, 0, len(b)) },
		"P1Y":  func(b []byte) (string, error) { return datetime.StandardPeriod.ParseStringBytes(b, 0, len(b)) },
		"-1779013800": func(b []byte) (string, error) {
			return datetime.StandardEpochSeconds.ParseStringBytes(b, 0, len(b))
		},
	} {
		b := []byte(text)
		got, err := read(b)
		must(t, err)
		for i := range b {
			b[i] = 'x'
		}
		if got != text {
			t.Errorf("%q read as text is %q after the array changed", text, got)
		}
	}
}

// One format of each kind is shared by many goroutines, which read, write and check through it at
// once and answer what one goroutine alone answers. go test -race finds a write to what a format
// holds.
func TestAFormatIsSharedByGoroutines(t *testing.T) {
	fs := formatsToAsk(t)
	var calls []func() string
	show := func(v any, err error) string { return fmt.Sprintf("%v %v", v, err) }
	for _, f := range fs.date {
		calls = append(calls,
			func() string { return show(f.Parse("2026-05-17")) },
			func() string { return show(f.ParseRange("x2026-13-01", 1, 11)) },
			func() string { return show(f.ParseBytes([]byte("1999-12-31"), 0, 10)) },
			func() string { b, err := f.Append(nil, aDate(t, 2026, 5, 17)); return show(string(b), err) },
			func() string { return fmt.Sprint(f.Valid("2026-02-29"), f.Writable(aDate(t, 1999, 1, 1))) })
	}
	for _, f := range fs.time {
		calls = append(calls,
			func() string { return show(f.Parse("10:30:00.123Z")) },
			func() string { b, err := f.Append(nil, aTime(t, 12, 0, 0, 5e8, 0, true)); return show(string(b), err) },
			func() string { return fmt.Sprint(f.Valid("05:00:00Z"), f.WritableFields(7, 0, 0, 0, 0, false)) })
	}
	for _, f := range fs.dateTime {
		calls = append(calls,
			func() string { return show(f.Parse("2026-05-17T10:30:00+05:30")) },
			func() string {
				b, err := f.Append(nil, time.Date(2026, 5, 17, 0, 0, 0, 0, datetime.UnknownOffset()))
				return show(string(b), err)
			},
			func() string { return fmt.Sprint(f.ValidBytes([]byte("1969-12-31T23:59:59Z"), 0, 20)) })
	}
	for _, f := range fs.duration {
		calls = append(calls,
			func() string { return show(f.Parse("PT1H30M")) },
			func() string { return show(f.ParseNanoseconds(longDuration)) },
			func() string { b, err := f.Append(nil, 26*time.Hour); return show(string(b), err) },
			func() string { return fmt.Sprint(f.Valid("PT0.0001S"), f.Writable(time.Millisecond)) })
	}
	for _, f := range fs.period {
		calls = append(calls,
			func() string { return show(f.Parse("P1Y6M")) },
			func() string { b, err := f.AppendMonths(nil, 18); return show(string(b), err) },
			func() string { return fmt.Sprint(f.Valid("P3M"), f.WritableString("P1Y")) })
	}
	for _, f := range fs.count {
		calls = append(calls,
			func() string { return show(f.ParseSeconds("-1779013800")) },
			func() string { return show(f.Parse("0000000000000001")) },
			func() string { b, err := f.AppendSeconds(nil, 253402300800); return show(string(b), err) },
			func() string { return fmt.Sprint(f.Valid("007"), f.Writable(time.Unix(1, 1))) })
	}
	want := make([]string, len(calls))
	for i, call := range calls {
		want[i] = call()
	}
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for g := range 8 {
		wg.Go(func() {
			for n := range 300 {
				i := (g*7 + n) % len(calls)
				if got := calls[i](); got != want[i] {
					select {
					case errs <- fmt.Sprintf("call %d: %s, alone %s", i, got, want[i]):
					default:
					}
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

// A writer's reason is judged before the options: a date of year 10000 under a Max, and a
// date-time of year 10000 under a Max and of year -1 under a Min, are refused for YEAR, though each
// text would break that bound, as the hub's writing-options.writer-reason.3 to .5 state.
func TestAWritersReasonComesBeforeTheOptions(t *testing.T) {
	dmax := aDate(t, 2026, 12, 31)
	date, err := datetime.NewDateFormat(datetime.DateOptions{Max: &dmax})
	must(t, err)
	tmax, tmin := time.Date(2026, 12, 31, 23, 59, 59, 0, datetime.UnknownOffset()),
		time.Date(2026, 1, 1, 0, 0, 0, 0, datetime.UnknownOffset())
	late, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{Max: &tmax})
	must(t, err)
	early, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{Min: &tmin})
	must(t, err)
	year := func(err error) bool {
		var te *datetime.TextError
		return errors.As(err, &te) && te.Reason == datetime.TextReasonYear
	}
	_, e1 := date.Append(nil, aDate(t, 10000, 1, 1))
	_, e2 := date.AppendFields(nil, 10000, 1, 1)
	_, e3 := late.Append(nil, time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
	_, e4 := late.AppendFields(nil, 10000, 1, 1, 0, 0, 0, 0, 0, false)
	_, e5 := early.Append(nil, time.Date(-1, 12, 31, 23, 59, 59, 0, time.UTC))
	_, e6 := early.AppendFields(nil, -1, 12, 31, 23, 59, 59, 0, 0, false)
	for i, err := range []error{e1, e2, e3, e4, e5, e6} {
		if !year(err) {
			t.Errorf("write %d: %v, want YEAR", i+1, err)
		}
	}
	// A count with a fraction of a second under a MinLength its text would break and under a
	// MaxDigits it would pass, as epoch-seconds-writing.options.29 and .30 state.
	for _, o := range []datetime.EpochSecondsOptions{{MinLength: new(int64(30))}, {MaxDigits: new(int64(1))}} {
		f, err := datetime.NewEpochSecondsFormat(o)
		must(t, err)
		v := time.Unix(1700000000, 500000000)
		_, err = f.Append(nil, v)
		var te *datetime.TextError
		if !errors.As(err, &te) || te.Reason != datetime.TextReasonFraction || f.Writable(v) {
			t.Errorf("a fraction under %+v: %v, want FRACTION", o, err)
		}
	}
}

// A spelling out of bounds: a text a format reads whose value's own text breaks a length of the
// format is read, its write is refused for that length, and a format of the same options with
// that length lifted, to the ceiling of 512 or left out, writes the value's text and reads it back
// as the value, the refusal holding the code points of the value's text as its count. The cases are
// the hub's of its README's The length of a text.
func TestASpellingOutOfBoundsIsWrittenWhenLifted(t *testing.T) {
	type lengths struct{ least, most *int64 }
	for _, tc := range []struct {
		id, input, written string
		set, lifted        lengths
		broken             datetime.Constraint
		bounds             bool
	}{
		{"choice-length-limit.duration.upper-bound.10", "PT" + strings.Repeat("0", 508) + "5S", "PT5S",
			lengths{new(int64(512)), new(int64(512))}, lengths{nil, new(int64(512))}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.duration.set.7", "PT0000000005S", "PT5S", lengths{new(int64(13)), new(int64(13))},
			lengths{nil, new(int64(13))}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.duration.set.20", "PT0000000005S", "PT5S", lengths{new(int64(13)), nil},
			lengths{nil, nil}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.duration.set.25", "PT" + strings.Repeat("0", 60) + "5S", "PT5S",
			lengths{new(int64(64)), nil}, lengths{nil, nil}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.duration.shortest.1", "P1D", "PT24H", lengths{nil, new(int64(3))},
			lengths{nil, new(int64(512))}, datetime.ConstraintMaxLength, false},
		{"choice-length-limit.duration.first.2", "PT00005S", "PT5S", lengths{new(int64(8)), new(int64(8))},
			lengths{nil, new(int64(8))}, datetime.ConstraintMinLength, true},
		{"choice-length-limit.period.upper-bound.10", "P" + strings.Repeat("0", 509) + "5M", "P5M",
			lengths{new(int64(512)), new(int64(512))}, lengths{nil, new(int64(512))}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.period.set.7", "P00000000005M", "P5M", lengths{new(int64(13)), new(int64(13))},
			lengths{nil, new(int64(13))}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.period.set.20", "P00000000005M", "P5M", lengths{new(int64(13)), nil},
			lengths{nil, nil}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.period.set.25", "P" + strings.Repeat("0", 61) + "5M", "P5M",
			lengths{new(int64(64)), nil}, lengths{nil, nil}, datetime.ConstraintMinLength, false},
		{"choice-length-limit.period.first.2", "P000005M", "P5M", lengths{new(int64(8)), new(int64(8))},
			lengths{nil, new(int64(8))}, datetime.ConstraintMinLength, true},
		{"epoch-seconds-length.upper.10", strings.Repeat("0", 511) + "7", "7",
			lengths{new(int64(512)), new(int64(512))}, lengths{nil, new(int64(512))}, datetime.ConstraintMinLength, false},
		{"epoch-seconds-length.least.2", strings.Repeat("0", 63) + "7", "7", lengths{new(int64(64)), nil},
			lengths{nil, nil}, datetime.ConstraintMinLength, false},
		{"epoch-seconds-length.set.19", "007", "7", lengths{new(int64(3)), nil}, lengths{nil, nil},
			datetime.ConstraintMinLength, false},
	} {
		lengthRefused := func(err error) bool {
			var ce *datetime.ConstraintError
			return errors.As(err, &ce) && ce.Constraint == tc.broken && ce.Count == int64(len(tc.written))
		}
		if strings.HasPrefix(tc.id, "choice-length-limit.duration") {
			step, most := 5*time.Second, 5*time.Second
			options := func(l lengths) datetime.DurationOptions {
				o := datetime.DurationOptions{MinLength: l.least, MaxLength: l.most}
				if tc.bounds {
					o.Max, o.MultipleOf = &most, &step
				}
				return o
			}
			f, err := datetime.NewDurationFormat(options(tc.set))
			must(t, err)
			g, err := datetime.NewDurationFormat(options(tc.lifted))
			must(t, err)
			v, err := f.Parse(tc.input)
			if err != nil {
				t.Errorf("%s: the read is refused: %v", tc.id, err)
				continue
			}
			if _, err := f.Append(nil, v); !lengthRefused(err) || f.Writable(v) {
				t.Errorf("%s: the write under the case's options: %v, want %s", tc.id, err, tc.broken)
			}
			b, err := g.Append(nil, v)
			again, err2 := g.Parse(string(b))
			if err != nil || string(b) != tc.written || err2 != nil || again != v {
				t.Errorf("%s: the lifted format writes %q, %v, and reads it back as %v, %v", tc.id, b, err, again, err2)
			}
			continue
		}
		step, most := datetime.NewPeriod(5), datetime.NewPeriod(5)
		options := func(l lengths) datetime.PeriodOptions {
			o := datetime.PeriodOptions{MinLength: l.least, MaxLength: l.most}
			if tc.bounds {
				o.Max, o.MultipleOf = &most, &step
			}
			return o
		}
		if strings.HasPrefix(tc.id, "epoch-seconds") {
			options := func(l lengths) datetime.EpochSecondsOptions {
				return datetime.EpochSecondsOptions{AllowLeadingZeros: true, MinLength: l.least, MaxLength: l.most}
			}
			f, err := datetime.NewEpochSecondsFormat(options(tc.set))
			must(t, err)
			g, err := datetime.NewEpochSecondsFormat(options(tc.lifted))
			must(t, err)
			v, err := f.ParseSeconds(tc.input)
			if err != nil {
				t.Errorf("%s: the read is refused: %v", tc.id, err)
				continue
			}
			_, e1 := f.AppendSeconds(nil, v)
			_, e2 := f.Append(nil, time.Unix(v, 0))
			if !lengthRefused(e1) || !lengthRefused(e2) || f.WritableSeconds(v) {
				t.Errorf("%s: the write under the case's options: %v, %v, want %s", tc.id, e1, e2, tc.broken)
			}
			b, err := g.AppendSeconds(nil, v)
			again, err2 := g.ParseSeconds(string(b))
			if err != nil || string(b) != tc.written || err2 != nil || again != v {
				t.Errorf("%s: the lifted format writes %q, %v, and reads it back as %v, %v", tc.id, b, err, again, err2)
			}
			continue
		}
		f, err := datetime.NewPeriodFormat(options(tc.set))
		must(t, err)
		g, err := datetime.NewPeriodFormat(options(tc.lifted))
		must(t, err)
		v, err := f.Parse(tc.input)
		if err != nil {
			t.Errorf("%s: the read is refused: %v", tc.id, err)
			continue
		}
		if _, err := f.Append(nil, v); !lengthRefused(err) || f.Writable(v) {
			t.Errorf("%s: the write under the case's options: %v, want %s", tc.id, err, tc.broken)
		}
		b, err := g.Append(nil, v)
		again, err2 := g.Parse(string(b))
		if err != nil || string(b) != tc.written || err2 != nil || again != v {
			t.Errorf("%s: the lifted format writes %q, %v, and reads it back as %v, %v", tc.id, b, err, again, err2)
		}
	}
}
