//go:build darwin || linux

package datetime_test

import (
	"runtime/debug"
	"syscall"
	"testing"
	"unsafe"

	datetime "ltr8.io/datetime"
)

var (
	sinkByte byte
	sinkBool bool
)

// guardedText answers a text of n bytes that begins with the prefix, which can be read, and goes on
// in memory that a read faults on: the prefix ends where a page does, and the next page is not
// readable. A string's length is in its header, so a judgement by the length alone reads nothing.
func guardedText(t *testing.T, prefix string, n int) string {
	t.Helper()
	page := syscall.Getpagesize()
	up := func(v int) int { return (v + page - 1) / page * page }
	edge := up(len(prefix))
	mem, err := syscall.Mmap(-1, 0, edge+up(n), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		// A skip is not seen in the log, and nothing else holds the rule.
		t.Fatalf("no memory to map: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Munmap(mem) })
	begin := edge - len(prefix)
	copy(mem[begin:], prefix)
	if err := syscall.Mprotect(mem[edge:], syscall.PROT_NONE); err != nil {
		t.Fatalf("no guard: %v", err)
	}
	if n < len(prefix) {
		t.Fatal(n)
	}
	return unsafe.String(&mem[begin], n)
}

func refuses(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s: the text was read past where it should be: %v", name, r)
		}
	}()
	f()
}

// The length is judged before any byte of the text is read, where the text's length in bytes
// settles it: a character is one to four bytes, so a text of more than four times the maximum is
// more than the maximum in code points, and one of fewer bytes than the least is fewer than it in
// code points. Only a text between, of 65 to 256 bytes by default, is read, as far as the count
// needs. Every text here is of memory that faults, so a scan before the judgement, or a count of a
// text that the length settles, is a failed test and no crash. A duration and a period are each
// refused as the length says, by the function, by the zero parser and by a parser of options, at
// the default, below a least, past a maximum and past the upper bound.
func TestNoTextThatTheLengthRefusesIsRead(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	for _, tc := range []struct {
		name       string
		n          int
		min, max   *int64
		plain      bool // The functions and the zero parser answer alike.
		constraint datetime.Constraint
	}{
		{"past the default", 257, nil, nil, true, datetime.ConstraintMaxLength},
		{"far past the default", 1 << 24, nil, nil, true, datetime.ConstraintMaxLength},
		{"past a maximum", 33, nil, new(int64(8)), false, datetime.ConstraintMaxLength},
		{"past the upper bound", 2049, nil, new(int64(512)), false, datetime.ConstraintMaxLength},
		{"past the default, a least set", 257, new(int64(8)), nil, false, datetime.ConstraintMaxLength},
		{"below a least", 7, new(int64(8)), new(int64(64)), false, datetime.ConstraintMinLength},
		{"below a least, of one", 1, new(int64(2)), nil, false, datetime.ConstraintMinLength},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A fault is a panic of the goroutine that sets it so, and a subtest has a goroutine of
			// its own.
			debug.SetPanicOnFault(true)
			t.Cleanup(func() { debug.SetPanicOnFault(false) })
			text := guardedText(t, "", tc.n)
			du, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: tc.min, MaxLength: tc.max})
			must(t, err)
			pe, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: tc.min, MaxLength: tc.max})
			must(t, err)
			ep, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{MinLength: tc.min, MaxLength: tc.max})
			must(t, err)
			type entry struct {
				name  string
				parse func(string) error
				valid func(string) bool
			}
			entries := []entry{
				{"DurationParser", func(s string) error { _, err := du.Parse(s); return err }, du.Valid},
				{"PeriodParser", func(s string) error { _, err := pe.Parse(s); return err }, pe.Valid},
				{"EpochSecondsFormat", func(s string) error { _, err := ep.ParseSeconds(s); return err }, ep.Valid},
			}
			if tc.plain {
				entries = append(entries,
					entry{"ParseDuration", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err }, datetime.StandardDuration.Valid},
					entry{"ParsePeriod", func(s string) error { _, err := datetime.StandardPeriod.Parse(s); return err }, datetime.StandardPeriod.Valid},
					entry{"the zero DurationParser", func(s string) error { _, err := datetime.StandardDuration.Parse(s); return err },
						datetime.StandardDuration.Valid},
					entry{"the zero PeriodParser", func(s string) error { _, err := datetime.StandardPeriod.Parse(s); return err },
						datetime.StandardPeriod.Valid},
					entry{"StandardEpochSeconds", func(s string) error {
						_, err := datetime.StandardEpochSeconds.Parse(s)
						return err
					}, datetime.StandardEpochSeconds.Valid},
					entry{"UnmarshalText of a Period", func(s string) error {
						var p datetime.Period
						return p.UnmarshalText(unsafe.Slice(unsafe.StringData(s), len(s)))
					}, nil})
			}
			for _, e := range entries {
				refuses(t, e.name, func() {
					err := e.parse(text)
					if c, ok := err.(*datetime.ConstraintError); !ok || c.Constraint != tc.constraint {
						t.Errorf("%s: %v, want a refusal by %s", e.name, err, tc.constraint)
					}
					if e.valid != nil && e.valid(text) {
						t.Errorf("%s: Valid", e.name)
					}
				})
			}
		})
	}
}

