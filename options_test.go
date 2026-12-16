package datetime_test

import (
	"fmt"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

func date(t *testing.T, s string) *datetime.Date {
	t.Helper()
	d, err := datetime.ParseDate(s)
	must(t, err)
	return &d
}

func clock(t *testing.T, s string) *datetime.OffsetTime {
	t.Helper()
	o, err := datetime.ParseOffsetTime(s)
	must(t, err)
	return &o
}

func instantOf(t *testing.T, s string) *time.Time {
	t.Helper()
	v, err := datetime.ParseDateTime(s)
	must(t, err)
	return &v
}

func span(t *testing.T, s string) *time.Duration {
	t.Helper()
	d, err := datetime.ParseDuration(s)
	must(t, err)
	return &d
}

func period(t *testing.T, s string) *datetime.Period {
	t.Helper()
	p, err := datetime.ParsePeriod(s)
	must(t, err)
	return &p
}

// Options that admit nothing make no parser, each rule broken alone, and each message is compared
// whole. The parser beside the error is the zero one, whatever options came before the refused one.
func TestOptions(t *testing.T) {
	d1, d2 := date(t, "2026-01-01"), date(t, "2026-06-01")
	t1, t2 := clock(t, "09:00:00Z"), clock(t, "17:00:00Z")
	i1, i2 := instantOf(t, "2026-01-01T00:00:00Z"), instantOf(t, "2026-06-01T00:00:00Z")
	s1, s2 := span(t, "PT1H"), span(t, "PT2H")
	p1, p2 := period(t, "P1M"), period(t, "P2M")
	zeroSpan := time.Duration(0)
	negativeSpan := -time.Second
	zeroPeriod := datetime.NewPeriod(0)
	negativePeriod := datetime.NewPeriod(-1)
	const (
		minAndExclusive = "datetime: Min and ExclusiveMin are both set"
		maxAndExclusive = "datetime: Max and ExclusiveMax are both set"
		order           = "datetime: the lower bound is after the upper, or at it where one is exclusive"
	)
	type tc struct {
		name string
		make func() error
		want string
	}
	for _, c := range []tc{
		{"date, Min and ExclusiveMin", func() error {
			_, err := datetime.NewDateParser(datetime.DateOptions{Min: d1, ExclusiveMin: d1})
			return err
		}, minAndExclusive},
		{"date, Max and ExclusiveMax", func() error {
			_, err := datetime.NewDateParser(datetime.DateOptions{Max: d1, ExclusiveMax: d1})
			return err
		}, maxAndExclusive},
		{"date, Min after Max", func() error {
			_, err := datetime.NewDateParser(datetime.DateOptions{Min: d2, Max: d1})
			return err
		}, order},
		{"date, Min at ExclusiveMax", func() error {
			_, err := datetime.NewDateParser(datetime.DateOptions{Min: d1, ExclusiveMax: d1})
			return err
		}, order},
		{"date, ExclusiveMin at Max", func() error {
			_, err := datetime.NewDateParser(datetime.DateOptions{ExclusiveMin: d1, Max: d1})
			return err
		}, order},
		{"date, ExclusiveMin at ExclusiveMax", func() error {
			_, err := datetime.NewDateParser(datetime.DateOptions{ExclusiveMin: d1, ExclusiveMax: d1})
			return err
		}, order},
		{"time, a FractionDigits of -1", func() error {
			_, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: new(-1)})
			return err
		}, "datetime: FractionDigits is -1, outside 0 to 9"},
		{"time, a FractionDigits of 10", func() error {
			_, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: new(10)})
			return err
		}, "datetime: FractionDigits is 10, outside 0 to 9"},
		{"time, Min after Max", func() error {
			_, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{Min: t2, Max: t1})
			return err
		}, order},
		{"time, Min and Max level and one exclusive, which differ as written", func() error {
			_, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{Min: clock(t, "10:00:00Z"),
				ExclusiveMax: clock(t, "11:00:00+01:00")})
			return err
		}, order},
		{"time, Min and ExclusiveMin", func() error {
			_, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{Min: t1, ExclusiveMin: t1})
			return err
		}, minAndExclusive},
		{"time, Max and ExclusiveMax", func() error {
			_, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{Max: t1, ExclusiveMax: t1})
			return err
		}, maxAndExclusive},
		{"date-time, a FractionDigits of 10", func() error {
			_, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{FractionDigits: new(10)})
			return err
		}, "datetime: FractionDigits is 10, outside 0 to 9"},
		{"date-time, a FractionDigits of -2", func() error {
			_, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{FractionDigits: new(-2)})
			return err
		}, "datetime: FractionDigits is -2, outside 0 to 9"},
		{"date-time, Min after Max", func() error {
			_, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{Min: i2, Max: i1})
			return err
		}, order},
		{"date-time, level bounds in two offsets, one exclusive", func() error {
			_, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{ExclusiveMin: instantOf(t, "2026-01-01T01:00:00+01:00"),
				Max: instantOf(t, "2026-01-01T00:00:00Z")})
			return err
		}, order},
		{"date-time, Min and ExclusiveMin", func() error {
			_, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{Min: i1, ExclusiveMin: i1})
			return err
		}, minAndExclusive},
		{"date-time, Max and ExclusiveMax", func() error {
			_, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{Max: i1, ExclusiveMax: i1})
			return err
		}, maxAndExclusive},
		{"duration, a MinLength of -1", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: new(-1)})
			return err
		}, "datetime: MinLength is -1, below 0"},
		{"duration, a MaxLength of 0", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(0)})
			return err
		}, "datetime: MaxLength is 0, outside 1 to 512"},
		{"duration, a MaxLength of -1", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(-1)})
			return err
		}, "datetime: MaxLength is -1, outside 1 to 512"},
		{"duration, a MaxLength of 513", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(513)})
			return err
		}, "datetime: MaxLength is 513, outside 1 to 512"},
		{"duration, a MinLength above the MaxLength", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: new(9), MaxLength: new(8)})
			return err
		}, "datetime: MinLength is 9, above the MaxLength, 8"},
		{"duration, a MinLength above the default MaxLength", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: new(65)})
			return err
		}, "datetime: MinLength is 65, above the MaxLength, 64"},
		{"duration, a FractionDigits of 10", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{FractionDigits: new(10)})
			return err
		}, "datetime: FractionDigits is 10, outside 0 to 9"},
		{"duration, a FractionDigits of -1", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{FractionDigits: new(-1)})
			return err
		}, "datetime: FractionDigits is -1, outside 0 to 9"},
		{"duration, a MultipleOf of 0", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MultipleOf: &zeroSpan})
			return err
		}, "datetime: MultipleOf is 0 nanoseconds, not above 0"},
		{"duration, a MultipleOf below 0", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{MultipleOf: &negativeSpan})
			return err
		}, "datetime: MultipleOf is -1000000000 nanoseconds, not above 0"},
		{"duration, Min after Max", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{Min: s2, Max: s1})
			return err
		}, order},
		{"duration, Min and ExclusiveMin", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{Min: s1, ExclusiveMin: s1})
			return err
		}, minAndExclusive},
		{"duration, Max and ExclusiveMax", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{Max: s1, ExclusiveMax: s1})
			return err
		}, maxAndExclusive},
		{"duration, ExclusiveMin at ExclusiveMax", func() error {
			_, err := datetime.NewDurationParser(datetime.DurationOptions{ExclusiveMin: s1, ExclusiveMax: s1})
			return err
		}, order},
		{"period, a MinLength of -1", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{MinLength: new(-1)})
			return err
		}, "datetime: MinLength is -1, below 0"},
		{"period, a MaxLength of 513", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{MaxLength: new(513)})
			return err
		}, "datetime: MaxLength is 513, outside 1 to 512"},
		{"period, a MaxLength of 0", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{MaxLength: new(0)})
			return err
		}, "datetime: MaxLength is 0, outside 1 to 512"},
		{"period, a MinLength above the MaxLength", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{MinLength: new(100), MaxLength: new(99)})
			return err
		}, "datetime: MinLength is 100, above the MaxLength, 99"},
		{"period, a MultipleOf of 0 months", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{MultipleOf: &zeroPeriod})
			return err
		}, "datetime: MultipleOf is 0 months, not above 0"},
		{"period, a MultipleOf below 0 months", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{MultipleOf: &negativePeriod})
			return err
		}, "datetime: MultipleOf is -1 months, not above 0"},
		{"period, Min after Max", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{Min: p2, Max: p1})
			return err
		}, order},
		{"period, Min and ExclusiveMin", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{Min: p1, ExclusiveMin: p1})
			return err
		}, minAndExclusive},
		{"period, Max and ExclusiveMax", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{Max: p1, ExclusiveMax: p1})
			return err
		}, maxAndExclusive},
		{"period, Min at ExclusiveMax", func() error {
			_, err := datetime.NewPeriodParser(datetime.PeriodOptions{Min: p1, ExclusiveMax: p1})
			return err
		}, order},
	} {
		if err := c.make(); err == nil || err.Error() != c.want {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

// What a parser admits: each option at its bound and either side of it, in each format.
func TestWhatTheOptionsAdmit(t *testing.T) {
	type read struct {
		text  string
		ok    bool
		which datetime.Constraint
	}
	check := func(name string, valid func(string) bool, parse func(string) error, reads []read) {
		t.Helper()
		for _, r := range reads {
			err := parse(r.text)
			if (err == nil) != r.ok || valid(r.text) != r.ok {
				t.Errorf("%s: %q: %v, Valid %v, want admitted %v", name, r.text, err, valid(r.text), r.ok)
				continue
			}
			if !r.ok && r.which == "" {
				if _, _, ok := readRefusal(err); !ok {
					t.Errorf("%s: %q: %T %v, want a *SyntaxError or a *LimitError", name, r.text, err, err)
				}
			} else if !r.ok {
				c, ok := err.(*datetime.ConstraintError)
				if !ok || c.Constraint != r.which {
					t.Errorf("%s: %q: %v, want %s", name, r.text, err, r.which)
				}
			}
		}
	}
	dp, err := datetime.NewDateParser(datetime.DateOptions{Min: date(t, "2026-01-01"), Max: date(t, "2026-12-31")})
	must(t, err)
	check("date min and max", dp.Valid, func(s string) error { _, err := dp.Parse(s); return err }, []read{
		{"2025-12-31", false, datetime.ConstraintMin}, {"2026-01-01", true, ""}, {"2026-12-31", true, ""},
		{"2027-01-01", false, datetime.ConstraintMax},
	})
	dx, err := datetime.NewDateParser(datetime.DateOptions{ExclusiveMin: date(t, "2026-01-01"), ExclusiveMax: date(t, "2026-01-03")})
	must(t, err)
	check("date exclusive", dx.Valid, func(s string) error { _, err := dx.Parse(s); return err }, []read{
		{"2026-01-01", false, datetime.ConstraintExclusiveMin}, {"2026-01-02", true, ""},
		{"2026-01-03", false, datetime.ConstraintExclusiveMax}, {"2026-13-01", false, ""},
	})
	// A month of year 0000 and the years beyond the form: the bounds are of the calendar.
	dz, err := datetime.NewDateParser(datetime.DateOptions{Min: date(t, "0000-02-29")})
	must(t, err)
	check("date year 0000", dz.Valid, func(s string) error { _, err := dz.Parse(s); return err }, []read{
		{"0000-02-28", false, datetime.ConstraintMin}, {"0000-02-29", true, ""}, {"0000-03-01", true, ""},
	})

	tp, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: new(3), Min: clock(t, "09:00:00Z"),
		Max: clock(t, "17:00:00Z")})
	must(t, err)
	check("time", tp.Valid, func(s string) error { _, err := tp.Parse(s); return err }, []read{
		{"12:00:00.123Z", true, ""}, {"12:00:00.1234Z", false, datetime.ConstraintFractionDigits},
		{"12:00:00.1230Z", true, ""}, {"12:00:00.0000001Z", false, datetime.ConstraintFractionDigits},
		{"08:59:59Z", false, datetime.ConstraintMin}, {"09:00:00Z", true, ""}, {"17:00:00Z", true, ""},
		{"17:00:00.001Z", false, datetime.ConstraintMax}, {"10:00:00+01:00", true, ""}, {"10:00:00-00:00", true, ""},
		{"18:00:00+01:00", true, ""}, {"01:00:00+02:00", false, datetime.ConstraintMax},
	})
	// The order is the time of day at UTC, modulo a day, so a time that an offset carries into
	// another day is where the offset puts it.
	wrap, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{Max: clock(t, "01:00:00Z")})
	must(t, err)
	check("time over midnight", wrap.Valid, func(s string) error { _, err := wrap.Parse(s); return err }, []read{
		{"00:00:00+23:59", true, ""}, {"00:00:00-23:59", false, datetime.ConstraintMax}, {"02:00:00+01:00", true, ""},
		{"01:00:00Z", true, ""}, {"01:00:00.000000001Z", false, datetime.ConstraintMax},
	})
	f0, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: new(0)})
	must(t, err)
	check("time, no fraction", f0.Valid, func(s string) error { _, err := f0.Parse(s); return err }, []read{
		{"12:00:00Z", true, ""}, {"12:00:00.0Z", true, ""}, {"12:00:00.000000000Z", true, ""},
		{"12:00:00.000000001Z", false, datetime.ConstraintFractionDigits},
	})
	f9, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: new(9)})
	must(t, err)
	check("time, nine places", f9.Valid, func(s string) error { _, err := f9.Parse(s); return err }, []read{
		{"12:00:00.123456789Z", true, ""}, {"12:00:00.1234567890Z", false, ""}, // A tenth digit is refused by the read.
	})

	dtp, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{FractionDigits: new(0),
		Min: instantOf(t, "0000-01-01T00:00:00Z"), ExclusiveMax: instantOf(t, "9999-12-31T23:59:59Z")})
	must(t, err)
	check("date-time", dtp.Valid, func(s string) error { _, err := dtp.Parse(s); return err }, []read{
		{"0000-01-01T00:00:00Z", true, ""}, {"0000-01-01T00:00:00+00:01", false, datetime.ConstraintMin},
		{"0000-01-01T00:00:00-00:01", true, ""}, {"9999-12-31T23:59:59Z", false, datetime.ConstraintExclusiveMax},
		{"9999-12-31T23:59:58Z", true, ""}, {"9999-12-31T23:59:59-00:01", false, datetime.ConstraintExclusiveMax},
		{"9999-12-31T23:59:59+00:01", true, ""}, {"2026-01-01T00:00:00.5Z", false, datetime.ConstraintFractionDigits},
	})

	dup, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: new(4), MaxLength: new(8),
		FractionDigits: new(1), Min: span(t, "PT1S"), ExclusiveMax: span(t, "PT1H"), MultipleOf: span(t, "PT0.5S")})
	must(t, err)
	check("duration", dup.Valid, func(s string) error { _, err := dup.Parse(s); return err }, []read{
		{"PT1S", true, ""}, {"P1D", false, datetime.ConstraintMinLength}, {"PT0S", false, datetime.ConstraintMin},
		{"PT1.5S", true, ""}, {"PT1.25S", false, datetime.ConstraintFractionDigits}, {"PT30M", true, ""},
		{"PT59M59S", true, ""}, {"PT59M59.5S", false, datetime.ConstraintMaxLength}, {"PT1H", false, datetime.ConstraintExclusiveMax},
		{"PT01H", false, datetime.ConstraintExclusiveMax}, {"PT000001H", false, datetime.ConstraintMaxLength},
		{"PT00001H", false, datetime.ConstraintExclusiveMax}, {"-PT1S", false, datetime.ConstraintMin},
		{"PT0.3S", false, datetime.ConstraintMin}, {"PT2.3S", false, datetime.ConstraintMultipleOf},
		{"PT1M0S", true, ""}, {"P0DT1S", true, ""}, {"PT1.05S", false, datetime.ConstraintFractionDigits},
		{"PT1.00S", true, ""}, {"PT2.05S", false, datetime.ConstraintFractionDigits}, {"PT.5S", false, ""},
		{"PT0.0S", false, datetime.ConstraintMin},
	})
	multiple, err := datetime.NewDurationParser(datetime.DurationOptions{MultipleOf: span(t, "PT5M")})
	must(t, err)
	check("duration, a multiple, either sign", multiple.Valid, func(s string) error { _, err := multiple.Parse(s); return err }, []read{
		{"PT5M", true, ""}, {"-PT5M", true, ""}, {"PT0S", true, ""}, {"-PT10M", true, ""}, {"PT6M", false, datetime.ConstraintMultipleOf},
		{"-PT6M", false, datetime.ConstraintMultipleOf}, {"PT1S", false, datetime.ConstraintMultipleOf},
	})

	pp, err := datetime.NewPeriodParser(datetime.PeriodOptions{MinLength: new(3), MaxLength: new(6),
		Min: period(t, "-P1Y"), ExclusiveMax: period(t, "P2Y"), MultipleOf: period(t, "P3M")})
	must(t, err)
	check("period", pp.Valid, func(s string) error { _, err := pp.Parse(s); return err }, []read{
		{"P3M", true, ""}, {"P0M", true, ""}, {"-P1Y", true, ""}, {"-P15M", false, datetime.ConstraintMin},
		{"P1Y9M", true, ""}, {"P2Y", false, datetime.ConstraintExclusiveMax}, {"P2M", false, datetime.ConstraintMultipleOf},
		{"P1", false, datetime.ConstraintMinLength}, {"P1Y6M00", false, datetime.ConstraintMaxLength}, {"P01Y", true, ""},
		{"P0001Y", true, ""}, {"P00001Y", false, datetime.ConstraintMaxLength}, {"P1Y1X", false, ""},
	})
}

