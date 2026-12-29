package datetime_test

import (
	"testing"

	datetime "ltr8.io/datetime"
)

// capped is text cut to n octets, its spare capacity holding the rest of text: a []byte slice
// expression checks against cap, so a read that sliced it alone would read the rest unseen.
func capped(text string, n int) []byte { return []byte(text)[:n] }

// A read of octets is held to len(text), not cap(text): a range past len panics with the library's
// message before any octet is read, though the octets past len are a whole value, and never
// answers. Each octet entry point of each format is asked.
func TestARangePastLenPanicsThoughWithinCap(t *testing.T) {
	type read struct {
		name string
		full string
		call func(b []byte, from, to int)
	}
	sd, st, sdt, sdu, sp := datetime.StandardDate, datetime.StandardTime, datetime.StandardDateTime,
		datetime.StandardDuration, datetime.StandardPeriod
	se := datetime.StandardEpochSeconds
	reads := []read{
		{"DateFormat.ParseBytes", "2026-01-01", func(b []byte, f, t int) { _, _ = sd.ParseBytes(b, f, t) }},
		{"DateFormat.TryParseBytes", "2026-01-01", func(b []byte, f, t int) { _, _ = sd.TryParseBytes(b, f, t) }},
		{"DateFormat.ParseStringBytes", "2026-01-01", func(b []byte, f, t int) { _, _ = sd.ParseStringBytes(b, f, t) }},
		{"DateFormat.TryParseStringBytes", "2026-01-01", func(b []byte, f, t int) { _, _ = sd.TryParseStringBytes(b, f, t) }},
		{"DateFormat.ValidBytes", "2026-01-01", func(b []byte, f, t int) { sd.ValidBytes(b, f, t) }},
		{"ParseDateValueBytes", "2026-01-01", func(b []byte, f, t int) { _, _ = datetime.ParseDateValueBytes(sd, b, f, t, dateValue) }},
		{"TryParseDateValueBytes", "2026-01-01", func(b []byte, f, t int) { _, _ = datetime.TryParseDateValueBytes(sd, b, f, t, dateValue) }},
		{"TimeFormat.ParseBytes", "10:00:00Z", func(b []byte, f, t int) { _, _ = st.ParseBytes(b, f, t) }},
		{"TimeFormat.TryParseBytes", "10:00:00Z", func(b []byte, f, t int) { _, _ = st.TryParseBytes(b, f, t) }},
		{"TimeFormat.ParseStringBytes", "10:00:00Z", func(b []byte, f, t int) { _, _ = st.ParseStringBytes(b, f, t) }},
		{"TimeFormat.TryParseStringBytes", "10:00:00Z", func(b []byte, f, t int) { _, _ = st.TryParseStringBytes(b, f, t) }},
		{"TimeFormat.ValidBytes", "10:00:00Z", func(b []byte, f, t int) { st.ValidBytes(b, f, t) }},
		{"ParseTimeValueBytes", "10:00:00Z", func(b []byte, f, t int) { _, _ = datetime.ParseTimeValueBytes(st, b, f, t, timeValue) }},
		{"TryParseTimeValueBytes", "10:00:00Z", func(b []byte, f, t int) { _, _ = datetime.TryParseTimeValueBytes(st, b, f, t, timeValue) }},
		{"DateTimeFormat.ParseBytes", "2026-01-01T10:00:00Z", func(b []byte, f, t int) { _, _ = sdt.ParseBytes(b, f, t) }},
		{"DateTimeFormat.TryParseBytes", "2026-01-01T10:00:00Z", func(b []byte, f, t int) { _, _ = sdt.TryParseBytes(b, f, t) }},
		{"DateTimeFormat.ParseStringBytes", "2026-01-01T10:00:00Z", func(b []byte, f, t int) { _, _ = sdt.ParseStringBytes(b, f, t) }},
		{"DateTimeFormat.TryParseStringBytes", "2026-01-01T10:00:00Z", func(b []byte, f, t int) { _, _ = sdt.TryParseStringBytes(b, f, t) }},
		{"DateTimeFormat.ValidBytes", "2026-01-01T10:00:00Z", func(b []byte, f, t int) { sdt.ValidBytes(b, f, t) }},
		{"ParseDateTimeValueBytes", "2026-01-01T10:00:00Z", func(b []byte, f, t int) {
			_, _ = datetime.ParseDateTimeValueBytes(sdt, b, f, t, dateTimeOfParts)
		}},
		{"TryParseDateTimeValueBytes", "2026-01-01T10:00:00Z", func(b []byte, f, t int) {
			_, _ = datetime.TryParseDateTimeValueBytes(sdt, b, f, t, dateTimeOfParts)
		}},
		{"DurationFormat.ParseBytes", "PT1H", func(b []byte, f, t int) { _, _ = sdu.ParseBytes(b, f, t) }},
		{"DurationFormat.TryParseBytes", "PT1H", func(b []byte, f, t int) { _, _ = sdu.TryParseBytes(b, f, t) }},
		{"DurationFormat.ParseNanosecondsBytes", "PT1H", func(b []byte, f, t int) { _, _ = sdu.ParseNanosecondsBytes(b, f, t) }},
		{"DurationFormat.TryParseNanosecondsBytes", "PT1H", func(b []byte, f, t int) { _, _ = sdu.TryParseNanosecondsBytes(b, f, t) }},
		{"DurationFormat.ParseStringBytes", "PT1H", func(b []byte, f, t int) { _, _ = sdu.ParseStringBytes(b, f, t) }},
		{"DurationFormat.TryParseStringBytes", "PT1H", func(b []byte, f, t int) { _, _ = sdu.TryParseStringBytes(b, f, t) }},
		{"DurationFormat.ValidBytes", "PT1H", func(b []byte, f, t int) { sdu.ValidBytes(b, f, t) }},
		{"ParseDurationValueBytes", "PT1H", func(b []byte, f, t int) { _, _ = datetime.ParseDurationValueBytes(sdu, b, f, t, durationValue) }},
		{"TryParseDurationValueBytes", "PT1H", func(b []byte, f, t int) {
			_, _ = datetime.TryParseDurationValueBytes(sdu, b, f, t, durationValue)
		}},
		{"PeriodFormat.ParseBytes", "P1Y", func(b []byte, f, t int) { _, _ = sp.ParseBytes(b, f, t) }},
		{"PeriodFormat.TryParseBytes", "P1Y", func(b []byte, f, t int) { _, _ = sp.TryParseBytes(b, f, t) }},
		{"PeriodFormat.ParseMonthsBytes", "P1Y", func(b []byte, f, t int) { _, _ = sp.ParseMonthsBytes(b, f, t) }},
		{"PeriodFormat.TryParseMonthsBytes", "P1Y", func(b []byte, f, t int) { _, _ = sp.TryParseMonthsBytes(b, f, t) }},
		{"PeriodFormat.ParseStringBytes", "P1Y", func(b []byte, f, t int) { _, _ = sp.ParseStringBytes(b, f, t) }},
		{"PeriodFormat.TryParseStringBytes", "P1Y", func(b []byte, f, t int) { _, _ = sp.TryParseStringBytes(b, f, t) }},
		{"PeriodFormat.ValidBytes", "P1Y", func(b []byte, f, t int) { sp.ValidBytes(b, f, t) }},
		{"ParsePeriodValueBytes", "P1Y", func(b []byte, f, t int) { _, _ = datetime.ParsePeriodValueBytes(sp, b, f, t, periodValue) }},
		{"TryParsePeriodValueBytes", "P1Y", func(b []byte, f, t int) { _, _ = datetime.TryParsePeriodValueBytes(sp, b, f, t, periodValue) }},
		{"EpochSecondsFormat.ParseBytes", "1779013800", func(b []byte, f, t int) { _, _ = se.ParseBytes(b, f, t) }},
		{"EpochSecondsFormat.TryParseBytes", "1779013800", func(b []byte, f, t int) { _, _ = se.TryParseBytes(b, f, t) }},
		{"EpochSecondsFormat.ParseSecondsBytes", "1779013800", func(b []byte, f, t int) { _, _ = se.ParseSecondsBytes(b, f, t) }},
		{"EpochSecondsFormat.TryParseSecondsBytes", "1779013800", func(b []byte, f, t int) { _, _ = se.TryParseSecondsBytes(b, f, t) }},
		{"EpochSecondsFormat.ParseStringBytes", "1779013800", func(b []byte, f, t int) { _, _ = se.ParseStringBytes(b, f, t) }},
		{"EpochSecondsFormat.TryParseStringBytes", "1779013800", func(b []byte, f, t int) { _, _ = se.TryParseStringBytes(b, f, t) }},
		{"EpochSecondsFormat.ValidBytes", "1779013800", func(b []byte, f, t int) { se.ValidBytes(b, f, t) }},
		{"ParseEpochSecondsValueBytes", "1779013800", func(b []byte, f, t int) {
			_, _ = datetime.ParseEpochSecondsValueBytes(se, b, f, t, func(s int64) int64 { return s })
		}},
		{"TryParseEpochSecondsValueBytes", "1779013800", func(b []byte, f, t int) {
			_, _ = datetime.TryParseEpochSecondsValueBytes(se, b, f, t, func(s int64) int64 { return s })
		}},
	}
	for _, r := range reads {
		b := capped(r.full, 2)
		want := "datetime: the range [0:" + itoa(len(r.full)) + "] is out of a text of 2 octets"
		if got := panicOf(func() { r.call(b, 0, len(r.full)) }); got != want {
			t.Errorf("%s of a range within cap and past len: %q, want the panic %q", r.name, got, want)
		}
		// The whole of len is read as it is, and a range out of order panics alike.
		if got := panicOf(func() { r.call(b, 0, 2) }); got != "" {
			t.Errorf("%s of the octets within len: %q", r.name, got)
		}
		if got := panicOf(func() { r.call(b, 2, 1) }); got != "datetime: the range [2:1] is out of a text of 2 octets" {
			t.Errorf("%s of a range out of order: %q", r.name, got)
		}
	}
}

// panicOf is the message of what call panics with, and "" where it does not.
func panicOf(call func()) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = "a panic of another kind"
			if s, ok := r.(string); ok {
				message = s
			}
		}
	}()
	call()
	return ""
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
