package datetime_test

import (
	"encoding"
	"errors"
	"go/ast"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// What the signatures are, which compile or do not.
var (
	_ func(datetime.DateOptions) (*datetime.DateFormat, error)                 = datetime.NewDateFormat
	_ func(datetime.OffsetTimeOptions) (*datetime.TimeFormat, error)           = datetime.NewTimeFormat
	_ func(datetime.DateTimeOptions) (*datetime.DateTimeFormat, error)         = datetime.NewDateTimeFormat
	_ func(datetime.DurationOptions) (*datetime.DurationFormat, error)         = datetime.NewDurationFormat
	_ func(datetime.PeriodOptions) (*datetime.PeriodFormat, error)             = datetime.NewPeriodFormat
	_ func(datetime.EpochSecondsOptions) (*datetime.EpochSecondsFormat, error) = datetime.NewEpochSecondsFormat

	_ *datetime.DateFormat         = datetime.StandardDate
	_ *datetime.TimeFormat         = datetime.StandardTime
	_ *datetime.DateTimeFormat     = datetime.StandardDateTime
	_ *datetime.DurationFormat     = datetime.StandardDuration
	_ *datetime.PeriodFormat       = datetime.StandardPeriod
	_ *datetime.EpochSecondsFormat = datetime.StandardEpochSeconds

	_ func(*datetime.DateFormat, string) (datetime.Date, error)                         = (*datetime.DateFormat).Parse
	_ func(*datetime.DateFormat, string, int, int) (datetime.Date, error)               = (*datetime.DateFormat).ParseRange
	_ func(*datetime.DateFormat, []byte, int, int) (datetime.Date, error)               = (*datetime.DateFormat).ParseBytes
	_ func(*datetime.DateFormat, string) (datetime.Date, bool)                          = (*datetime.DateFormat).TryParse
	_ func(*datetime.DateFormat, string) (string, error)                                = (*datetime.DateFormat).ParseString
	_ func(*datetime.DateFormat, []byte, datetime.Date) ([]byte, error)                 = (*datetime.DateFormat).Append
	_ func(*datetime.DateFormat, []byte, int64, int, int) ([]byte, error)               = (*datetime.DateFormat).AppendFields
	_ func(*datetime.DateFormat, []byte, string) ([]byte, error)                        = (*datetime.DateFormat).AppendString
	_ func(*datetime.DateFormat, datetime.Date) bool                                    = (*datetime.DateFormat).Writable
	_ func(*datetime.DateFormat) (datetime.Date, bool)                                  = (*datetime.DateFormat).Min
	_ func(*datetime.TimeFormat) datetime.ZReading                                      = (*datetime.TimeFormat).ZReading
	_ func(*datetime.TimeFormat) (int64, bool)                                          = (*datetime.TimeFormat).FractionDigits
	_ func(*datetime.DateTimeFormat, []byte, time.Time) ([]byte, error)                 = (*datetime.DateTimeFormat).Append
	_ func(*datetime.DurationFormat, []byte, int64) ([]byte, error)                     = (*datetime.DurationFormat).AppendNanoseconds
	_ func(*datetime.DurationFormat, string) (int64, error)                             = (*datetime.DurationFormat).ParseNanoseconds
	_ func(*datetime.DurationFormat) int64                                              = (*datetime.DurationFormat).MaxLength
	_ func(*datetime.DurationFormat) (time.Duration, bool)                              = (*datetime.DurationFormat).MultipleOf
	_ func(*datetime.PeriodFormat, []byte, int32) ([]byte, error)                       = (*datetime.PeriodFormat).AppendMonths
	_ func(*datetime.PeriodFormat, string) (int32, error)                               = (*datetime.PeriodFormat).ParseMonths
	_ func(*datetime.EpochSecondsFormat, string) (time.Time, error)                     = (*datetime.EpochSecondsFormat).Parse
	_ func(*datetime.EpochSecondsFormat, string) (int64, error)                         = (*datetime.EpochSecondsFormat).ParseSeconds
	_ func(*datetime.EpochSecondsFormat, []byte, time.Time) ([]byte, error)             = (*datetime.EpochSecondsFormat).Append
	_ func(*datetime.EpochSecondsFormat, []byte, int64) ([]byte, error)                 = (*datetime.EpochSecondsFormat).AppendSeconds
	_ func(*datetime.EpochSecondsFormat) (int64, bool)                                  = (*datetime.EpochSecondsFormat).MaxDigits
	_ func(*datetime.EpochSecondsFormat) bool                                           = (*datetime.EpochSecondsFormat).AllowLeadingZeros
	_ func(*datetime.EpochSecondsFormat, string, func(int64) string) (string, error)    = datetime.ParseEpochSecondsValue[string]
	_ func(*datetime.DateFormat, string, func(int64, int, int) string) (string, error)  = datetime.ParseDateValue[string]
	_ func(*datetime.DurationFormat, []byte, int, int, func(int64) int64) (int64, bool) = datetime.TryParseDurationValueBytes[int64]

	_ func(time.Time) datetime.Date                                    = datetime.DateOf
	_ func(int64, int, int) (datetime.Date, error)                     = datetime.NewDate
	_ func(int, int, int, int, int, bool) (datetime.OffsetTime, error) = datetime.NewOffsetTime
	_ func(int32) datetime.Period                                      = datetime.NewPeriod
	_ func() *time.Location                                            = datetime.UnknownOffset

	_ encoding.TextMarshaler   = datetime.Date{}
	_ encoding.TextMarshaler   = datetime.OffsetTime{}
	_ encoding.TextMarshaler   = datetime.Period{}
	_ encoding.TextUnmarshaler = (*datetime.Date)(nil)
	_ encoding.TextUnmarshaler = (*datetime.OffsetTime)(nil)
	_ encoding.TextUnmarshaler = (*datetime.Period)(nil)

	_ datetime.DateReadRefusal          = dateRecorder{}
	_ datetime.DateWriteRefusal         = dateWriter{}
	_ datetime.DurationReadRefusal      = durationRecorder{}
	_ datetime.DurationWriteRefusal     = durationWriter{}
	_ datetime.TimeReadRefusal          = timeRecorder{}
	_ datetime.TimeWriteRefusal         = timeWriter{}
	_ datetime.DateTimeReadRefusal      = dateTimeRecorder{}
	_ datetime.DateTimeWriteRefusal     = dateTimeWriter{}
	_ datetime.PeriodReadRefusal        = periodRecorder{}
	_ datetime.PeriodWriteRefusal       = periodWriter{}
	_ datetime.EpochSecondsReadRefusal  = epochRecorder{}
	_ datetime.EpochSecondsWriteRefusal = epochWriter{}
)

// A call is what a caller's refusal was handed, in the order of its arguments.
type call struct {
	method     string
	text       string
	from, to   int
	reason     string // A Reason, a Limit or a TextReason.
	constraint datetime.Constraint
	figures    []int64 // A count, a bound or a limit's figure.
	index      int
	bound      any
	format     any
}

// refused is the error each recorder answers, which holds the call.
type refused struct{ call }

func (r *refused) Error() string { return "refused by " + r.method }

func refusedWith(c call) error { return &refused{c} }

// dateRecorder is a date's refusals; the others are of the other formats. Each answers an error
// that holds what it was handed.
type dateRecorder struct{}

func (dateRecorder) Syntax(text string, from, to int, f *datetime.DateFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, from: from, to: to, reason: string(reason), index: index, format: f})
}

func (dateRecorder) Bound(text string, from, to int, f *datetime.DateFormat, c datetime.Constraint, bound datetime.Date) error {
	return refusedWith(call{method: "Bound", text: text, from: from, to: to, constraint: c, bound: bound, format: f})
}

// A refusal of writes takes no range, so a type of its own holds it.
type dateWriter struct{}

func (dateWriter) Syntax(text string, f *datetime.DateFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, reason: string(reason), index: index, format: f})
}

func (dateWriter) Bound(text string, f *datetime.DateFormat, c datetime.Constraint, bound datetime.Date) error {
	return refusedWith(call{method: "Bound", text: text, constraint: c, bound: bound, format: f})
}

func (dateWriter) Unwritable(f *datetime.DateFormat, reason datetime.TextReason) error {
	return refusedWith(call{method: "Unwritable", reason: string(reason), format: f})
}

type timeRecorder struct{}

func (timeRecorder) Syntax(text string, from, to int, f *datetime.TimeFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, from: from, to: to, reason: string(reason), index: index, format: f})
}

func (timeRecorder) Limit(text string, from, to int, f *datetime.TimeFormat, limit datetime.Limit, bound int64,
	index int) error {
	return refusedWith(call{method: "Limit", text: text, from: from, to: to, reason: string(limit), figures: []int64{bound},
		index: index, format: f})
}

func (timeRecorder) FractionDigits(text string, from, to int, f *datetime.TimeFormat, bound int64) error {
	return refusedWith(call{method: "FractionDigits", text: text, from: from, to: to, figures: []int64{bound}, format: f})
}

func (timeRecorder) Bound(text string, from, to int, f *datetime.TimeFormat, c datetime.Constraint,
	bound datetime.OffsetTime) error {
	return refusedWith(call{method: "Bound", text: text, from: from, to: to, constraint: c, bound: bound, format: f})
}

type dateTimeRecorder struct{}

func (dateTimeRecorder) Syntax(text string, from, to int, f *datetime.DateTimeFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, from: from, to: to, reason: string(reason), index: index, format: f})
}

func (dateTimeRecorder) Limit(text string, from, to int, f *datetime.DateTimeFormat, limit datetime.Limit, bound int64,
	index int) error {
	return refusedWith(call{method: "Limit", text: text, from: from, to: to, reason: string(limit), figures: []int64{bound},
		index: index, format: f})
}