// A date, a time and a date-time of any length are judged by their form, which ends the read at the
// first fault of the form, and by their fields only once the form is whole. So a date of any length
// is read to its eleventh octet at the most, and a time or a date-time to the end of its fraction's
// digits. The rest of the text is memory that faults. A fault of a field is judged on a text that
// ends where the form does.
func TestAFaultIsReadAtItsOwnIndexAlone(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	const long = 1 << 24
	for _, tc := range []struct {
		name   string
		prefix string
		n      int // The length of the text, past the prefix where it is the whole of the memory.
		reason datetime.Reason
		index  int
		read   func(string) error
		valid  func(string) bool
	}{
		{"a date, a letter", "2026-01-0x", long, datetime.ReasonDigit, 9, parseDate, datetime.StandardDate.Valid},
		{"a date, a month past 12", "2026-13-01", 10, datetime.ReasonMonth, 5, parseDate, datetime.StandardDate.Valid},
		{"a date, a day the month has not", "2026-02-30", 10, datetime.ReasonDay, 8, parseDate, datetime.StandardDate.Valid},
		{"a date, an octet after the form", "2026-01-01x", long, datetime.ReasonTrailing, 10, parseDate, datetime.StandardDate.Valid},
		{"a date, a year that is not digits", "20x", long, datetime.ReasonDigit, 2, parseDate, datetime.StandardDate.Valid},
		{"a time, an hour past 23", "24:00:00Z", 9, datetime.ReasonHour, 0, parseTime, datetime.StandardTime.Valid},
		{"a time, an octet after the form", "10:00:00Zx", long, datetime.ReasonTrailing, 9, parseTime, datetime.StandardTime.Valid},
		{"a time, an offset that is no offset", "10:00:00x", long, datetime.ReasonOffset, 8, parseTime, datetime.StandardTime.Valid},
		{"a time, a fraction that is long", "10:00:00.1234567890Z", 20, reasonFractionLength, 18, parseTime,
			datetime.StandardTime.Valid},
		{"a date-time, a letter for the separator", "2026-01-01x", long, datetime.ReasonSeparator, 10, parseDateTime,
			datetime.StandardDateTime.Valid},
		{"a date-time, a day the month has not", "2026-02-30T10:00:00Z", 20, datetime.ReasonDay, 8, parseDateTime,
			datetime.StandardDateTime.Valid},
		{"a date-time, an octet after the form", "2026-01-01T10:00:00Zx", long, datetime.ReasonTrailing, 20, parseDateTime,
			datetime.StandardDateTime.Valid},
		{"a duration, no designator", "P1x", 3, datetime.ReasonDesignator, 2, parseDuration, datetime.StandardDuration.Valid},
		{"a period, a day", "P1D", 3, datetime.ReasonComponent, 2, parsePeriod, datetime.StandardPeriod.Valid},
	} {
		text := guardedText(t, tc.prefix, tc.n)
		refuses(t, tc.name, func() {
			reason, index, ok := readRefusal(tc.read(text))
			if !ok || reason != tc.reason || index != tc.index {
				t.Errorf("%s: %v %d", tc.name, reason, index)
			}
			if tc.valid(text) {
				t.Errorf("%s: Valid", tc.name)
			}
		})
	}
	// A date that is read is read to its last octet and no more.
	text := guardedText(t, "2026-01-01", 10)
	refuses(t, "a date of 10 octets", func() {
		if _, err := datetime.StandardDate.Parse(text); err != nil {
			t.Error(err)
		}
	})
}