// A 0 is a number that a caller sets, and is not the same as a field that is left out.
func TestAZeroIsSet(t *testing.T) {
	p, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: new(0)})
	must(t, err)
	if p.Valid("") || !p.Valid("PT1S") {
		t.Error("a MinLength of 0 changes the read")
	}
	f, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: new(0)})
	must(t, err)
	if f.Valid("12:00:00.5Z") || !f.Valid("12:00:00Z") {
		t.Error("a FractionDigits of 0 is taken for none")
	}
	zero := datetime.NewPeriod(0)
	pz, err := datetime.NewPeriodParser(datetime.PeriodOptions{Max: &zero})
	must(t, err)
	if !pz.Valid("P0M") || pz.Valid("P1M") || !pz.Valid("-P1M") {
		t.Error("a Max of P0M is taken for none")
	}
	midnight := clock(t, "00:00:00Z")
	tz, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{Max: midnight})
	must(t, err)
	if !tz.Valid("00:00:00Z") || tz.Valid("00:00:00.1Z") {
		t.Error("a Max of 00:00:00Z is taken for none")
	}
	zeroSpan := time.Duration(0)
	dz, err := datetime.NewDurationParser(datetime.DurationOptions{Max: &zeroSpan})
	must(t, err)
	if !dz.Valid("PT0S") || dz.Valid("PT1S") || !dz.Valid("-PT1S") {
		t.Error("a Max of 0 is taken for none")
	}
}