func (dateTimeRecorder) FractionDigits(text string, from, to int, f *datetime.DateTimeFormat, bound int64) error {
	return refusedWith(call{method: "FractionDigits", text: text, from: from, to: to, figures: []int64{bound}, format: f})
}

func (dateTimeRecorder) Bound(text string, from, to int, f *datetime.DateTimeFormat, c datetime.Constraint,
	bound time.Time) error {
	return refusedWith(call{method: "Bound", text: text, from: from, to: to, constraint: c, bound: bound, format: f})
}

type durationRecorder struct{}

func (durationRecorder) Syntax(text string, from, to int, f *datetime.DurationFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, from: from, to: to, reason: string(reason), index: index, format: f})
}

func (durationRecorder) Length(text string, from, to int, f *datetime.DurationFormat, c datetime.Constraint, count,
	bound int64) error {
	return refusedWith(call{method: "Length", text: text, from: from, to: to, constraint: c, figures: []int64{count, bound},
		format: f})
}

func (durationRecorder) Limit(text string, from, to int, f *datetime.DurationFormat, limit datetime.Limit, bound int64,
	index int) error {
	return refusedWith(call{method: "Limit", text: text, from: from, to: to, reason: string(limit), figures: []int64{bound},
		index: index, format: f})
}

func (durationRecorder) FractionDigits(text string, from, to int, f *datetime.DurationFormat, bound int64) error {
	return refusedWith(call{method: "FractionDigits", text: text, from: from, to: to, figures: []int64{bound}, format: f})
}

func (durationRecorder) Bound(text string, from, to int, f *datetime.DurationFormat, c datetime.Constraint,
	bound time.Duration) error {
	return refusedWith(call{method: "Bound", text: text, from: from, to: to, constraint: c, bound: bound, format: f})
}

type periodRecorder struct{}

func (periodRecorder) Syntax(text string, from, to int, f *datetime.PeriodFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, from: from, to: to, reason: string(reason), index: index, format: f})
}

func (periodRecorder) Length(text string, from, to int, f *datetime.PeriodFormat, c datetime.Constraint, count,
	bound int64) error {
	return refusedWith(call{method: "Length", text: text, from: from, to: to, constraint: c, figures: []int64{count, bound},
		format: f})
}

func (periodRecorder) Limit(text string, from, to int, f *datetime.PeriodFormat, limit datetime.Limit, bound int64,
	index int) error {
	return refusedWith(call{method: "Limit", text: text, from: from, to: to, reason: string(limit), figures: []int64{bound},
		index: index, format: f})
}

func (periodRecorder) Bound(text string, from, to int, f *datetime.PeriodFormat, c datetime.Constraint,
	bound datetime.Period) error {
	return refusedWith(call{method: "Bound", text: text, from: from, to: to, constraint: c, bound: bound, format: f})
}

// The write refusals of the formats whose read refusals are above, which take no range.
type timeWriter struct{}

func (timeWriter) Syntax(text string, f *datetime.TimeFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, reason: string(reason), index: index, format: f})
}

func (timeWriter) Limit(text string, f *datetime.TimeFormat, limit datetime.Limit, bound int64, index int) error {
	return refusedWith(call{method: "Limit", text: text, reason: string(limit), figures: []int64{bound}, index: index, format: f})
}

func (timeWriter) FractionDigits(text string, f *datetime.TimeFormat, bound int64) error {
	return refusedWith(call{method: "FractionDigits", text: text, figures: []int64{bound}, format: f})
}

func (timeWriter) Bound(text string, f *datetime.TimeFormat, c datetime.Constraint, bound datetime.OffsetTime) error {
	return refusedWith(call{method: "Bound", text: text, constraint: c, bound: bound, format: f})
}

type dateTimeWriter struct{}

func (dateTimeWriter) Syntax(text string, f *datetime.DateTimeFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, reason: string(reason), index: index, format: f})
}

func (dateTimeWriter) Limit(text string, f *datetime.DateTimeFormat, limit datetime.Limit, bound int64, index int) error {
	return refusedWith(call{method: "Limit", text: text, reason: string(limit), figures: []int64{bound}, index: index, format: f})
}

func (dateTimeWriter) FractionDigits(text string, f *datetime.DateTimeFormat, bound int64) error {
	return refusedWith(call{method: "FractionDigits", text: text, figures: []int64{bound}, format: f})
}

func (dateTimeWriter) Bound(text string, f *datetime.DateTimeFormat, c datetime.Constraint, bound time.Time) error {
	return refusedWith(call{method: "Bound", text: text, constraint: c, bound: bound, format: f})
}

func (dateTimeWriter) Unwritable(f *datetime.DateTimeFormat, reason datetime.TextReason) error {
	return refusedWith(call{method: "Unwritable", reason: string(reason), format: f})
}

type durationWriter struct{}

func (durationWriter) Syntax(text string, f *datetime.DurationFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, reason: string(reason), index: index, format: f})
}

func (durationWriter) Length(f *datetime.DurationFormat, c datetime.Constraint, count, bound int64) error {
	return refusedWith(call{method: "Length", constraint: c, figures: []int64{count, bound}, format: f})
}

func (durationWriter) Limit(text string, f *datetime.DurationFormat, limit datetime.Limit, bound int64, index int) error {
	return refusedWith(call{method: "Limit", text: text, reason: string(limit), figures: []int64{bound}, index: index, format: f})
}

func (durationWriter) FractionDigits(text string, f *datetime.DurationFormat, bound int64) error {
	return refusedWith(call{method: "FractionDigits", text: text, figures: []int64{bound}, format: f})
}

func (durationWriter) Bound(text string, f *datetime.DurationFormat, c datetime.Constraint, bound time.Duration) error {
	return refusedWith(call{method: "Bound", text: text, constraint: c, bound: bound, format: f})
}

func (durationWriter) Unwritable(f *datetime.DurationFormat, reason datetime.TextReason) error {
	return refusedWith(call{method: "Unwritable", reason: string(reason), format: f})
}

type periodWriter struct{}

func (periodWriter) Syntax(text string, f *datetime.PeriodFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, reason: string(reason), index: index, format: f})
}

func (periodWriter) Length(f *datetime.PeriodFormat, c datetime.Constraint, count, bound int64) error {
	return refusedWith(call{method: "Length", constraint: c, figures: []int64{count, bound}, format: f})
}

func (periodWriter) Limit(text string, f *datetime.PeriodFormat, limit datetime.Limit, bound int64, index int) error {
	return refusedWith(call{method: "Limit", text: text, reason: string(limit), figures: []int64{bound}, index: index, format: f})
}

func (periodWriter) Bound(text string, f *datetime.PeriodFormat, c datetime.Constraint, bound datetime.Period) error {
	return refusedWith(call{method: "Bound", text: text, constraint: c, bound: bound, format: f})
}

type epochRecorder struct{}

func (epochRecorder) Syntax(text string, from, to int, f *datetime.EpochSecondsFormat, reason datetime.Reason,
	index int) error {
	return refusedWith(call{method: "Syntax", text: text, from: from, to: to, reason: string(reason), index: index, format: f})
}

func (epochRecorder) MaxDigits(text string, from, to int, f *datetime.EpochSecondsFormat, bound int64, index int) error {
	return refusedWith(call{method: "MaxDigits", text: text, from: from, to: to, figures: []int64{bound}, index: index,
		format: f})
}

func (epochRecorder) Length(text string, from, to int, f *datetime.EpochSecondsFormat, c datetime.Constraint, count,
	bound int64) error {
	return refusedWith(call{method: "Length", text: text, from: from, to: to, constraint: c, figures: []int64{count, bound},
		format: f})
}

func (epochRecorder) Bound(text string, from, to int, f *datetime.EpochSecondsFormat, c datetime.Constraint,
	bound int64) error {
	return refusedWith(call{method: "Bound", text: text, from: from, to: to, constraint: c, bound: bound, format: f})
}

type epochWriter struct{}

func (epochWriter) Syntax(text string, f *datetime.EpochSecondsFormat, reason datetime.Reason, index int) error {
	return refusedWith(call{method: "Syntax", text: text, reason: string(reason), index: index, format: f})
}

func (epochWriter) MaxDigits(text string, f *datetime.EpochSecondsFormat, bound int64, index int) error {
	return refusedWith(call{method: "MaxDigits", text: text, figures: []int64{bound}, index: index, format: f})
}

func (epochWriter) Length(f *datetime.EpochSecondsFormat, c datetime.Constraint, count, bound int64) error {
	return refusedWith(call{method: "Length", constraint: c, figures: []int64{count, bound}, format: f})
}

func (epochWriter) Bound(text string, f *datetime.EpochSecondsFormat, c datetime.Constraint, bound int64) error {
	return refusedWith(call{method: "Bound", text: text, constraint: c, bound: bound, format: f})
}

func (epochWriter) Unwritable(f *datetime.EpochSecondsFormat, reason datetime.TextReason) error {
	return refusedWith(call{method: "Unwritable", reason: string(reason), format: f})
}

// handed is the call that a refusal was handed, from the error a read or a write returned.
func handed(t *testing.T, err error) call {
	t.Helper()
	var r *refused
	if !errors.As(err, &r) {
		t.Fatalf("the error is %T %v, and no refusal of the caller's made it", err, err)
	}
	if errors.Unwrap(err) != nil || err != error(r) {
		t.Fatalf("the read wrapped the refusal's error: %v", err)
	}
	return r.call
}

