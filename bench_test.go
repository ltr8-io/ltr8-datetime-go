package datetime_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// The time of a read is measured and never asserted: no test reads a clock. "go test -bench ."
// runs these. Each row checks the answer of what it times before its clock starts, so that no row
// times another answer, and the call alone is in the clock.

var benchSink bool

func benchOf(b *testing.B, text string, valid func(string) bool, wantReason datetime.Reason, read func(string) error) {
	b.Helper()
	err := read(text)
	switch {
	case wantReason == "" && err != nil:
		b.Fatalf("a text that reads is refused: %v", err)
	case wantReason != "":
		if reason, _, ok := readRefusal(err); !ok || reason != wantReason {
			b.Fatalf("%v, want %s", err, wantReason)
		}
	}
	if valid(text) != (err == nil) {
		b.Fatal("Valid and Parse part")
	}
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		benchSink = valid(text)
	}
}

func benchParse(b *testing.B, text string, read func(string) error) {
	b.Helper()
	if err := read(text); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		sinkError = read(text)
	}
}

// longFraction is the dearest text of a time: a fraction of n digits, which the form takes to its
// end before the length of the fraction is judged, since a fault of the form comes first.
func longFraction(n int, tail string) string { return "10:00:00." + strings.Repeat("9", n) + tail }

func BenchmarkRead(b *testing.B) {
	for _, tc := range []struct {
		name string
		text string
		read func(string) error
	}{
		{"date", "2026-05-17", parseDate},
		{"time", "10:30:15.123456789+05:30", parseTime},
		{"date-time of Z", "2026-05-17T10:30:15.123456789Z", parseDateTime},
		{"date-time of +01:00", "2026-05-17T10:30:15.123456789+01:00", parseDateTime},
		{"date-time of +05:30", "2026-05-17T10:30:15.123456789+05:30", parseDateTime},
		{"duration", "P1DT2H3M4.123456789S", parseDuration},
		{"duration of 64 code points", "PT" + strings.Repeat("0", 60) + "1S", parseDuration},
		{"period", "P1Y6M", parsePeriod},
		{"period of 64 code points", "P" + strings.Repeat("0", 61) + "1M", parsePeriod},
		{"count of seconds", "1779013800", parseEpochSeconds},
	} {
		b.Run(tc.name, func(b *testing.B) { benchParse(b, tc.text, tc.read) })
	}
}

func BenchmarkValid(b *testing.B) {
	for _, tc := range []struct {
		name   string
		text   string
		valid  func(string) bool
		read   func(string) error
		reason datetime.Reason
	}{
		{"date", "2026-05-17", datetime.StandardDate.Valid, parseDate, ""},
		{"date, the day last", "2026-02-30", datetime.StandardDate.Valid, parseDate, datetime.ReasonDay},
		{"time", "10:30:15.123456789+05:30", datetime.StandardTime.Valid, parseTime, ""},
		{"date-time", "2026-05-17T10:30:15.123456789+05:30", datetime.StandardDateTime.Valid, parseDateTime, ""},
		{"duration", "P1DT2H3M4.123456789S", datetime.StandardDuration.Valid, parseDuration, ""},
		{"duration of 64 code points, a fault last", "PT" + strings.Repeat("0", 60) + "1X", datetime.StandardDuration.Valid, parseDuration,
			datetime.ReasonDesignator},
		{"period of 64 code points", "P" + strings.Repeat("0", 61) + "1M", datetime.StandardPeriod.Valid, parsePeriod, ""},
		{"period of 64 code points, a fault last", "P" + strings.Repeat("0", 61) + "1X", datetime.StandardPeriod.Valid, parsePeriod,
			datetime.ReasonDesignator},
		// The dearest texts of a time and a date-time: a fraction of any length is walked to its
		// end,
		// so a refusal costs as much as the text is long. 1 MiB is the row to read the cost by.
		{"time, a fraction of 1 KiB", longFraction(1<<10, "Z"), datetime.StandardTime.Valid, parseTime, reasonFractionLength},
		{"time, a fraction of 1 MiB", longFraction(1<<20, "Z"), datetime.StandardTime.Valid, parseTime, reasonFractionLength},
		{"time, a fraction of 1 MiB and no offset", longFraction(1<<20, ""), datetime.StandardTime.Valid, parseTime,
			datetime.ReasonEnd},
		{"date-time, a fraction of 1 MiB", "2026-05-17T" + longFraction(1<<20, "Z"), datetime.StandardDateTime.Valid, parseDateTime,
			reasonFractionLength},
	} {
		b.Run(tc.name, func(b *testing.B) {
			text := tc.text
			benchOf(b, text, tc.valid, tc.reason, tc.read)
		})
	}
}

