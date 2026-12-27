package datetime_test

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// A message is compared whole, for each reason and each constraint, and quotes none of the text.
func TestMessages(t *testing.T) {
	for _, tc := range []struct {
		text string
		read func(string) error
		want string
	}{
		{"2026-0", func(s string) error { _, err := datetime.StandardDate.Parse(s); return err },
			"datetime: not a date: the text ends where the form goes on, at byte 6"},
		{"x026-01-01", func(s string) error { _, err := datetime.StandardDate.Parse(s); return err },
			"datetime: not a date: no digit where one belongs, at byte 0"},
		{"2026x01-01", func(s string) error { _, err := datetime.StandardDate.Parse(s); return err },
			"datetime: not a date: not the separator that belongs there, at byte 4"},
		{"2026-01-011", func(s string) error { _, err := datetime.StandardDate.Parse(s); return err },
			"datetime: not a date: a character after the form is complete, at byte 10"},
		{"2026-13-01", func(s string) error { _, err := datetime.StandardDate.Parse(s); return err },
			"datetime: not a date: a month outside 01 to 12, at byte 5"},
		{"2026-02-30", func(s string) error { _, err := datetime.StandardDate.Parse(s); return err },
			"datetime: not a date: a day that the month does not have, at byte 8"},
		{"10:00:00x", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: not a time: neither a fraction nor an offset where one belongs, at byte 8"},
		{"24:00:00Z", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: not a time: an hour past 23, at byte 0"},
		{"10:60:00Z", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: not a time: a minute past 59, at byte 3"},
		{"10:00:61Z", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: not a time: a second past 60, at byte 6"},
		{"10:00:60Z", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: not a time: a leap second, which this library refuses, at byte 6"},
		{"10:00:00+24:00", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: not a time: an offset hour past 23, at byte 9"},
		{"10:00:00+00:60", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: not a time: an offset minute past 59, at byte 12"},
		{"10:00:00.1234567890Z", func(s string) error { _, err := datetime.StandardTime.Parse(s); return err },
			"datetime: a time past a limit: a fraction of more than 9 digits, at byte 18"},
		{"2026-01-01t10:00", func(s string) error { _, err := datetime.StandardDateTime.Parse(s); return err },
			"datetime: not a date-time: the text ends where the form goes on, at byte 16"},
		{"2026-01-01x10:00:00Z", func(s string) error { _, err := datetime.StandardDateTime.Parse(s); return err },
			"datetime: not a date-time: not the separator that belongs there, at byte 10"},
		{"P1DT", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
			"datetime: not a duration: the text ends where the form goes on, at byte 4"},
		{"PT", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
			"datetime: not a duration: no component, at byte 2"},
		{"PT1M1H", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
			"datetime: not a duration: a designator out of order or repeated, at byte 5"},
		{"P1Y", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
			"datetime: not a duration: a component that the format does not hold, at byte 2"},
		{"P1X", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
			"datetime: not a duration: no designator where one belongs, at byte 2"},
		{"PT9223372036.854775808S", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
			"datetime: a duration past a limit: more than 2^63 - 1 nanoseconds, at byte 2"},
		{"PT1S1", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
			"datetime: not a duration: a character after the form is complete, at byte 4"},
		{"P2147483648M", func(s string) error { _, err := datetime.StandardPeriod.Parse(s); return err },
			"datetime: a period past a limit: more than 32 bits of months, at byte 1"},
		{"P1D", func(s string) error { _, err := datetime.StandardPeriod.Parse(s); return err },
			"datetime: not a period: a component that the format does not hold, at byte 2"},
		{"P", func(s string) error { _, err := datetime.StandardPeriod.Parse(s); return err },
			"datetime: not a period: no component, at byte 1"},
		{"P1Y2Y", func(s string) error { _, err := datetime.StandardPeriod.Parse(s); return err },
			"datetime: not a period: a designator out of order or repeated, at byte 4"},
		{"é", func(s string) error { _, err := datetime.StandardPeriod.Parse(s); return err },
			"datetime: not a period: no designator where one belongs, at byte 0"},
	} {
		err := tc.read(tc.text)
		if err == nil || err.Error() != tc.want {
			t.Errorf("%q: %v, want %q", tc.text, err, tc.want)
		}
	}
	// A reason that the library does not know is named by its text, and a value with no format by
	// the word value.
	if got := (&datetime.SyntaxError{Reason: "OTHER", Index: 3}).Error(); got != "datetime: not a value: OTHER, at byte 3" {
		t.Errorf("%q", got)
	}
}

func TestConstraintMessages(t *testing.T) {
	for c, want := range map[datetime.Constraint]string{
		datetime.ConstraintMinLength:      "datetime: the text is shorter than MinLength",
		datetime.ConstraintMaxLength:      "datetime: the text is longer than MaxLength",
		datetime.ConstraintFractionDigits: "datetime: the fraction is not a whole number of units of 10^-n seconds, n being FractionDigits",
		datetime.ConstraintMin:            "datetime: the value is before Min",
		datetime.ConstraintExclusiveMin:   "datetime: the value is not after ExclusiveMin",
		datetime.ConstraintMax:            "datetime: the value is after Max",
		datetime.ConstraintExclusiveMax:   "datetime: the value is not before ExclusiveMax",
		datetime.ConstraintMultipleOf:     "datetime: the magnitude is not a whole multiple of MultipleOf",
		"Other":                           "datetime: the text breaks Other",
	} {
		if got := (&datetime.ConstraintError{Constraint: c, Bound: -1}).Error(); got != want {
			t.Errorf("%s: %q, want %q", c, got, want)
		}
	}
	for r, want := range map[datetime.TextReason]string{
		datetime.TextReasonYear:          "datetime: the year is outside 0000 to 9999, which the form cannot write",
		datetime.TextReasonOffsetSeconds: "datetime: the offset holds seconds, which the form cannot write",
		datetime.TextReasonOffsetRange:   "datetime: the offset is 24 hours or more, which the form cannot write",
		datetime.TextReasonMagnitude:     "datetime: the duration is -2^63 nanoseconds, past the range of 2^63 - 1 either side of zero",
		"OTHER":                          "datetime: the value has no text: OTHER",
	} {
		if got := (&datetime.TextError{Reason: r}).Error(); got != want {
			t.Errorf("%s: %q, want %q", r, got, want)
		}
	}
	// The fields are spelled as the parameters of the functions that make the values.
	for field, want := range map[datetime.Field]string{
		datetime.FieldMonth: "month", datetime.FieldDay: "day", datetime.FieldHour: "hour",
		datetime.FieldMinute: "minute", datetime.FieldSecond: "second", datetime.FieldNanosecond: "nanosecond",
		datetime.FieldUnknownOffset: "unknownOffset", datetime.FieldYear: "year",
		datetime.FieldOffsetMinutes: "offsetMinutes",
	} {
		if string(field) != want {
			t.Errorf("%q, want %q", field, want)
		}
	}
	if got := (&datetime.SyntaxError{}).Error(); got != "datetime: not a value: no reason, at byte 0" {
		t.Errorf("the zero SyntaxError says %q", got)
	}
	for field, want := range map[datetime.Field]string{
		datetime.FieldYear:          "datetime: the year is outside what it can be",
		datetime.FieldOffsetMinutes: "datetime: the offsetMinutes is outside what it can be",
	} {
		if got := (&datetime.RangeError{Field: field}).Error(); got != want {
			t.Errorf("%s: %q, want %q", field, got, want)
		}
	}
}

// The names that the suite gives, and the text of each reason and each constraint, are the ones
// that the hub's contract states.
func TestTheNamesAreTheSuites(t *testing.T) {
	for reason, want := range map[datetime.Reason]string{
		datetime.ReasonDigit: "DIGIT", datetime.ReasonSeparator: "SEPARATOR", datetime.ReasonOffset: "OFFSET",
		datetime.ReasonEnd: "END", datetime.ReasonTrailing: "TRAILING",
		datetime.ReasonMonth: "MONTH", datetime.ReasonDay: "DAY", datetime.ReasonHour: "HOUR", datetime.ReasonMinute: "MINUTE",
		datetime.ReasonSecond: "SECOND", datetime.ReasonLeapSecond: "LEAP_SECOND", datetime.ReasonOffsetHour: "OFFSET_HOUR",
		datetime.ReasonOffsetMinute: "OFFSET_MINUTE", datetime.ReasonDesignator: "DESIGNATOR",
		datetime.ReasonComponent: "COMPONENT", datetime.ReasonOrder: "ORDER", datetime.ReasonEmpty: "EMPTY",
	} {
		if string(reason) != want {
			t.Errorf("%q, want %q", reason, want)
		}
	}
	for c, want := range map[datetime.Constraint]string{
		datetime.ConstraintMinLength: "min_length", datetime.ConstraintMaxLength: "max_length",
		datetime.ConstraintFractionDigits: "fraction_digits", datetime.ConstraintMin: "min",
		datetime.ConstraintExclusiveMin: "exclusive_min", datetime.ConstraintMax: "max",
		datetime.ConstraintExclusiveMax: "exclusive_max", datetime.ConstraintMultipleOf: "multiple_of",
	} {
		if camelOf(want) != string(c) {
			t.Errorf("%q is the suite's %q", c, want)
		}
	}
	for r, want := range map[datetime.TextReason]string{datetime.TextReasonYear: "YEAR", datetime.TextReasonOffsetSeconds: "OFFSET_SECONDS",
		datetime.TextReasonOffsetRange: "OFFSET_RANGE", datetime.TextReasonMagnitude: "MAGNITUDE"} {
		if string(r) != want {
			t.Errorf("%q, want %q", r, want)
		}
	}
}

func camelOf(name string) string { return camel(name) }

// No error holds the text or a value of it: its fields, its message and what a debugger or a log of
// the whole object prints say nothing of the text, whatever the text is.
func TestErrorsHoldNoText(t *testing.T) {
	const secret = "SECRET-é-2026"
	long := "P" + strings.Repeat("0", 100) + secret
	var errs []error
	read := func(err error) { errs = append(errs, err) }
	for _, text := range []string{secret, "2026-02-3" + secret, "10:00:00" + secret, "PT" + secret, "P1Y" + secret, long,
		"2026-01-01T10:00:00.12345678901" + secret, "PT\xff\xfe\xed\xa0\x80", "2026-\u20ac\U0001f600",
		strings.Repeat("\U0001f600", 70)} {
		_, err := datetime.StandardDate.Parse(text)
		read(err)
		_, err = datetime.StandardTime.Parse(text)
		read(err)
		_, err = datetime.StandardDateTime.Parse(text)
		read(err)
		_, err = datetime.StandardDuration.Parse(text)
		read(err)
		_, err = datetime.StandardPeriod.Parse(text)
		read(err)
	}
	// A length refused by an option, over characters of every width and octets that are no UTF-8.
	for _, text := range []string{secret, strings.Repeat("\u20ac", 9), strings.Repeat("\xed\xa0\x80", 3)} {
		du, _ := datetime.NewDurationFormat(datetime.DurationOptions{MaxLength: new(int64(8)), MinLength: new(int64(2))})
		_, err := du.Parse(text)
		read(err)
		pe, _ := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: new(int64(40))})
		_, err = pe.Parse(text)
		read(err)
		var p datetime.Period
		read(p.UnmarshalText([]byte(text)))
		var o datetime.OffsetTime
		read(o.UnmarshalText([]byte(text)))
		var dd datetime.Date
		read(dd.UnmarshalText([]byte(text)))
	}
	d, _ := datetime.StandardDate.Parse("2026-01-01")
	dp, _ := datetime.NewDateFormat(datetime.DateOptions{Min: &d})
	_, err := dp.Parse("2025-01-01")
	read(err)
	_, err = dateTimeText(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
	read(err)
	_, err = datetime.NewDate(10, 2, 31)
	read(err)
	for _, err := range errs {
		if err == nil {
			t.Fatal("a read of the secret is read")
		}
		for _, shown := range []string{err.Error(), fmt.Sprintf("%v", err), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err),
			fmt.Sprintf("%s", err), fmt.Sprintf("%q", err)} {
			for _, part := range []string{"SECRET", "é", "2026", "10:00", "U+", "\u20ac", "\U0001f600", "\\x", "\xed", "\xff"} {
				if strings.Contains(shown, part) {
					t.Errorf("%q holds %q", shown, part)
				}
			}
		}
		// The fields: a reason, an index and a name that is one of five, or a reason and no other
		// text.
		typ := reflect.TypeOf(err).Elem()
		for i := range typ.NumField() {
			field := typ.Field(i)
			switch field.Type.Kind() {
			case reflect.Int, reflect.Int64:
			case reflect.String:
				value := reflect.ValueOf(err).Elem().Field(i).String()
				if len(value) > 20 {
					t.Errorf("%T.%s holds %q", err, field.Name, value)
				}
			default:
				t.Errorf("%T.%s is a %s", err, field.Name, field.Type)
			}
		}
		if errors.Unwrap(err) != nil {
			t.Errorf("%T wraps %v", err, errors.Unwrap(err))
		}
	}
}

// A refusal is the *SyntaxError or the *ConstraintError itself, never wrapped, so that a type
// assertion finds it, and so does errors.As.
func TestErrorsAreFoundByType(t *testing.T) {
	_, err := datetime.StandardDate.Parse("x")
	if _, ok := err.(*datetime.SyntaxError); !ok {
		t.Errorf("%T", err)
	}
	if p, ok := errors.AsType[*datetime.SyntaxError](err); !ok || p.Reason != datetime.ReasonDigit || p.Index != 0 {
		t.Errorf("%v", err)
	}
	_, err = datetime.StandardDuration.Parse(strings.Repeat("P", 65))
	if _, ok := err.(*datetime.ConstraintError); !ok {
		t.Errorf("%T", err)
	}
	_, err = dateTimeText(time.Time{}.AddDate(20000, 0, 0))
	if _, ok := err.(*datetime.TextError); !ok {
		t.Errorf("%T", err)
	}
	_, err = datetime.NewDate(1, 1, 99)
	if _, ok := err.(*datetime.RangeError); !ok {
		t.Errorf("%T", err)
	}
}

// The reasons of the three limits as the tests that ask a text's reason name them: each is the
// text of a [datetime.Limit], in the Reason type that those tests compare.
const (
	reasonFractionLength = datetime.Reason(datetime.LimitFractionLength)
	reasonMagnitude      = datetime.Reason(datetime.LimitMagnitude)
	reasonMonthsRange    = datetime.Reason(datetime.LimitMonthsRange)
)

// readRefusal is the reason and the index of a refusal of a text for its form or for a limit, which
// are the two that a reason names.
func readRefusal(err error) (datetime.Reason, int, bool) {
	switch e := err.(type) {
	case *datetime.SyntaxError:
		return e.Reason, e.Index, true
	case *datetime.LimitError:
		return datetime.Reason(e.Limit), e.Index, true
	}
	return "", 0, false
}

// A Limit's text is the suite's, and its error holds the limit, its figure and its index.
func TestTheLimitsAreTheSuites(t *testing.T) {
	for limit, want := range map[datetime.Limit]string{
		datetime.LimitFractionLength: "FRACTION_LENGTH", datetime.LimitMagnitude: "MAGNITUDE",
		datetime.LimitMonthsRange: "MONTHS_RANGE",
	} {
		if string(limit) != want {
			t.Errorf("%q, want %q", limit, want)
		}
	}
	for _, tc := range []struct {
		read  func() error
		limit datetime.Limit
		bound int64
		index int
	}{
		{func() error { _, err := datetime.StandardTime.Parse("10:00:00.1234567890Z"); return err },
			datetime.LimitFractionLength, 9, 18},
		{func() error { _, err := datetime.StandardDuration.Parse("PT9223372036854775808S"); return err },
			datetime.LimitMagnitude, math.MaxInt64, 2},
		{func() error { _, err := datetime.StandardPeriod.Parse("P2147483648M"); return err },
			datetime.LimitMonthsRange, math.MaxInt32, 1},
		{func() error { _, err := datetime.StandardPeriod.Parse("-P2147483649M"); return err },
			datetime.LimitMonthsRange, math.MinInt32, 2},
	} {
		err := tc.read()
		var limit *datetime.LimitError
		if !errors.As(err, &limit) || limit.Limit != tc.limit || limit.Bound != tc.bound || limit.Index != tc.index {
			t.Errorf("%v: %+v, want %s, %d, %d", err, limit, tc.limit, tc.bound, tc.index)
			continue
		}
		var parser datetime.ParserError
		if !errors.As(err, &parser) || parser != error(limit) {
			t.Errorf("%v is no ParserError", err)
		}
	}
}

// Every refusal of a read is a ParserError, and a ConstraintError holds its length's bound, -1 for
// any other option; a writer's refusal is none.
func TestParserErrorAndBound(t *testing.T) {
	for _, err := range []error{second(datetime.StandardDate.Parse("x")), second(datetime.StandardDuration.Parse("PT9223372036854775808S")),
		second(datetime.StandardDuration.Parse(strings.Repeat("P", 65)))} {
		var parser datetime.ParserError
		if !errors.As(err, &parser) {
			t.Errorf("%v is no ParserError", err)
		}
	}
	var text datetime.ParserError
	if errors.As(&datetime.TextError{}, &text) || errors.As(&datetime.RangeError{}, &text) {
		t.Error("a writer's or a field's refusal is a ParserError")
	}
	long, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(3)), MaxLength: new(int64(10))})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]int64{"P": 3, "PT" + strings.Repeat("0", 20) + "1S": 10} {
		var c *datetime.ConstraintError
		if _, err := long.Parse(text); !errors.As(err, &c) || c.Bound != want {
			t.Errorf("%.12q: %v, want Bound %d", text, c, want)
		}
	}
	other, err := datetime.NewDurationFormat(datetime.DurationOptions{MultipleOf: new(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	var c *datetime.ConstraintError
	if _, err := other.Parse("PT1S"); !errors.As(err, &c) || c.Bound != -1 {
		t.Errorf("%v, want Bound -1", c)
	}
}

func second[T any](_ T, err error) error { return err }