// Each method of a caller's read refusal is called where the library's own error would be made,
// and is handed the very text, the range, the format, why, and the figures. A read of octets hands
// a copy of the array up to the range's end. Its error is returned as it is.
func TestAReadRefusalIsHandedTheTextAndTheFormat(t *testing.T) {
	text := "\U0001F600xx"
	padded := func(s string) (string, int, int) { return text + s + "yy", len(text), len(text) + len(s) }
	check := func(name string, got call, want call) {
		t.Helper()
		if got.method != want.method || got.text != want.text || got.from != want.from || got.to != want.to ||
			got.reason != want.reason || got.constraint != want.constraint || got.index != want.index ||
			!slices.Equal(got.figures, want.figures) || !equalAny(got.bound, want.bound) || got.format != want.format {
			t.Errorf("%s: handed %+v, want %+v", name, got, want)
		}
	}
	d, err := datetime.NewDateFormat(datetime.DateOptions{Max: date(t, "2026-01-01"), ReadRefusal: dateRecorder{}})
	must(t, err)
	whole, from, to := padded("2026-02-30")
	_, err = d.ParseRange(whole, from, to)
	check("a date's syntax", handed(t, err), call{method: "Syntax", text: whole, from: from, to: to, reason: "DAY",
		index: from + 8, format: d})
	whole, from, to = padded("2026-02-01")
	_, err = d.ParseBytes([]byte(whole), from, to)
	// A read of octets hands a copy of the array up to the range's end.
	check("a date's bound, of octets", handed(t, err), call{method: "Bound", text: whole[:to], from: from, to: to,
		constraint: datetime.ConstraintMax, bound: *date(t, "2026-01-01"), format: d})
	if _, ok := d.TryParse("2026-02-30"); ok || d.Valid("2026-02-01") {
		t.Error("a Try or a Valid read admits what Parse refuses")
	}

	tf, err := datetime.NewTimeFormat(datetime.OffsetTimeOptions{FractionDigits: new(int64(2)),
		ReadRefusal: timeRecorder{}})
	must(t, err)
	_, err = tf.Parse("10:00:00.123Z")
	check("a time's fraction digits", handed(t, err), call{method: "FractionDigits", text: "10:00:00.123Z", to: 13,
		figures: []int64{2}, format: tf})
	_, err = tf.Parse("10:00:00.1234567890Z")
	check("a time's limit", handed(t, err), call{method: "Limit", text: "10:00:00.1234567890Z", to: 20,
		reason: "FRACTION_LENGTH", figures: []int64{9}, index: 18, format: tf})

	dt, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ExclusiveMin: instantOf(t, "2026-01-01T00:00:00Z"),
		ReadRefusal: dateTimeRecorder{}})
	must(t, err)
	_, err = dt.Parse("2026-01-01T01:00:00+01:00")
	check("a date-time's bound", handed(t, err), call{method: "Bound", text: "2026-01-01T01:00:00+01:00", to: 25,
		constraint: datetime.ConstraintExclusiveMin, bound: *instantOf(t, "2026-01-01T00:00:00Z"), format: dt})

	step := time.Second
	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MaxLength: new(int64(8)), MultipleOf: &step,
		ReadRefusal: durationRecorder{}})
	must(t, err)
	whole, from, to = padded("PT0000001S\u00e9")
	_, err = du.ParseRange(whole, from, to)
	check("a duration's length", handed(t, err), call{method: "Length", text: whole, from: from, to: to,
		constraint: datetime.ConstraintMaxLength, figures: []int64{11, 8}, format: du})
	_, err = du.Parse("PT1.5S")
	check("a duration's multiple", handed(t, err), call{method: "Bound", text: "PT1.5S", to: 6,
		constraint: datetime.ConstraintMultipleOf, bound: time.Second, format: du})
	wide, err := datetime.NewDurationFormat(datetime.DurationOptions{ReadRefusal: durationRecorder{}})
	must(t, err)
	whole, from, to = padded("PT9223372036.854775808S")
	_, err = wide.ParseRange(whole, from, to)
	check("a duration's limit, of a range", handed(t, err), call{method: "Limit", text: whole, from: from, to: to,
		reason: "MAGNITUDE", figures: []int64{1<<63 - 1}, index: from + 2, format: wide})

	pe, err := datetime.NewPeriodFormat(datetime.PeriodOptions{ReadRefusal: periodRecorder{}})
	must(t, err)
	_, err = pe.Parse("-P2147483649M")
	check("a period's limit", handed(t, err), call{method: "Limit", text: "-P2147483649M", to: 13,
		reason: "MONTHS_RANGE", figures: []int64{-1 << 31}, index: 2, format: pe})
	_, err = pe.Parse("P1D")
	check("a period's syntax", handed(t, err), call{method: "Syntax", text: "P1D", to: 3, reason: "COMPONENT",
		index: 2, format: pe})

	ep, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{MaxDigits: new(int64(3)),
		MaxLength: new(int64(5)), ReadRefusal: epochRecorder{}})
	must(t, err)
	whole, from, to = padded("-1234")
	_, err = ep.ParseBytes([]byte(whole), from, to)
	check("a count's digits, of octets", handed(t, err), call{method: "MaxDigits", text: whole[:to], from: from, to: to,
		figures: []int64{3}, index: from + 4, format: ep})
	whole, from, to = padded("12é456")
	_, err = ep.ParseRange(whole, from, to)
	check("a count's length", handed(t, err), call{method: "Length", text: whole, from: from, to: to,
		constraint: datetime.ConstraintMaxLength, figures: []int64{6, 5}, format: ep})
	_, err = ep.ParseSeconds("007")
	check("a count's leading zero", handed(t, err), call{method: "Syntax", text: "007", to: 3, reason: "DIGIT",
		index: 1, format: ep})
	bounded, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{ExclusiveMin: new(int64(0)),
		ReadRefusal: epochRecorder{}})
	must(t, err)
	_, err = bounded.Parse("-0")
	check("a count's bound", handed(t, err), call{method: "Bound", text: "-0", to: 2,
		constraint: datetime.ConstraintExclusiveMin, bound: int64(0), format: bounded})
	_, err = bounded.Parse("253402300800")
	check("a count's default bound", handed(t, err), call{method: "Bound", text: "253402300800", to: 12,
		constraint: datetime.ConstraintMax, bound: int64(253402300799), format: bounded})
}

func equalAny(a, b any) bool {
	if x, ok := a.(time.Time); ok {
		y, ok := b.(time.Time)
		return ok && x.Equal(y)
	}
	return a == b
}

// A caller's write refusal is handed text and never the value: the caller's own string, or the
// text that the write would have appended. A Length is handed no text and an Unwritable nothing of
// the value. A refused write answers dst unchanged.
func TestAWriteRefusalIsHandedTextAndNotTheValue(t *testing.T) {
	check := func(name string, got call, want call) {
		t.Helper()
		if got.method != want.method || got.text != want.text || got.reason != want.reason ||
			got.constraint != want.constraint || got.index != want.index || !slices.Equal(got.figures, want.figures) ||
			!equalAny(got.bound, want.bound) || got.format != want.format {
			t.Errorf("%s: handed %+v, want %+v", name, got, want)
		}
	}
	dst := []byte("x")
	d, err := datetime.NewDateFormat(datetime.DateOptions{Min: date(t, "2026-01-01"), WriteRefusal: dateWriter{}})
	must(t, err)
	out, err := d.Append(dst, *date(t, "2025-12-31"))
	check("a date's bound", handed(t, err), call{method: "Bound", text: "2025-12-31", constraint: datetime.ConstraintMin,
		bound: *date(t, "2026-01-01"), format: d})
	if string(out) != "x" {
		t.Errorf("a refused write answers %q", out)
	}
	far, _ := datetime.NewDate(10000, 1, 1)
	_, err = d.Append(nil, far)
	check("a date's year", handed(t, err), call{method: "Unwritable", reason: "YEAR", format: d})
	_, err = d.AppendString(nil, "2026-13-01")
	check("a date's text", handed(t, err), call{method: "Syntax", text: "2026-13-01", reason: "MONTH", index: 5, format: d})
	if _, err := d.AppendFields(nil, 2026, 2, 30); !errors.As(err, new(*datetime.RangeError)) {
		t.Errorf("fields of no date: %v", err)
	}

	tf, err := datetime.NewTimeFormat(datetime.OffsetTimeOptions{FractionDigits: new(int64(0)),
		ZReading: datetime.ZReadingRFC3339, WriteRefusal: timeWriter{}})
	must(t, err)
	v, _ := datetime.NewOffsetTime(10, 0, 0, 500_000_000, 0, true)
	_, err = tf.Append(nil, v)
	check("a time's fraction, written under its reading", handed(t, err), call{method: "FractionDigits",
		text: "10:00:00.5-00:00", figures: []int64{0}, format: tf})

	dt, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{WriteRefusal: dateTimeWriter{}})
	must(t, err)
	_, err = dt.Append(nil, time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 30)))
	check("a date-time's offset", handed(t, err), call{method: "Unwritable", reason: "OFFSET_SECONDS", format: dt})

	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(6)), WriteRefusal: durationWriter{}})
	must(t, err)
	_, err = du.Append(nil, time.Second)
	check("a duration's length", handed(t, err), call{method: "Length", constraint: datetime.ConstraintMinLength,
		figures: []int64{4, 6}, format: du})
	_, err = du.Append(nil, time.Duration(-1<<63))
	check("a duration past the range", handed(t, err), call{method: "Unwritable", reason: "MAGNITUDE", format: du})
	_, err = du.AppendString(nil, "PT\u00e9")
	check("a duration's text, its length", handed(t, err), call{method: "Length", constraint: datetime.ConstraintMinLength,
		figures: []int64{3, 6}, format: du})

	pe, err := datetime.NewPeriodFormat(datetime.PeriodOptions{Max: new(datetime.NewPeriod(12)), WriteRefusal: periodWriter{}})
	must(t, err)
	_, err = pe.AppendMonths(nil, 13)
	check("a period's bound", handed(t, err), call{method: "Bound", text: "P1Y1M", constraint: datetime.ConstraintMax,
		bound: datetime.NewPeriod(12), format: pe})
	short, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: new(int64(5)), WriteRefusal: periodWriter{}})
	must(t, err)
	_, err = short.Append(nil, datetime.NewPeriod(12))
	check("a period's length", handed(t, err), call{method: "Length", constraint: datetime.ConstraintMinLength,
		figures: []int64{3, 5}, format: short})

	ep, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{MaxDigits: new(int64(2)), MinLength: new(int64(2)),
		Max: new(int64(50)), WriteRefusal: epochWriter{}})
	must(t, err)
	out, err = ep.Append(dst, time.Unix(1, 500))
	check("a count of a fraction", handed(t, err), call{method: "Unwritable", reason: "FRACTION", format: ep})
	if string(out) != "x" {
		t.Errorf("a refused write answers %q", out)
	}
	_, err = ep.AppendSeconds(nil, -123)
	check("a count's digits", handed(t, err), call{method: "MaxDigits", text: "-123", figures: []int64{2}, index: 3,
		format: ep})
	_, err = ep.AppendSeconds(nil, 7)
	check("a count's length", handed(t, err), call{method: "Length", constraint: datetime.ConstraintMinLength,
		figures: []int64{1, 2}, format: ep})
	_, err = ep.Append(nil, time.Unix(51, 0))
	check("a count's bound", handed(t, err), call{method: "Bound", text: "51", constraint: datetime.ConstraintMax,
		bound: int64(50), format: ep})
	_, err = ep.AppendString(nil, "+1")
	check("a count's text", handed(t, err), call{method: "Syntax", text: "+1", reason: "DIGIT", index: 0, format: ep})
}

