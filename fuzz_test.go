package datetime_test

import (
	"testing"

	datetime "github.com/ltr8-io/ltr8-datetime-go"
)

// FuzzRead asks every read of any bytes, holds the answers to the second reading and to each other,
// and reads again what it has written. A crasher is kept in testdata/fuzz, which go test runs.
func FuzzRead(f *testing.F) {
	for _, text := range []string{
		"", "2026-02-28", "2024-02-29", "2026-02-29", "0000-01-01", "9999-12-31", "10:00:00Z", "23:59:59.999999999+23:59",
		"23:59:60Z", "12:00:00-00:00", "12:00:00.1234567890Z", "2026-02-28T10:00:00Z", "2026-02-28t10:00:00z",
		"1990-12-31T23:59:60-08:00", "P1Y2M", "-P178956970Y8M", "P2147483648M", "P1DT2H3M4.5S", "-PT0.000000001S",
		"PT9223372036.854775807S", "PT9223372036.854775808S", "P2W", "P1W2D", "PT", "P", "-", "P1D", "PT1H1H", "PT1M1H",
		"2026-01-01\xff", "\xff", "P1Y\xe9", "2026-01-0é",
	} {
		f.Add(text, uint16(0), uint16(0), byte(0))
		f.Add(text, uint16(1), uint16(8), byte(3))
	}
	f.Fuzz(func(t *testing.T, text string, min, max uint16, set byte) {
		for _, r := range readers {
			ours, ok1 := r.ours(text)
			them, ok2 := r.them(text)
			if ok1 != ok2 || ours != them {
				t.Fatalf("%s %q: the library says %q, %v; the second reading says %q, %v", r.name, text, ours, ok1, them, ok2)
			}
			if validOf(r.name, text) != ok1 {
				t.Fatalf("%s %q: Valid and Parse part", r.name, text)
			}
			if !ok1 {
				if _, err := readError(r.name, text); err != nil {
					if p, ok := err.(*datetime.ParseError); ok && (p.Index < 0 || p.Index > len(text)) {
						t.Fatalf("%s %q: an index of %d", r.name, text, p.Index)
					}
				}
			}
		}
		// What is written is read again.
		if d, err := datetime.ParseDate(text); err == nil {
			if again, err := datetime.ParseDate(d.String()); err != nil || again != d {
				t.Fatalf("%q: %v, %v", text, again, err)
			}
		}
		if o, err := datetime.ParseOffsetTime(text); err == nil {
			if again, err := datetime.ParseOffsetTime(o.String()); err != nil || again != o {
				t.Fatalf("%q: %v, %v", text, again, err)
			}
		}
		if v, err := datetime.ParseDateTime(text); err == nil {
			written, err := datetime.DateTimeText(v)
			if err != nil {
				t.Fatalf("%q: %v", text, err)
			}
			again, err := datetime.ParseDateTime(written)
			if err != nil || !again.Equal(v) || again.Location() == datetime.UnknownOffset() != (v.Location() == datetime.UnknownOffset()) {
				t.Fatalf("%q: %v, %v", text, again, err)
			}
		}
		if d, err := datetime.ParseDuration(text); err == nil {
			written, err := datetime.DurationText(d)
			if err != nil {
				t.Fatalf("%q: %v", text, err)
			}
			if again, err := datetime.ParseDuration(written); err != nil || again != d {
				t.Fatalf("%q: %v, %v", text, again, err)
			}
		}
		if p, err := datetime.ParsePeriod(text); err == nil {
			if again, err := datetime.ParsePeriod(p.String()); err != nil || again != p {
				t.Fatalf("%q: %v, %v", text, again, err)
			}
		}
		// A parser of options for the spans: the length, judged first.
		var lo, hi *int
		low, high := 0, 64
		if set&1 != 0 {
			low = int(min)
			lo = &low
		}
		if set&2 != 0 {
			high = int(max)
			hi = &high
		}
		du, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: lo, MaxLength: hi})
		if makes := high >= 1 && high <= 512 && low >= 0 && low <= high; (err == nil) != makes {
			t.Fatalf("min %d, max %d: %v", low, high, err)
		}
		if err != nil {
			return
		}
		_, got := du.Parse(text)
		switch {
		case len(text) < low:
			if c, ok := got.(*datetime.ConstraintError); !ok || c.Constraint != datetime.ConstraintMinLength {
				t.Fatalf("%q: %v", text, got)
			}
		case len(text) > high:
			if c, ok := got.(*datetime.ConstraintError); !ok || c.Constraint != datetime.ConstraintMaxLength {
				t.Fatalf("%q: %v", text, got)
			}
		}
		if du.Valid(text) != (got == nil) {
			t.Fatalf("%q: Valid and Parse part", text)
		}
	})
}

func readError(format, text string) (any, error) {
	var err error
	switch format {
	case "date":
		_, err = datetime.ParseDate(text)
	case "time":
		_, err = datetime.ParseOffsetTime(text)
	case "date-time":
		_, err = datetime.ParseDateTime(text)
	case "duration":
		_, err = datetime.ParseDuration(text)
	default:
		_, err = datetime.ParsePeriod(text)
	}
	return nil, err
}