// The zero parser admits what the parser of no option does, and is the value beside an error.
func TestTheParserBesideARefusalIsTheZeroOne(t *testing.T) {
	d0, err := datetime.NewDateParser(datetime.DateOptions{})
	must(t, err)
	if d0 != (datetime.DateParser{}) {
		t.Error("the parser of no option is not the zero one")
	}
	if p, err := datetime.NewDateParser(datetime.DateOptions{Min: date(t, "2026-02-01"), Max: date(t, "2026-01-01")}); err == nil ||
		p != (datetime.DateParser{}) {
		t.Errorf("the parser beside an error is %v", p)
	}
	if p, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: new(3), Min: clock(t, "10:00:00Z"),
		Max: clock(t, "09:00:00Z")}); err == nil || p != (datetime.OffsetTimeParser{}) {
		t.Errorf("the parser beside an error is %v", p)
	}
	if p, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{FractionDigits: new(3), Min: instantOf(t, "2026-02-01T00:00:00Z"),
		Max: instantOf(t, "2026-01-01T00:00:00Z")}); err == nil || p != (datetime.DateTimeParser{}) {
		t.Errorf("the parser beside an error is %v", p)
	}
	if p, err := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(512), FractionDigits: new(3),
		MinLength: new(-1)}); err == nil || p != (datetime.DurationParser{}) {
		t.Errorf("the parser beside an error is %v", p)
	}
	if p, err := datetime.NewPeriodParser(datetime.PeriodOptions{MaxLength: new(512), MinLength: new(600)}); err == nil ||
		p != (datetime.PeriodParser{}) {
		t.Errorf("the parser beside an error is %v", p)
	}
	// Each zero parser reads as the function does.
	for _, text := range []string{"2026-01-31", "2026-02-30", ""} {
		_, e1 := datetime.ParseDate(text)
		_, e2 := datetime.DateParser{}.Parse(text)
		if fmt.Sprint(e1) != fmt.Sprint(e2) {
			t.Errorf("%q: %v, %v", text, e1, e2)
		}
	}
	// The default is 64 code points and the upper bound 512, for each.
	long := "P" + repeat("0", 61) + "1M"
	if len(long) != 64 || !datetime.ValidPeriod(long) || datetime.ValidPeriod(long+"") && datetime.ValidPeriod("P"+repeat("0", 62)+"1M") {
		t.Error("the default length of a period is not 64")
	}
}