// A refusal of the caller's that answers nil is a fault of the caller's, and panics, naming the
// method.
type nilRefusal struct{ dateRecorder }

func (nilRefusal) Syntax(string, int, int, *datetime.DateFormat, datetime.Reason, int) error {
	return nil
}

func TestARefusalThatAnswersNilPanics(t *testing.T) {
	f, err := datetime.NewDateFormat(datetime.DateOptions{ReadRefusal: nilRefusal{}})
	must(t, err)
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "DateReadRefusal's Syntax") {
			t.Errorf("recovered %v", r)
		}
	}()
	_, _ = f.Parse("x")
	t.Error("no panic")
}

// A refusal of the caller's that is a typed nil pointer is set, and is called as Go calls a method
// of a nil pointer: one that does not read its receiver answers its error, and one that does panics
// in the caller's code, with Go's own error and not the library's.
type nilPointerRefusal struct{ reads bool }

func (r *nilPointerRefusal) Syntax(string, int, int, *datetime.DateFormat, datetime.Reason, int) error {
	if r == nil {
		return errors.New("the caller's, of a nil pointer")
	}
	return errors.New("the caller's")
}

func (r *nilPointerRefusal) Bound(string, int, int, *datetime.DateFormat, datetime.Constraint, datetime.Date) error {
	if r.reads {
		return nil
	}
	return errors.New("the caller's")
}

type nilPointerWriteRefusal struct{}

func (*nilPointerWriteRefusal) Syntax(string, *datetime.DateFormat, datetime.Reason, int) error {
	return errors.New("the caller's write, of a nil pointer")
}

func (*nilPointerWriteRefusal) Bound(string, *datetime.DateFormat, datetime.Constraint, datetime.Date) error {
	return errors.New("the caller's write, of a nil pointer")
}

func (*nilPointerWriteRefusal) Unwritable(*datetime.DateFormat, datetime.TextReason) error {
	return errors.New("the caller's write, of a nil pointer")
}

func TestARefusalOfATypedNilPointerIsCalled(t *testing.T) {
	var read *nilPointerRefusal
	var write *nilPointerWriteRefusal
	date := func(year int64) datetime.Date {
		d, err := datetime.NewDate(year, 1, 1)
		must(t, err)
		return d
	}
	f, err := datetime.NewDateFormat(datetime.DateOptions{Max: new(date(2000)),
		ReadRefusal: read, WriteRefusal: write})
	must(t, err)
	if _, err := f.Parse("x"); err == nil || err.Error() != "the caller's, of a nil pointer" {
		t.Errorf("a read refused as syntax: %v", err)
	}
	if _, err := f.Append(nil, date(9999)); err == nil ||
		err.Error() != "the caller's write, of a nil pointer" {
		t.Errorf("a write refused for its bound: %v", err)
	}
	if _, err := f.Append(nil, date(10000)); err == nil ||
		err.Error() != "the caller's write, of a nil pointer" {
		t.Errorf("a write refused for its year: %v", err)
	}
	defer func() {
		r := recover()
		if _, ok := r.(runtime.Error); !ok {
			t.Errorf("recovered %v, want Go's runtime error", r)
		}
	}()
	_, _ = f.Parse("2026-01-01")
	t.Error("no panic")
}

// The zero format is none that a caller made: every use panics, naming the constructor. A format
// beside an error is nil. Two formats are never compared by ==, which does not compile.
func TestTheZeroFormatPanics(t *testing.T) {
	for name, use := range map[string]func(){
		"NewDateFormat":         func() { var f datetime.DateFormat; f.Valid("2026-01-01") },
		"NewTimeFormat":         func() { var f datetime.TimeFormat; _, _ = f.Append(nil, datetime.OffsetTime{}) },
		"NewDateTimeFormat":     func() { var f datetime.DateTimeFormat; f.ZReading() },
		"NewDurationFormat":     func() { var f datetime.DurationFormat; _, _ = f.ParseNanoseconds("PT1S") },
		"NewPeriodFormat":       func() { var f datetime.PeriodFormat; f.MaxLength() },
		"NewEpochSecondsFormat": func() { var f datetime.EpochSecondsFormat; _, _ = f.AppendSeconds(nil, 0) },
	} {
		func() {
			defer func() {
				if r := recover(); r == nil || !strings.Contains(r.(string), name) {
					t.Errorf("%s: recovered %v", name, r)
				}
			}()
			use()
			t.Errorf("%s: no panic", name)
		}()
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[datetime.DateFormat](), reflect.TypeFor[datetime.TimeFormat](),
		reflect.TypeFor[datetime.DateTimeFormat](), reflect.TypeFor[datetime.DurationFormat](),
		reflect.TypeFor[datetime.PeriodFormat](), reflect.TypeFor[datetime.EpochSecondsFormat]()} {
		if typ.Comparable() {
			t.Errorf("%v is comparable", typ)
		}
		for field := range typ.Fields() {
			if field.IsExported() || field.Anonymous {
				t.Errorf("%v field %s is exported or embedded", typ, field.Name)
			}
		}
	}
	if f, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MaxLength: new(int64(0))}); f != nil || err == nil {
		t.Errorf("%v beside %v", f, err)
	}
}

// A range out of the text panics, as slicing does, and an index counts from the start of the text.
func TestARangeOutOfTheTextPanics(t *testing.T) {
	for name, use := range map[string]func(){
		"ParseRange past the end":  func() { _, _ = datetime.StandardDate.ParseRange("2026-01-01", 0, 11) },
		"ParseBytes before from":   func() { _, _ = datetime.StandardDuration.ParseBytes([]byte("PT1S"), 3, 2) },
		"ValidRange past the end":  func() { datetime.StandardPeriod.ValidRange("P1M", 1, 4) },
		"a value function's range": func() { _, _ = datetime.ParsePeriodValueRange(datetime.StandardPeriod, "P1M", -1, 2, periodValue) },
	} {
		if got := panicOf(use); !strings.HasPrefix(got, "datetime: the range [") {
			t.Errorf("%s: %q, want the library's panic", name, got)
		}
	}
	_, err := datetime.StandardDate.ParseRange("xx2026-13-01", 2, 12)
	var s *datetime.SyntaxError
	if !errors.As(err, &s) || s.Index != 7 {
		t.Errorf("an index of a range: %v", err)
	}
}

