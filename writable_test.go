package datetime_test

import (
	"errors"
	"math"
	"strconv"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// Each check of a write answers what its write does under MinLength and MaxLength: Writable,
// WritableNanoseconds, WritableMonths, WritableSeconds and WritableString each admit exactly what
// Append, AppendNanoseconds, AppendMonths, AppendSeconds and AppendString write, for values whose
// texts fall below, within and past the lengths.
func TestEachWritableAgreesWithItsWrite(t *testing.T) {
	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(5)), MaxLength: new(int64(8))})
	must(t, err)
	pe, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: new(int64(4)), MaxLength: new(int64(6))})
	must(t, err)
	type tally struct{ written, refused int }
	var durations, periods tally
	for _, d := range []time.Duration{0, time.Second, time.Hour, 90 * time.Minute, 1500 * time.Millisecond,
		26*time.Hour + 3*time.Minute, -time.Hour, 1234567 * time.Hour, math.MaxInt64} {
		_, e1 := du.Append(nil, d)
		_, e2 := du.AppendNanoseconds(nil, int64(d))
		if du.Writable(d) != (e1 == nil) || du.WritableNanoseconds(int64(d)) != (e2 == nil) || (e1 == nil) != (e2 == nil) {
			t.Errorf("%v: Writable %v, Append %v; WritableNanoseconds %v, AppendNanoseconds %v", d, du.Writable(d), e1,
				du.WritableNanoseconds(int64(d)), e2)
		}
		text, _ := datetime.StandardDuration.Append(nil, d)
		_, e3 := du.AppendString(nil, string(text))
		if du.WritableString(string(text)) != (e3 == nil) || (e3 == nil) != (e1 == nil) {
			t.Errorf("%s: WritableString %v, AppendString %v, Append %v", text, du.WritableString(string(text)), e3, e1)
		}
		if e1 == nil {
			durations.written++
		} else {
			durations.refused++
		}
	}
	for _, m := range []int32{0, 1, 12, 13, 120, 1201, 1200000, -13, math.MinInt32} {
		p := datetime.NewPeriod(m)
		_, e1 := pe.Append(nil, p)
		_, e2 := pe.AppendMonths(nil, m)
		if pe.Writable(p) != (e1 == nil) || pe.WritableMonths(m) != (e2 == nil) || (e1 == nil) != (e2 == nil) {
			t.Errorf("%v: Writable %v, Append %v; WritableMonths %v, AppendMonths %v", p, pe.Writable(p), e1,
				pe.WritableMonths(m), e2)
		}
		_, e3 := pe.AppendString(nil, p.String())
		if pe.WritableString(p.String()) != (e3 == nil) || (e3 == nil) != (e1 == nil) {
			t.Errorf("%s: WritableString %v, AppendString %v, Append %v", p, pe.WritableString(p.String()), e3, e1)
		}
		if e1 == nil {
			periods.written++
		} else {
			periods.refused++
		}
	}
	ep, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{MinLength: new(int64(3)),
		MaxLength: new(int64(5))})
	must(t, err)
	var counts tally
	for _, n := range []int64{0, 7, -7, 100, -100, 99999, -9999, 100000, -99999, 253402300799} {
		_, e1 := ep.AppendSeconds(nil, n)
		at := time.Unix(n, 0)
		_, e2 := ep.Append(nil, at)
		if ep.WritableSeconds(n) != (e1 == nil) || ep.Writable(at) != (e2 == nil) || (e1 == nil) != (e2 == nil) {
			t.Errorf("%d: WritableSeconds %v, AppendSeconds %v; Writable %v, Append %v", n, ep.WritableSeconds(n), e1,
				ep.Writable(at), e2)
		}
		text := strconv.FormatInt(n, 10)
		_, e3 := ep.AppendString(nil, text)
		if ep.WritableString(text) != (e3 == nil) || (e3 == nil) != (e1 == nil) {
			t.Errorf("%s: WritableString %v, AppendString %v, AppendSeconds %v", text, ep.WritableString(text), e3, e1)
		}
		if e1 == nil {
			counts.written++
		} else {
			counts.refused++
		}
	}
	// Each check is asked of both answers, so that one that answers always alike fails.
	if durations.written == 0 || durations.refused == 0 || periods.written == 0 || periods.refused == 0 ||
		counts.written == 0 || counts.refused == 0 {
		t.Errorf("the values do not reach both answers: durations %+v, periods %+v, counts %+v", durations,
			periods, counts)
	}
}

// A duration of -2^63 nanoseconds, which a time.Duration holds and the form cannot write, is
// refused for MAGNITUDE before the lengths are judged, whatever they are: the writer's reason comes
// before any option, as the hub's case writing-options.writer-reason.1 states of 2^63.
func TestMagnitudeComesBeforeTheLengths(t *testing.T) {
	for _, o := range []datetime.DurationOptions{{MaxLength: new(int64(5))}, {MinLength: new(int64(30))}, {}} {
		f, err := datetime.NewDurationFormat(o)
		must(t, err)
		for name, write := range map[string]func() ([]byte, error){
			"AppendNanoseconds": func() ([]byte, error) { return f.AppendNanoseconds(nil, math.MinInt64) },
			"Append":            func() ([]byte, error) { return f.Append(nil, time.Duration(math.MinInt64)) },
		} {
			_, err := write()
			var te *datetime.TextError
			if !errors.As(err, &te) || te.Reason != datetime.TextReasonMagnitude {
				t.Errorf("%s of -2^63 under %+v: %v, want MAGNITUDE", name, o, err)
			}
		}
		if f.WritableNanoseconds(math.MinInt64) || f.Writable(time.Duration(math.MinInt64)) {
			t.Errorf("-2^63 is writable under %+v", o)
		}
	}
}