func repeat(s string, n int) string {
	b := make([]byte, 0, len(s)*n)
	for range n {
		b = append(b, s...)
	}
	return string(b)
}

// The default and the upper bound are 64 and 512 octets, and one octet more is refused, for a
// duration and a period, for the functions, the zero parser and a parser of options.
func TestTheDefaultAndTheUpperBound(t *testing.T) {
	for _, tc := range []struct {
		unit, tail string
		valid      func(string) bool
		parse      func(string) error
		raise      func(max int) (func(string) bool, func(string) error)
	}{
		{"S", "5S", datetime.ValidDuration, func(s string) error { _, err := datetime.ParseDuration(s); return err },
			func(max int) (func(string) bool, func(string) error) {
				p, err := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(max)})
				if err != nil {
					t.Fatal(err)
				}
				return p.Valid, func(s string) error { _, err := p.Parse(s); return err }
			}},
		{"M", "5M", datetime.ValidPeriod, func(s string) error { _, err := datetime.ParsePeriod(s); return err },
			func(max int) (func(string) bool, func(string) error) {
				p, err := datetime.NewPeriodParser(datetime.PeriodOptions{MaxLength: new(max)})
				if err != nil {
					t.Fatal(err)
				}
				return p.Valid, func(s string) error { _, err := p.Parse(s); return err }
			}},
	} {
		prefix := "P"
		if tc.unit == "S" {
			prefix = "PT"
		}
		of := func(n int) string { return prefix + repeat("0", n-len(prefix)-len(tc.tail)) + tc.tail }
		if !tc.valid(of(64)) || tc.valid(of(65)) {
			t.Errorf("%s: the default is not 64", tc.unit)
		}
		if err := tc.parse(of(65)); err == nil || err.Error() != "datetime: the text is longer than MaxLength, 64 code points" {
			t.Errorf("%s: %v", tc.unit, err)
		}
		valid, parse := tc.raise(512)
		if !valid(of(512)) || valid(of(513)) || parse(of(512)) != nil {
			t.Errorf("%s: the upper bound is not 512", tc.unit)
		}
		if c, ok := parse(of(513)).(*datetime.ConstraintError); !ok || c.Constraint != datetime.ConstraintMaxLength {
			t.Errorf("%s: %v", tc.unit, parse(of(513)))
		}
		valid, _ = tc.raise(64)
		if !valid(of(64)) || valid(of(65)) {
			t.Errorf("%s: a MaxLength of 64 is not the default", tc.unit)
		}
		valid, _ = tc.raise(1)
		if valid(of(64)) {
			t.Errorf("%s: a MaxLength of 1", tc.unit)
		}
	}
}