// Each accessor answers the option in force: what the caller gave, or the default, so that a format
// made again of its accessors reads as it does.
func TestTheAccessorsAnswerTheOptions(t *testing.T) {
	step := 3 * time.Second
	low := -time.Hour
	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(2)), FractionDigits: new(int64(3)),
		ExclusiveMin: &low, MultipleOf: &step})
	must(t, err)
	if du.MinLength() != 2 || du.MaxLength() != 64 {
		t.Errorf("lengths %d, %d", du.MinLength(), du.MaxLength())
	}
	if n, ok := du.FractionDigits(); n != 3 || !ok {
		t.Errorf("FractionDigits %d, %v", n, ok)
	}
	if v, ok := du.ExclusiveMin(); v != low || !ok {
		t.Errorf("ExclusiveMin %v, %v", v, ok)
	}
	if _, ok := du.Min(); ok {
		t.Error("Min is set")
	}
	if v, ok := du.MultipleOf(); v != step || !ok {
		t.Errorf("MultipleOf %v, %v", v, ok)
	}
	if _, ok := datetime.StandardDuration.MultipleOf(); ok {
		t.Error("the standard format has a MultipleOf")
	}
	if _, ok := datetime.StandardDateTime.FractionDigits(); ok || datetime.StandardDateTime.ZReading() != datetime.ZReadingRFC9557 {
		t.Error("the standard date-time has an option")
	}
	m, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MultipleOf: new(datetime.NewPeriod(1)), MaxLength: new(int64(512))})
	must(t, err)
	if v, ok := m.MultipleOf(); v.Months() != 1 || !ok || m.MaxLength() != 512 {
		t.Errorf("MultipleOf %v, %v, MaxLength %d", v, ok, m.MaxLength())
	}
	again, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(du.MinLength()),
		MaxLength: new(du.MaxLength()), FractionDigits: new(int64(3)), ExclusiveMin: &low, MultipleOf: &step})
	must(t, err)
	for _, text := range []string{"PT3S", "PT1.5S", "-PT1H", "-PT57M", "P", "PT6.000S"} {
		if du.Valid(text) != again.Valid(text) {
			t.Errorf("%q: a format made of the accessors reads otherwise", text)
		}
	}
	// A count's bounds in force are the years 0000 to 9999 where none of a side is set, and Min and
	// Max answer them; a side with an exclusive bound answers that one.
	if v, ok := datetime.StandardEpochSeconds.Min(); v != -62167219200 || !ok {
		t.Errorf("the default Min %d, %v", v, ok)
	}
	if v, ok := datetime.StandardEpochSeconds.Max(); v != 253402300799 || !ok {
		t.Errorf("the default Max %d, %v", v, ok)
	}
	ep, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{ExclusiveMax: new(int64(10)),
		AllowLeadingZeros: true, MaxDigits: new(int64(15))})
	must(t, err)
	if _, ok := ep.Max(); ok {
		t.Error("Max is answered beside ExclusiveMax")
	}
	if v, ok := ep.ExclusiveMax(); v != 10 || !ok || !ep.AllowLeadingZeros() {
		t.Errorf("ExclusiveMax %d, %v", v, ok)
	}
	if n, ok := ep.MaxDigits(); n != 15 || !ok {
		t.Errorf("MaxDigits %d, %v", n, ok)
	}
	if _, ok := datetime.StandardEpochSeconds.MaxDigits(); ok || datetime.StandardEpochSeconds.AllowLeadingZeros() {
		t.Error("the standard count has an option")
	}
	for _, o := range []datetime.EpochSecondsOptions{{Min: new(int64(-1_000_000_000_000_000))},
		{ExclusiveMax: new(int64(1_000_000_000_000_000))}, {MaxDigits: new(int64(0))}, {MaxDigits: new(int64(513))},
		{Min: new(int64(253402300800))}, {ExclusiveMax: new(int64(-62167219200))}} {
		if f, err := datetime.NewEpochSecondsFormat(o); f != nil || err == nil {
			t.Errorf("%+v: %v, %v", o, f, err)
		}
	}
}

// What a format reads by ParseString it writes by AppendString as it is, under every option, and
// what it writes of a value it reads again as the value.
func TestAStringIsWrittenAsItIsRead(t *testing.T) {
	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(8))})
	must(t, err)
	for _, text := range []string{"PT0000001S", "P0001DT1H", "-PT1.50000S"} {
		s, err := du.ParseString(text)
		must(t, err)
		out, err := du.AppendString(nil, s)
		if err != nil || string(out) != text {
			t.Errorf("%q: written %q, %v", text, out, err)
		}
	}
	// The value is written as its canonical text, which a bound on the length may refuse, the one
	// exception to the write rule.
	v, err := du.Parse("PT0000001S")
	must(t, err)
	var c *datetime.ConstraintError
	if _, err := du.Append(nil, v); !errors.As(err, &c) || c.Constraint != datetime.ConstraintMinLength || c.Bound != 8 {
		t.Errorf("a canonical text shorter than MinLength: %v", err)
	}
}