func parseDate(s string) error     { _, err := datetime.StandardDate.Parse(s); return err }
func parseTime(s string) error     { _, err := datetime.StandardTime.Parse(s); return err }
func parseDateTime(s string) error { _, err := datetime.StandardDateTime.Parse(s); return err }
func parseDuration(s string) error { _, err := datetime.StandardDuration.Parse(s); return err }
func parsePeriod(s string) error   { _, err := datetime.StandardPeriod.Parse(s); return err }

// UnmarshalText of a Date reads the octets in place and keeps none: a text of any length is judged
// at its eleventh octet, past which the memory faults, and a read that copied the text first would
// fault, and one that is read to its last octet is read from where it stands and allocates nothing.
func TestUnmarshalTextReadsInPlace(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	text := guardedText(t, "2026-01-01x", 1<<20)
	b := unsafe.Slice(unsafe.StringData(text), len(text))
	refuses(t, "Date.UnmarshalText", func() {
		var d datetime.Date
		if p, ok := d.UnmarshalText(b).(*datetime.SyntaxError); !ok || p.Reason != datetime.ReasonTrailing || p.Index != 10 {
			t.Errorf("%v", p)
		}
	})
	whole := guardedText(t, "2026-01-01", 10)
	refuses(t, "Date.UnmarshalText of a text of 10", func() {
		var d datetime.Date
		if err := d.UnmarshalText(unsafe.Slice(unsafe.StringData(whole), 10)); err != nil || d.String() != "2026-01-01" {
			t.Errorf("%v, %v", d, err)
		}
	})
	octets := []byte("2026-01-01")
	var d datetime.Date
	var o datetime.OffsetTime
	clock := []byte("10:00:00.5+05:30")
	var p datetime.Period
	span := []byte("P1Y6M")
	for name, call := range map[string]func(){
		"Date":       func() { sinkError = d.UnmarshalText(octets) },
		"OffsetTime": func() { sinkError = o.UnmarshalText(clock) },
		"Period":     func() { sinkError = p.UnmarshalText(span) },
	} {
		if got := allocs(call); got != 0 {
			t.Errorf("%s.UnmarshalText of a text that reads allocates %v times", name, got)
		}
	}
}

// The guard holds: a read of any byte of the text faults, so that the tests above can fail, and a
// text that the length admits is read and so faults where it is read.
func TestTheGuardedTextFaultsWhereItIsRead(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	text := guardedText(t, "", 1<<20)
	for _, i := range []int{0, 1, len(text) / 2, len(text) - 1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("byte %d was readable", i)
				}
			}()
			sinkByte = text[i]
		}()
	}
	half := guardedText(t, "2026-01-01", 1<<20)
	if half[9] != '1' {
		t.Error("the prefix is not readable")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the byte after the prefix was readable")
			}
		}()
		sinkByte = half[10]
	}()
	for name, read := range map[string]func(string){
		"ParseDuration": func(s string) { _, _ = datetime.StandardDuration.Parse(s) },
		"ValidDuration": func(s string) { sinkBool = datetime.StandardDuration.Valid(s) },
		"ParsePeriod":   func(s string) { _, _ = datetime.StandardPeriod.Parse(s) },
		"ValidPeriod":   func(s string) { sinkBool = datetime.StandardPeriod.Valid(s) },
		"ParseDate":     func(s string) { _, _ = datetime.StandardDate.Parse(s) },
		"ValidDate":     func(s string) { sinkBool = datetime.StandardDate.Valid(s) },
	} {
		for _, n := range []int{1, 8} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%s of %d octets, which the default admits, read none of it", name, n)
					}
				}()
				read(text[:n])
			}()
		}
	}
}