// A bound that holds a monotonic clock reading is compared by its wall clock, as the text of a
// date-time has none, so a bound made by time.Now admits what its wall time admits.
func TestAMonotonicReadingIsIgnored(t *testing.T) {
	now := time.Now()
	if now.String() == now.Round(0).String() {
		t.Fatal("time.Now holds no monotonic reading, and this test asks for one")
	}
	atNow, err := datetime.DateTimeText(now)
	must(t, err)
	later, err := datetime.DateTimeText(now.Add(time.Second))
	must(t, err)
	p, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{Max: &now})
	must(t, err)
	if !p.Valid(atNow) || p.Valid(later) {
		t.Errorf("a Max of time.Now: %q is %v, %q is %v", atNow, p.Valid(atNow), later, p.Valid(later))
	}
	if c, bad := p.Violation(now.Add(time.Second)); !bad || c != datetime.ConstraintMax {
		t.Errorf("%v, %v", c, bad)
	}
	if _, bad := p.Violation(now.Add(-time.Hour)); bad {
		t.Error("an hour before now is after it")
	}
}

// A parser keeps none of the caller's pointers: a value that the caller changes afterwards changes
// no bound, and a parser that is copied reads as the one it was copied from.
func TestNothingOfTheCallerIsKept(t *testing.T) {
	d := *date(t, "2026-06-01")
	later := *date(t, "2026-12-31")
	p, err := datetime.NewDateParser(datetime.DateOptions{Min: &d, Max: &later})
	must(t, err)
	d, later = *date(t, "2000-01-01"), *date(t, "2000-01-02")
	if p.Valid("2000-01-01") || !p.Valid("2026-06-01") || !p.Valid("2026-12-31") || p.Valid("2027-01-01") {
		t.Error("the bounds followed the caller's values")
	}
	min, max := 4, 8
	zero := datetime.NewPeriod(3)
	pp, err := datetime.NewPeriodParser(datetime.PeriodOptions{MinLength: &min, MaxLength: &max, MultipleOf: &zero})
	must(t, err)
	min, max = 0, 512
	zero = datetime.NewPeriod(5)
	if pp.Valid("P3M") || pp.Valid("P"+repeat("0", 8)+"3M") || !pp.Valid("P003M") || pp.Valid("P5M") {
		t.Error("the options followed the caller's values")
	}
	copied := pp
	if copied != pp || copied.Valid("P006M") != pp.Valid("P006M") {
		t.Error("a copy of a parser reads otherwise")
	}
}