// The surface is held by kind as well as by name: types that are their own and no alias, errors
// that are a pointer's, the fields of each struct exactly, none embedded, UnknownOffset a function
// and no variable that a caller can assign to, and a read that answers its own error unwrapped.
func TestTheKindOfEachName(t *testing.T) {
	const path = "ltr8.io/datetime"
	for _, tc := range []struct {
		typ  reflect.Type
		kind reflect.Kind
		name string
	}{
		{reflect.TypeFor[datetime.Reason](), reflect.String, "Reason"},
		{reflect.TypeFor[datetime.Constraint](), reflect.String, "Constraint"},
		{reflect.TypeFor[datetime.TextReason](), reflect.String, "TextReason"},
		{reflect.TypeFor[datetime.Date](), reflect.Struct, "Date"},
		{reflect.TypeFor[datetime.OffsetTime](), reflect.Struct, "OffsetTime"},
		{reflect.TypeFor[datetime.Period](), reflect.Struct, "Period"},
		{reflect.TypeFor[datetime.DateFormat](), reflect.Struct, "DateFormat"},
		{reflect.TypeFor[datetime.TimeFormat](), reflect.Struct, "TimeFormat"},
		{reflect.TypeFor[datetime.DateTimeFormat](), reflect.Struct, "DateTimeFormat"},
		{reflect.TypeFor[datetime.DurationFormat](), reflect.Struct, "DurationFormat"},
		{reflect.TypeFor[datetime.PeriodFormat](), reflect.Struct, "PeriodFormat"},
		{reflect.TypeFor[datetime.EpochSecondsFormat](), reflect.Struct, "EpochSecondsFormat"},
		{reflect.TypeFor[datetime.EpochSecondsReadRefusal](), reflect.Interface, "EpochSecondsReadRefusal"},
		{reflect.TypeFor[datetime.EpochSecondsWriteRefusal](), reflect.Interface, "EpochSecondsWriteRefusal"},
		{reflect.TypeFor[datetime.DateReadRefusal](), reflect.Interface, "DateReadRefusal"},
		{reflect.TypeFor[datetime.DateWriteRefusal](), reflect.Interface, "DateWriteRefusal"},
		{reflect.TypeFor[datetime.TimeReadRefusal](), reflect.Interface, "TimeReadRefusal"},
		{reflect.TypeFor[datetime.TimeWriteRefusal](), reflect.Interface, "TimeWriteRefusal"},
		{reflect.TypeFor[datetime.DateTimeReadRefusal](), reflect.Interface, "DateTimeReadRefusal"},
		{reflect.TypeFor[datetime.DateTimeWriteRefusal](), reflect.Interface, "DateTimeWriteRefusal"},
		{reflect.TypeFor[datetime.DurationReadRefusal](), reflect.Interface, "DurationReadRefusal"},
		{reflect.TypeFor[datetime.DurationWriteRefusal](), reflect.Interface, "DurationWriteRefusal"},
		{reflect.TypeFor[datetime.PeriodReadRefusal](), reflect.Interface, "PeriodReadRefusal"},
		{reflect.TypeFor[datetime.PeriodWriteRefusal](), reflect.Interface, "PeriodWriteRefusal"},
		{reflect.TypeFor[datetime.SyntaxError](), reflect.Struct, "SyntaxError"},
		{reflect.TypeFor[datetime.ConstraintError](), reflect.Struct, "ConstraintError"},
		{reflect.TypeFor[datetime.LimitError](), reflect.Struct, "LimitError"},
		{reflect.TypeFor[datetime.TextError](), reflect.Struct, "TextError"},
		{reflect.TypeFor[datetime.RangeError](), reflect.Struct, "RangeError"},
	} {
		if tc.typ.Kind() != tc.kind || tc.typ.PkgPath() != path || tc.typ.Name() != tc.name {
			t.Errorf("%v is %v, named %q of %q", tc.typ, tc.typ.Kind(), tc.typ.Name(), tc.typ.PkgPath())
		}
	}
	for _, c := range []any{datetime.ReasonDigit, datetime.ReasonSeparator, datetime.ReasonOffset, datetime.ReasonEnd,
		datetime.ReasonTrailing, datetime.ReasonMonth, datetime.ReasonDay, datetime.ReasonHour,
		datetime.ReasonMinute, datetime.ReasonSecond, datetime.ReasonLeapSecond, datetime.ReasonOffsetHour,
		datetime.ReasonOffsetMinute, datetime.ReasonDesignator, datetime.ReasonComponent, datetime.ReasonOrder,
		datetime.ReasonEmpty} {
		if reflect.TypeOf(c) != reflect.TypeFor[datetime.Reason]() {
			t.Errorf("%v is a %T", c, c)
		}
	}
	for _, c := range []any{datetime.ConstraintMinLength, datetime.ConstraintMaxLength, datetime.ConstraintFractionDigits,
		datetime.ConstraintMin, datetime.ConstraintExclusiveMin, datetime.ConstraintMax, datetime.ConstraintExclusiveMax,
		datetime.ConstraintMultipleOf} {
		if reflect.TypeOf(c) != reflect.TypeFor[datetime.Constraint]() {
			t.Errorf("%v is a %T", c, c)
		}
	}
	for _, c := range []any{datetime.TextReasonYear, datetime.TextReasonOffsetSeconds, datetime.TextReasonOffsetRange,
		datetime.TextReasonMagnitude, datetime.TextReasonFraction} {
		if reflect.TypeOf(c) != reflect.TypeFor[datetime.TextReason]() {
			t.Errorf("%v is a %T", c, c)
		}
	}
	errorType := reflect.TypeFor[error]()
	for _, value := range []any{datetime.SyntaxError{}, datetime.ConstraintError{}, datetime.LimitError{}, datetime.TextError{}, datetime.RangeError{}} {
		if reflect.TypeOf(value).Implements(errorType) {
			t.Errorf("a %T as a value is an error: only its pointer is", value)
		}
	}
	for _, value := range []any{&datetime.SyntaxError{}, &datetime.ConstraintError{}, &datetime.LimitError{}, &datetime.TextError{}, &datetime.RangeError{}} {
		if !reflect.TypeOf(value).Implements(errorType) {
			t.Errorf("a %T is no error", value)
		}
		if reflect.TypeOf(value).Elem().NumMethod() != 0 {
			t.Errorf("a %T as a value has methods", value)
		}
	}
	type field struct {
		name string
		typ  reflect.Type
	}
	for _, tc := range []struct {
		typ    reflect.Type
		fields []field
	}{
		{reflect.TypeFor[datetime.SyntaxError](), []field{{"Reason", reflect.TypeFor[datetime.Reason]()}, {"Index", reflect.TypeFor[int]()}}},
		{reflect.TypeFor[datetime.ConstraintError](), []field{{"Constraint", reflect.TypeFor[datetime.Constraint]()},
			{"Count", reflect.TypeFor[int64]()}, {"Bound", reflect.TypeFor[int64]()}}},
		{reflect.TypeFor[datetime.LimitError](), []field{{"Limit", reflect.TypeFor[datetime.Limit]()},
			{"Bound", reflect.TypeFor[int64]()}, {"Index", reflect.TypeFor[int]()}}},
		{reflect.TypeFor[datetime.TextError](), []field{{"Reason", reflect.TypeFor[datetime.TextReason]()}}},
		{reflect.TypeFor[datetime.RangeError](), []field{{"Field", reflect.TypeFor[datetime.Field]()}}},
		{reflect.TypeFor[datetime.DateOptions](), []field{{"Min", reflect.TypeFor[*datetime.Date]()},
			{"ExclusiveMin", reflect.TypeFor[*datetime.Date]()}, {"Max", reflect.TypeFor[*datetime.Date]()},
			{"ExclusiveMax", reflect.TypeFor[*datetime.Date]()},
			{"ReadRefusal", reflect.TypeFor[datetime.DateReadRefusal]()},
			{"WriteRefusal", reflect.TypeFor[datetime.DateWriteRefusal]()}}},
		{reflect.TypeFor[datetime.OffsetTimeOptions](), []field{{"ZReading", reflect.TypeFor[datetime.ZReading]()},
			{"FractionDigits", reflect.TypeFor[*int64]()},
			{"Min", reflect.TypeFor[*datetime.OffsetTime]()}, {"ExclusiveMin", reflect.TypeFor[*datetime.OffsetTime]()},
			{"Max", reflect.TypeFor[*datetime.OffsetTime]()}, {"ExclusiveMax", reflect.TypeFor[*datetime.OffsetTime]()},
			{"ReadRefusal", reflect.TypeFor[datetime.TimeReadRefusal]()},
			{"WriteRefusal", reflect.TypeFor[datetime.TimeWriteRefusal]()}}},
		{reflect.TypeFor[datetime.DateTimeOptions](), []field{{"ZReading", reflect.TypeFor[datetime.ZReading]()},
			{"FractionDigits", reflect.TypeFor[*int64]()},
			{"Min", reflect.TypeFor[*time.Time]()}, {"ExclusiveMin", reflect.TypeFor[*time.Time]()},
			{"Max", reflect.TypeFor[*time.Time]()}, {"ExclusiveMax", reflect.TypeFor[*time.Time]()},
			{"ReadRefusal", reflect.TypeFor[datetime.DateTimeReadRefusal]()},
			{"WriteRefusal", reflect.TypeFor[datetime.DateTimeWriteRefusal]()}}},
		{reflect.TypeFor[datetime.DurationOptions](), []field{{"MinLength", reflect.TypeFor[*int64]()},
			{"MaxLength", reflect.TypeFor[*int64]()}, {"FractionDigits", reflect.TypeFor[*int64]()},
			{"Min", reflect.TypeFor[*time.Duration]()}, {"ExclusiveMin", reflect.TypeFor[*time.Duration]()},
			{"Max", reflect.TypeFor[*time.Duration]()}, {"ExclusiveMax", reflect.TypeFor[*time.Duration]()},
			{"MultipleOf", reflect.TypeFor[*time.Duration]()},
			{"ReadRefusal", reflect.TypeFor[datetime.DurationReadRefusal]()},
			{"WriteRefusal", reflect.TypeFor[datetime.DurationWriteRefusal]()}}},
		{reflect.TypeFor[datetime.PeriodOptions](), []field{{"MinLength", reflect.TypeFor[*int64]()},
			{"MaxLength", reflect.TypeFor[*int64]()}, {"Min", reflect.TypeFor[*datetime.Period]()},
			{"ExclusiveMin", reflect.TypeFor[*datetime.Period]()}, {"Max", reflect.TypeFor[*datetime.Period]()},
			{"ExclusiveMax", reflect.TypeFor[*datetime.Period]()}, {"MultipleOf", reflect.TypeFor[*datetime.Period]()},
			{"ReadRefusal", reflect.TypeFor[datetime.PeriodReadRefusal]()},
			{"WriteRefusal", reflect.TypeFor[datetime.PeriodWriteRefusal]()}}},
	} {
		// The fields that a caller sees are the ones listed. A private field after them holds a
		// fixed word of the message, which TestErrorsHoldNoText holds to be none of the text.
		var shown []reflect.StructField
		for f := range tc.typ.Fields() {
			if f.IsExported() {
				shown = append(shown, f)
			}
		}
		if len(shown) != len(tc.fields) {
			t.Errorf("%v shows %d fields, want %d", tc.typ, len(shown), len(tc.fields))
			continue
		}
		for i, want := range tc.fields {
			got := shown[i]
			if got.Name != want.name || got.Type != want.typ || got.Anonymous || !got.IsExported() {
				t.Errorf("%v field %d is %s %v, embedded %v", tc.typ, i, got.Name, got.Type, got.Anonymous)
			}
		}
	}
	// A Date, an OffsetTime and a Period show no field: each is made by a read or by a function,
	// and a field that a caller could set would let it make a value that no read gives. A format
	// shows none either (TestTheZeroFormatPanics).
	for _, typ := range []reflect.Type{reflect.TypeFor[datetime.Date](), reflect.TypeFor[datetime.OffsetTime](),
		reflect.TypeFor[datetime.Period]()} {
		for field := range typ.Fields() {
			if field.IsExported() || field.Anonymous {
				t.Errorf("%v field %s is exported or embedded", typ, field.Name)
			}
		}
	}
	// A Date, an OffsetTime and a Period hold no pointer, slice or map, so == compares what they
	// say and one is a key of a map.
	for _, typ := range []reflect.Type{reflect.TypeFor[datetime.Date](), reflect.TypeFor[datetime.OffsetTime](),
		reflect.TypeFor[datetime.Period]()} {
		if !typ.Comparable() {
			t.Errorf("%v is not comparable", typ)
		}
	}
	// Each method is on the receiver that the surface says: the value for a value, and the pointer
	// for a format, an error and UnmarshalText.
	for _, tc := range []struct {
		typ     reflect.Type
		methods []string
	}{
		{reflect.TypeFor[datetime.Date](), []string{"Compare", "Day", "In", "MarshalText", "Month", "String", "Year"}},
		{reflect.TypeFor[*datetime.Date](), []string{"Compare", "Day", "In", "MarshalText", "Month", "String", "UnmarshalText", "Year"}},
		{reflect.TypeFor[datetime.OffsetTime](), []string{"Compare", "Hour", "MarshalText", "Minute", "Nanosecond",
			"OffsetMinutes", "Second", "String", "UnknownOffset"}},
		{reflect.TypeFor[datetime.Period](), []string{"Compare", "MarshalText", "Months", "String"}},
		{reflect.TypeFor[datetime.ZReading](), []string{"String"}},
		{reflect.TypeFor[*datetime.Period](), []string{"Compare", "MarshalText", "Months", "String", "UnmarshalText"}},
		{reflect.TypeFor[datetime.DateFormat](), nil},
		{reflect.TypeFor[datetime.DateReadRefusal](), []string{"Bound", "Syntax"}},
		{reflect.TypeFor[datetime.DateWriteRefusal](), []string{"Bound", "Syntax", "Unwritable"}},
		{reflect.TypeFor[datetime.TimeReadRefusal](), []string{"Bound", "FractionDigits", "Limit", "Syntax"}},
		{reflect.TypeFor[datetime.TimeWriteRefusal](), []string{"Bound", "FractionDigits", "Limit", "Syntax"}},
		{reflect.TypeFor[datetime.DateTimeReadRefusal](), []string{"Bound", "FractionDigits", "Limit", "Syntax"}},
		{reflect.TypeFor[datetime.DateTimeWriteRefusal](), []string{"Bound", "FractionDigits", "Limit", "Syntax", "Unwritable"}},
		{reflect.TypeFor[datetime.DurationReadRefusal](), []string{"Bound", "FractionDigits", "Length", "Limit", "Syntax"}},
		{reflect.TypeFor[datetime.DurationWriteRefusal](), []string{"Bound", "FractionDigits", "Length", "Limit", "Syntax",
			"Unwritable"}},
		{reflect.TypeFor[datetime.PeriodReadRefusal](), []string{"Bound", "Length", "Limit", "Syntax"}},
		{reflect.TypeFor[datetime.PeriodWriteRefusal](), []string{"Bound", "Length", "Limit", "Syntax"}},
		{reflect.TypeFor[*datetime.SyntaxError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.ConstraintError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.LimitError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.TextError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.RangeError](), []string{"Error"}},
	} {
		var got []string
		for i := range tc.typ.NumMethod() {
			got = append(got, tc.typ.Method(i).Name)
		}
		if !slices.Equal(got, tc.methods) {
			t.Errorf("%v has the methods %v, want %v", tc.typ, got, tc.methods)
		}
	}
	// A read answers its own error and not one that wraps it, as the type of the value itself.
	for name, tc := range map[string]struct {
		err  func() error
		want reflect.Type
	}{
		"a date, a fault": {func() error { _, err := datetime.StandardDate.Parse("a"); return err },
			reflect.TypeFor[*datetime.SyntaxError]()},
		"a duration, length": {func() error { _, err := datetime.StandardDuration.Parse(strings.Repeat("P", 65)); return err },
			reflect.TypeFor[*datetime.ConstraintError]()},
		"NewDate, a range": {func() error { _, err := datetime.NewDate(1, 13, 1); return err }, reflect.TypeFor[*datetime.RangeError]()},
		"a date-time written, a year": {func() error {
			_, err := datetime.StandardDateTime.Append(nil, time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
			return err
		}, reflect.TypeFor[*datetime.TextError]()},
		"a date that reads": {func() error { _, err := datetime.StandardDate.Parse("2026-01-01"); return err }, nil},
	} {
		if err := tc.err(); reflect.TypeOf(err) != tc.want {
			t.Errorf("%s answers a %T, want %v", name, err, tc.want)
		}
	}
	// UnknownOffset is a function, so that no caller can assign to it, and it answers one Location
	// every time, which a caller knows by its pointer.
	if datetime.UnknownOffset() != datetime.UnknownOffset() || datetime.UnknownOffset() == nil || datetime.UnknownOffset() == time.UTC {
		t.Error("UnknownOffset is not one Location of its own")
	}
	// The declaration is a function, since a variable of a function type is one that a caller
	// assigns to.
	_, files := sources(t)
	declared := false
	for _, file := range files {
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == "UnknownOffset" {
				declared = true
			}
		}
	}
	if !declared {
		t.Error("UnknownOffset is not declared as a function")
	}
	// A format is made by a function, and its error is no error of a text.
	if _, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(-1))}); err == nil ||
		reflect.TypeOf(err) == reflect.TypeFor[*datetime.SyntaxError]() ||
		reflect.TypeOf(err) == reflect.TypeFor[*datetime.ConstraintError]() ||
		reflect.TypeOf(err) == reflect.TypeFor[*datetime.LimitError]() {
		t.Errorf("NewDurationFormat answers a %T for options of no format", err)
	}
}