// A text past the length is refused by its length. One of more than four times the maximum in
// octets is refused before any octet is read, so that row does not grow with the text; one of 65 to
// 256 octets is counted, as far as the count needs, and the dearest is of characters of four
// octets, which the count must walk to its end: 63 of them and three more, 255 octets.
func BenchmarkTooLong(b *testing.B) {
	wide := strings.Repeat("\U0001f600", 63) + "xyz"
	for _, text := range []string{
		"PT" + strings.Repeat("0", 62) + "S",  // 65 octets, the first that is counted
		"PT" + strings.Repeat("0", 253) + "S", // 256 octets, the last
		"PT" + strings.Repeat("0", 254) + "S", // 257 octets, refused unread
		"PT" + strings.Repeat("0", 1<<10) + "S",
		"PT" + strings.Repeat("0", 1<<20) + "S",
		wide, // 255 octets, 66 code points: the dearest that is counted
	} {
		if _, err := datetime.StandardDuration.Parse(text); err == nil {
			b.Fatal("a text past the default is read")
		}
		b.Run(fmt.Sprint(len(text), " octets"), func(b *testing.B) {
			for b.Loop() {
				benchSink = datetime.StandardDuration.Valid(text)
			}
		})
	}
	// At the upper bound the band is as wide as 2,048 octets: 511 characters of four octets and
	// three more.
	parser, err := datetime.NewDurationFormat(datetime.DurationOptions{MaxLength: new(int64(512))})
	if err != nil {
		b.Fatal(err)
	}
	wide = strings.Repeat("\U0001f600", 511) + "xyz"
	if parser.Valid(wide) {
		b.Fatal("a text past the upper bound is read")
	}
	b.Run(fmt.Sprint(len(wide), " octets, MaxLength 512"), func(b *testing.B) {
		for b.Loop() {
			benchSink = parser.Valid(wide)
		}
	})
	// The library's own error holds the text's count, so Parse counts a text refused for its length
	// whole, where Valid reads none of it. The count's cost is the text's: ASCII, characters of two
	// to four octets, and ill-formed octets, each maximal subpart of which counts one.
	for _, tc := range []struct{ name, text string }{
		{"ASCII", "PT" + strings.Repeat("0", 1<<20-3) + "S"},
		{"characters of two to four octets", "P" + strings.Repeat("é€😀", (1<<20)/9) + "Y"},
		{"ill-formed octets", "P" + strings.Repeat("\xff", 1<<20-2) + "Y"},
	} {
		if _, err := datetime.StandardPeriod.Parse(tc.text); err == nil {
			b.Fatal("a text past the default is read")
		}
		b.Run("1 MiB of "+tc.name+", Parse", func(b *testing.B) {
			for b.Loop() {
				_, benchError = datetime.StandardPeriod.Parse(tc.text)
			}
		})
	}
}

var benchError error

func BenchmarkWrite(b *testing.B) {
	d, _ := datetime.NewDate(2026, 5, 17)
	o, _ := datetime.StandardTime.Parse("10:30:15.123456789+05:30")
	v, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15.123456789+05:30")
	p := datetime.NewPeriod(18)
	for name, call := range map[string]func() string{
		"Date.String":      d.String,
		"OffsetTime":       o.String,
		"Period":           p.String,
		"Date.MarshalText": func() string { s, _ := d.MarshalText(); return string(s) },
	} {
		if call() == "" {
			b.Fatal(name)
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sinkString = call()
			}
		})
	}
	// A format appends into a caller's buffer, which a buffer with room takes with no allocation.
	room := make([]byte, 0, 64)
	for name, call := range map[string]func() ([]byte, error){
		"StandardDateTime.Append": func() ([]byte, error) { return datetime.StandardDateTime.Append(room[:0], v) },
		"StandardDuration.Append": func() ([]byte, error) {
			return datetime.StandardDuration.Append(room[:0], 26*time.Hour+3*time.Minute+4123456789)
		},
		"StandardDateTime.Append to nil": func() ([]byte, error) { return datetime.StandardDateTime.Append(nil, v) },
		"StandardEpochSeconds.AppendSeconds": func() ([]byte, error) {
			return datetime.StandardEpochSeconds.AppendSeconds(room[:0], 1779013800)
		},
	} {
		if out, err := call(); err != nil || len(out) == 0 {
			b.Fatal(name, err)
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchBytes, sinkError = call()
			}
		})
	}
}

var benchBytes []byte

func BenchmarkTheHostsOwn(b *testing.B) {
	const text = "2026-05-17T10:30:15.123456789+05:30"
	if _, err := time.Parse(time.RFC3339Nano, text); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkInstant, sinkError = time.Parse(time.RFC3339Nano, text)
	}
}

func parseEpochSeconds(s string) error { _, err := datetime.StandardEpochSeconds.Parse(s); return err }