// Two parsers of the same reading are ==, whether an option was left out or given at its default.
func TestParsersOfTheSameReadingAreEqual(t *testing.T) {
	must2 := func(p any, err error) any { must(t, err); return p }
	nine, sixtyFour, zero := new(9), new(64), new(0)
	span, month := time.Duration(1), datetime.NewPeriod(1)
	for _, tc := range []struct {
		name string
		a, b any
	}{
		{"date", must2(datetime.NewDateParser(datetime.DateOptions{})), must2(datetime.NewDateParser(datetime.DateOptions{}))},
		{"time", must2(datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{})),
			must2(datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{FractionDigits: nine}))},
		{"date-time", must2(datetime.NewDateTimeParser(datetime.DateTimeOptions{})),
			must2(datetime.NewDateTimeParser(datetime.DateTimeOptions{FractionDigits: nine}))},
		{"duration digits", must2(datetime.NewDurationParser(datetime.DurationOptions{})),
			must2(datetime.NewDurationParser(datetime.DurationOptions{FractionDigits: nine}))},
		{"duration length", must2(datetime.NewDurationParser(datetime.DurationOptions{})),
			must2(datetime.NewDurationParser(datetime.DurationOptions{MaxLength: sixtyFour}))},
		{"duration min length", must2(datetime.NewDurationParser(datetime.DurationOptions{})),
			must2(datetime.NewDurationParser(datetime.DurationOptions{MinLength: zero}))},
		{"duration multiple", must2(datetime.NewDurationParser(datetime.DurationOptions{})),
			must2(datetime.NewDurationParser(datetime.DurationOptions{MultipleOf: &span}))},
		{"period length", must2(datetime.NewPeriodParser(datetime.PeriodOptions{})),
			must2(datetime.NewPeriodParser(datetime.PeriodOptions{MaxLength: sixtyFour}))},
		{"period multiple", must2(datetime.NewPeriodParser(datetime.PeriodOptions{})),
			must2(datetime.NewPeriodParser(datetime.PeriodOptions{MultipleOf: &month}))},
	} {
		if tc.a != tc.b {
			t.Errorf("%s: %+v is not %+v", tc.name, tc.a, tc.b)
		}
	}
	// A different reading is not equal.
	a, _ := datetime.NewDurationParser(datetime.DurationOptions{})
	b, _ := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(65)})
	c, _ := datetime.NewDurationParser(datetime.DurationOptions{FractionDigits: new(8)})
	if a == b || a == c || b == c {
		t.Error("parsers of different readings are ==")
	}
}