// The library's own refusal of a length holds the text's count in code points beside the bound, of
// a read and of a write, whatever its size: a character beyond U+FFFF counts one, where it is four
// octets, and so does each maximal subpart of octets that are no UTF-8. A text past four times the
// maximum in octets, which the judgement refuses unread, is counted whole for the error. Every
// other constraint holds -1 for the count, and a count's bound its figure.
func TestALengthRefusalHoldsTheCount(t *testing.T) {
	const astral = "\U0001F600"
	short, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(8))})
	must(t, err)
	tight, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MaxLength: new(int64(3))})
	must(t, err)
	count, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{MinLength: new(int64(4)),
		Max: new(int64(50))})
	must(t, err)
	long := "P" + strings.Repeat(astral, 64) + "Y"
	// 1 + 40 + 30 + 1 code points: E2 82 is one maximal subpart, and ED A0 80 three.
	illFormed := "P" + strings.Repeat("\xe2\x82", 40) + strings.Repeat("\xed\xa0\x80", 10) + "D"
	huge := "PT" + strings.Repeat("0", 5000) + "1S"
	for _, tc := range []struct {
		name         string
		call         func() error
		constraint   datetime.Constraint
		count, bound int64
	}{
		{"a read past the maximum, of characters beyond U+FFFF", func() error {
			_, err := datetime.StandardPeriod.Parse(long)
			return err
		}, datetime.ConstraintMaxLength, 66, 64},
		{"a read of a range", func() error {
			_, err := datetime.StandardPeriod.ParseRange("é"+long+"é", 2, 2+len(long))
			return err
		}, datetime.ConstraintMaxLength, 66, 64},
		{"a read of octets", func() error {
			_, err := datetime.StandardDuration.ParseBytes([]byte("x"+long), 1, 1+len(long))
			return err
		}, datetime.ConstraintMaxLength, 66, 64},
		{"a read refused unread by the judgement", func() error {
			_, err := datetime.StandardDuration.Parse(huge)
			return err
		}, datetime.ConstraintMaxLength, 5004, 64},
		{"a read below the least", func() error {
			_, err := short.Parse("P" + astral + "D")
			return err
		}, datetime.ConstraintMinLength, 3, 8},
		{"a read of a count", func() error {
			_, err := count.ParseSeconds(astral + "1")
			return err
		}, datetime.ConstraintMinLength, 2, 4},
		{"a value function's read", func() error {
			_, err := datetime.ParsePeriodValue(datetime.StandardPeriod, long, func(m int32) int32 { return m })
			return err
		}, datetime.ConstraintMaxLength, 66, 64},
		{"UnmarshalText of a Period", func() error {
			var p datetime.Period
			return p.UnmarshalText([]byte(long))
		}, datetime.ConstraintMaxLength, 66, 64},
		{"a write of a text", func() error {
			_, err := short.AppendString(nil, "P"+astral+astral)
			return err
		}, datetime.ConstraintMinLength, 3, 8},
		{"a write of a count's text", func() error {
			_, err := count.AppendString(nil, astral)
			return err
		}, datetime.ConstraintMinLength, 1, 4},
		{"a write of a duration", func() error {
			_, err := short.Append(nil, time.Hour)
			return err
		}, datetime.ConstraintMinLength, 4, 8},
		{"a write of a period", func() error {
			_, err := tight.Append(nil, datetime.NewPeriod(18))
			return err
		}, datetime.ConstraintMaxLength, 5, 3},
		{"a write of a count", func() error {
			_, err := count.AppendSeconds(nil, 7)
			return err
		}, datetime.ConstraintMinLength, 1, 4},
		{"a read of octets that are no UTF-8, each maximal subpart one", func() error {
			_, err := datetime.StandardDuration.ParseBytes([]byte(illFormed), 0, len(illFormed))
			return err
		}, datetime.ConstraintMaxLength, 72, 64},
		{"a read of a range of them after a character beyond U+FFFF and an octet that is no UTF-8",
			func() error {
				text := astral + "\xff" + illFormed + "\xff"
				_, err := datetime.StandardPeriod.ParseRange(text, 5, 5+len(illFormed))
				return err
			}, datetime.ConstraintMaxLength, 72, 64},
		{"a write of a text that is no UTF-8", func() error {
			_, err := datetime.StandardDuration.AppendString(nil, illFormed)
			return err
		}, datetime.ConstraintMaxLength, 72, 64},
		{"a bound on the value, of a read", func() error {
			_, err := count.ParseSeconds("5100")
			return err
		}, datetime.ConstraintMax, -1, 50},
		{"a bound on the value, of a write", func() error {
			_, err := count.AppendSeconds(nil, 5100)
			return err
		}, datetime.ConstraintMax, -1, 50},
	} {
		err := tc.call()
		refusal, ok := err.(*datetime.ConstraintError)
		if !ok || refusal.Constraint != tc.constraint || refusal.Count != tc.count || refusal.Bound != tc.bound {
			t.Errorf("%s: %#v, want %s of count %d and bound %d", tc.name, err, tc.constraint, tc.count, tc.bound)
		}
	}
}

// A constraint's refusal holds as its Bound the figure of the option broken where that figure is a
// whole number: FractionDigits, 0 among them, and a count of seconds' bound as the caller gave it,
// an exclusive one itself, or the default's where no bound of that side is set. A bound held in
// the value's own type is -1. A caller's refusal of the same constraint is handed the same figure.
// Of a read and of a write alike, and the count is -1 of each.
func TestAConstraintRefusalsBoundIsTheOptionsFigure(t *testing.T) {
	n := func(v int64) *int64 { return &v }
	date, err := datetime.NewDate(2020, 1, 1)
	must(t, err)
	noon, err := datetime.NewOffsetTime(12, 0, 0, 0, 0, false)
	must(t, err)
	fine, err := datetime.NewOffsetTime(12, 0, 0, 100_000, 0, false)
	must(t, err)
	half, err := datetime.NewOffsetTime(12, 0, 0, 500_000_000, 0, false)
	must(t, err)
	late, err := datetime.NewOffsetTime(13, 0, 0, 0, 0, false)
	must(t, err)
	instant := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	fineInstant := time.Date(2020, 1, 1, 0, 0, 0, 100_000, time.UTC)
	hour, year := time.Hour, datetime.NewPeriod(12)
	times := func(o datetime.OffsetTimeOptions) (*datetime.TimeFormat, *datetime.TimeFormat) {
		lib, err := datetime.NewTimeFormat(o)
		must(t, err)
		o.ReadRefusal, o.WriteRefusal = timeRecorder{}, timeWriter{}
		hook, err := datetime.NewTimeFormat(o)
		must(t, err)
		return lib, hook
	}
	dateTimes := func(o datetime.DateTimeOptions) (*datetime.DateTimeFormat, *datetime.DateTimeFormat) {
		lib, err := datetime.NewDateTimeFormat(o)
		must(t, err)
		o.ReadRefusal, o.WriteRefusal = dateTimeRecorder{}, dateTimeWriter{}
		hook, err := datetime.NewDateTimeFormat(o)
		must(t, err)
		return lib, hook
	}
	durations := func(o datetime.DurationOptions) (*datetime.DurationFormat, *datetime.DurationFormat) {
		lib, err := datetime.NewDurationFormat(o)
		must(t, err)
		o.ReadRefusal, o.WriteRefusal = durationRecorder{}, durationWriter{}
		hook, err := datetime.NewDurationFormat(o)
		must(t, err)
		return lib, hook
	}
	counts := func(o datetime.EpochSecondsOptions) (*datetime.EpochSecondsFormat, *datetime.EpochSecondsFormat) {
		lib, err := datetime.NewEpochSecondsFormat(o)
		must(t, err)
		o.ReadRefusal, o.WriteRefusal = epochRecorder{}, epochWriter{}
		hook, err := datetime.NewEpochSecondsFormat(o)
		must(t, err)
		return lib, hook
	}
	time3, time3Hook := times(datetime.OffsetTimeOptions{FractionDigits: n(3)})
	time0, time0Hook := times(datetime.OffsetTimeOptions{FractionDigits: n(0)})
	dt3, dt3Hook := dateTimes(datetime.DateTimeOptions{FractionDigits: n(3)})
	du3, du3Hook := durations(datetime.DurationOptions{FractionDigits: n(3)})
	least, leastHook := counts(datetime.EpochSecondsOptions{Min: n(-10)})
	above, aboveHook := counts(datetime.EpochSecondsOptions{ExclusiveMin: n(-10)})
	most, mostHook := counts(datetime.EpochSecondsOptions{Max: n(50)})
	below, belowHook := counts(datetime.EpochSecondsOptions{ExclusiveMax: n(50)})
	std, stdHook := counts(datetime.EpochSecondsOptions{})
	dateMin, err := datetime.NewDateFormat(datetime.DateOptions{Min: &date})
	must(t, err)
	dateAbove, err := datetime.NewDateFormat(datetime.DateOptions{ExclusiveMin: &date})
	must(t, err)
	dateMax, err := datetime.NewDateFormat(datetime.DateOptions{Max: &date})
	must(t, err)
	dateBelow, err := datetime.NewDateFormat(datetime.DateOptions{ExclusiveMax: &date})
	must(t, err)
	timeMax, err := datetime.NewTimeFormat(datetime.OffsetTimeOptions{Max: &noon})
	must(t, err)
	dtAbove, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ExclusiveMin: &instant})
	must(t, err)
	duMax, err := datetime.NewDurationFormat(datetime.DurationOptions{Max: &hour})
	must(t, err)
	duMultiple, err := datetime.NewDurationFormat(datetime.DurationOptions{MultipleOf: &hour})
	must(t, err)
	peMin, err := datetime.NewPeriodFormat(datetime.PeriodOptions{Min: &year})
	must(t, err)
	peMultiple, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MultipleOf: &year})
	must(t, err)
	read := func(_ any, err error) error { return err }
	for _, tc := range []struct {
		name       string
		lib, hook  func() error
		constraint datetime.Constraint
		bound      int64
	}{
		{"a time's fraction, read", func() error { return read(time3.Parse("12:00:00.0001Z")) },
			func() error { return read(time3Hook.Parse("12:00:00.0001Z")) }, datetime.ConstraintFractionDigits, 3},
		{"a time's fraction, written", func() error { return read(time3.Append(nil, fine)) },
			func() error { return read(time3Hook.Append(nil, fine)) }, datetime.ConstraintFractionDigits, 3},
		{"a time's fraction of FractionDigits 0, read", func() error { return read(time0.Parse("12:00:00.5Z")) },
			func() error { return read(time0Hook.Parse("12:00:00.5Z")) }, datetime.ConstraintFractionDigits, 0},
		{"a time's fraction of FractionDigits 0, written", func() error { return read(time0.Append(nil, half)) },
			func() error { return read(time0Hook.Append(nil, half)) }, datetime.ConstraintFractionDigits, 0},
		{"a date-time's fraction, read", func() error { return read(dt3.Parse("2020-01-01T00:00:00.0001Z")) },
			func() error { return read(dt3Hook.Parse("2020-01-01T00:00:00.0001Z")) }, datetime.ConstraintFractionDigits, 3},
		{"a date-time's fraction, written", func() error { return read(dt3.Append(nil, fineInstant)) },
			func() error { return read(dt3Hook.Append(nil, fineInstant)) }, datetime.ConstraintFractionDigits, 3},
		{"a duration's fraction, read", func() error { return read(du3.Parse("PT0.0001S")) },
			func() error { return read(du3Hook.Parse("PT0.0001S")) }, datetime.ConstraintFractionDigits, 3},
		{"a duration's fraction, written", func() error { return read(du3.Append(nil, 100*time.Microsecond)) },
			func() error { return read(du3Hook.Append(nil, 100*time.Microsecond)) }, datetime.ConstraintFractionDigits, 3},
		{"a count's Min, read", func() error { return read(least.ParseSeconds("-11")) },
			func() error { return read(leastHook.ParseSeconds("-11")) }, datetime.ConstraintMin, -10},
		{"a count's Min, written", func() error { return read(least.AppendSeconds(nil, -11)) },
			func() error { return read(leastHook.AppendSeconds(nil, -11)) }, datetime.ConstraintMin, -10},
		{"a count's ExclusiveMin, read", func() error { return read(above.ParseSeconds("-10")) },
			func() error { return read(aboveHook.ParseSeconds("-10")) }, datetime.ConstraintExclusiveMin, -10},
		{"a count's ExclusiveMin, written", func() error { return read(above.AppendSeconds(nil, -10)) },
			func() error { return read(aboveHook.AppendSeconds(nil, -10)) }, datetime.ConstraintExclusiveMin, -10},
		{"a count's Max, read", func() error { return read(most.ParseSeconds("51")) },
			func() error { return read(mostHook.ParseSeconds("51")) }, datetime.ConstraintMax, 50},
		{"a count's Max, written", func() error { return read(most.AppendSeconds(nil, 51)) },
			func() error { return read(mostHook.AppendSeconds(nil, 51)) }, datetime.ConstraintMax, 50},
		{"a count's ExclusiveMax, read", func() error { return read(below.ParseSeconds("50")) },
			func() error { return read(belowHook.ParseSeconds("50")) }, datetime.ConstraintExclusiveMax, 50},
		{"a count's ExclusiveMax, written", func() error { return read(below.AppendSeconds(nil, 50)) },
			func() error { return read(belowHook.AppendSeconds(nil, 50)) }, datetime.ConstraintExclusiveMax, 50},
		{"a count's ExclusiveMax of a text written", func() error { return read(below.AppendString(nil, "50")) },
			func() error { return read(belowHook.AppendString(nil, "50")) }, datetime.ConstraintExclusiveMax, 50},
		{"a count's default Min, read", func() error { return read(std.ParseSeconds("-62167219201")) },
			func() error { return read(stdHook.ParseSeconds("-62167219201")) }, datetime.ConstraintMin, -62167219200},
		{"a count's default Min, written", func() error { return read(std.AppendSeconds(nil, -62167219201)) },
			func() error { return read(stdHook.AppendSeconds(nil, -62167219201)) }, datetime.ConstraintMin, -62167219200},
		{"a count's default Max, read", func() error { return read(std.ParseSeconds("253402300800")) },
			func() error { return read(stdHook.ParseSeconds("253402300800")) }, datetime.ConstraintMax, 253402300799},
		{"a count's default Max, written", func() error { return read(std.AppendSeconds(nil, 253402300800)) },
			func() error { return read(stdHook.AppendSeconds(nil, 253402300800)) }, datetime.ConstraintMax, 253402300799},
		{"a date's Min, read", func() error { return read(dateMin.Parse("2019-12-31")) }, nil, datetime.ConstraintMin, -1},
		{"a date's Min, written", func() error { return read(dateMin.AppendFields(nil, 2019, 12, 31)) }, nil,
			datetime.ConstraintMin, -1},
		{"a date's ExclusiveMin, read", func() error { return read(dateAbove.Parse("2020-01-01")) }, nil,
			datetime.ConstraintExclusiveMin, -1},
		{"a date's ExclusiveMin, written", func() error { return read(dateAbove.Append(nil, date)) }, nil,
			datetime.ConstraintExclusiveMin, -1},
		{"a date's Max, read", func() error { return read(dateMax.Parse("2020-01-02")) }, nil, datetime.ConstraintMax, -1},
		{"a date's Max, written", func() error { return read(dateMax.AppendString(nil, "2020-01-02")) }, nil,
			datetime.ConstraintMax, -1},
		{"a date's ExclusiveMax, read", func() error { return read(dateBelow.Parse("2020-01-01")) }, nil,
			datetime.ConstraintExclusiveMax, -1},
		{"a date's ExclusiveMax, written", func() error { return read(dateBelow.Append(nil, date)) }, nil,
			datetime.ConstraintExclusiveMax, -1},
		{"a time's Max, written", func() error { return read(timeMax.Append(nil, late)) }, nil, datetime.ConstraintMax, -1},
		{"a date-time's ExclusiveMin, read", func() error { return read(dtAbove.Parse("2020-01-01T00:00:00Z")) }, nil,
			datetime.ConstraintExclusiveMin, -1},
		{"a duration's Max, read", func() error { return read(duMax.Parse("PT2H")) }, nil, datetime.ConstraintMax, -1},
		{"a duration's MultipleOf, written", func() error { return read(duMultiple.Append(nil, time.Second)) }, nil,
			datetime.ConstraintMultipleOf, -1},
		{"a period's Min, read", func() error { return read(peMin.Parse("P1M")) }, nil, datetime.ConstraintMin, -1},
		{"a period's MultipleOf, written", func() error { return read(peMultiple.Append(nil, datetime.NewPeriod(1))) },
			nil, datetime.ConstraintMultipleOf, -1},
	} {
		err := tc.lib()
		refusal, ok := err.(*datetime.ConstraintError)
		if !ok || refusal.Constraint != tc.constraint || refusal.Count != -1 || refusal.Bound != tc.bound {
			t.Errorf("%s: %#v, want %s of count -1 and bound %d", tc.name, err, tc.constraint, tc.bound)
			continue
		}
		if tc.hook == nil {
			continue
		}
		c := handed(t, tc.hook())
		got := int64(-2)
		switch c.method {
		case "FractionDigits":
			got = c.figures[0]
		case "Bound":
			got, _ = c.bound.(int64)
		}
		if got != refusal.Bound {
			t.Errorf("%s: the caller's %s was handed %v, and the library's error holds %d", tc.name, c.method, c, refusal.Bound)
		}
	}
}
