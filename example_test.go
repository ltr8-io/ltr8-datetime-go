package datetime_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

func ExampleDateFormat_Parse() {
	d, err := datetime.StandardDate.Parse("2026-05-17")
	fmt.Println(d.Year(), d.Month(), d.Day(), err)

	_, err = datetime.StandardDate.Parse("2026-02-30")
	var refusal *datetime.SyntaxError
	if errors.As(err, &refusal) {
		fmt.Println(refusal.Reason, refusal.Index)
	}
	// Output:
	// 2026 5 17 <nil>
	// DAY 8
}

func ExampleTimeFormat_Parse() {
	t, err := datetime.StandardTime.Parse("10:30:15.25+05:30")
	fmt.Println(t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.OffsetMinutes(), err)

	// A leap second is refused, which RFC 3339 admits.
	_, err = datetime.StandardTime.Parse("23:59:60Z")
	fmt.Println(err)
	// Output:
	// 10 30 15 250000000 330 <nil>
	// datetime: not a time: a leap second, which this library refuses, at byte 6
}

func ExampleDateTimeFormat_Parse() {
	t, err := datetime.StandardDateTime.Parse("1996-12-19T16:39:57-08:00")
	_, offset := t.Zone()
	fmt.Println(t.UTC().Format(time.RFC3339), offset, err)

	// Z is the offset that is not known, as RFC 9557 reads it, and +00:00 is a known 0. The
	// location tells them apart.
	z, _ := datetime.StandardDateTime.Parse("2026-05-17T10:00:00Z")
	plus, _ := datetime.StandardDateTime.Parse("2026-05-17T10:00:00+00:00")
	fmt.Println(z.Location() == datetime.UnknownOffset(), plus.Location() == datetime.UnknownOffset(),
		z.Equal(plus))

	// RFC 3339 as first published reads Z as a known 0, and a format takes that reading.
	p, _ := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339})
	old, _ := p.Parse("2026-05-17T10:00:00Z")
	fmt.Println(old.Location() == time.UTC)
	// Output:
	// 1996-12-20T00:39:57Z -28800 <nil>
	// true false true
	// true
}

func ExampleDateTimeOptions_zReading() {
	// A Z is the unknown offset, and writes as a Z. +00:00 is a known 0, and writes as +00:00.
	z, _ := datetime.StandardDateTime.Parse("2026-05-17T10:00:00Z")
	out, _ := datetime.StandardDateTime.Append(nil, z)
	fmt.Println(string(out))

	// Under RFC 3339 as first published, the unknown offset is -00:00 and a known 0 is Z.
	first, _ := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339})
	out, _ = first.Append(nil, z)
	fmt.Println(string(out))

	// A caller's own time.Time in UTC names an offset, and is a known 0.
	now := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
	out, _ = datetime.StandardDateTime.Append(nil, now)
	fmt.Println(string(out))

	// A bare instant, with no offset to name, is the unknown offset by the location.
	out, _ = datetime.StandardDateTime.Append(nil, now.In(datetime.UnknownOffset()))
	fmt.Println(string(out))
	// Output:
	// 2026-05-17T10:00:00Z
	// 2026-05-17T10:00:00-00:00
	// 2026-05-17T10:00:00+00:00
	// 2026-05-17T10:00:00Z
}

func ExampleDurationFormat_Parse() {
	d, err := datetime.StandardDuration.Parse("P1DT2H3M4.5S")
	fmt.Println(d, err)

	out, _ := datetime.StandardDuration.Append(nil, 90*time.Minute)
	fmt.Println(string(out))

	// The year and the month are not a number of nanoseconds, and a period holds them.
	_, err = datetime.StandardDuration.Parse("P1Y")
	fmt.Println(err)
	// Output:
	// 26h3m4.5s <nil>
	// PT1H30M
	// datetime: not a duration: a component that the format does not hold, at byte 2
}

func ExamplePeriodFormat_Parse() {
	p, err := datetime.StandardPeriod.Parse("P1Y6M")
	fmt.Println(p.Months(), p, err)
	// Output:
	// 18 P1Y6M <nil>
}

func ExampleDateTimeFormat_Append() {
	t := time.Date(2026, 5, 17, 10, 30, 0, 0, time.FixedZone("", 5*3600+1800))
	out, err := datetime.StandardDateTime.Append([]byte("at "), t)
	fmt.Println(string(out), err)

	// A year that the form cannot write is refused, and is not written as the host does.
	out, err = datetime.StandardDateTime.Append(nil, time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
	fmt.Println(len(out), err)
	// Output:
	// at 2026-05-17T10:30:00+05:30 <nil>
	// 0 datetime: the year is outside 0000 to 9999, which the form cannot write
}

func ExampleNewDurationFormat() {
	// The default length is 64 code points. A caller raises it, up to 512, with one option.
	text := "PT" + strings.Repeat("0", 100) + "5S"
	_, err := datetime.StandardDuration.Parse(text)
	fmt.Println(err)

	wide, err := datetime.NewDurationFormat(datetime.DurationOptions{MaxLength: new(int64(512))})
	if err != nil {
		panic(err)
	}
	d, err := wide.Parse(text)
	fmt.Println(d, err)
	// Output:
	// datetime: the text is longer than MaxLength, 64 code points
	// 5s <nil>
}

func ExampleNewDateFormat() {
	earliest, _ := datetime.NewDate(2026, 1, 1)
	format, err := datetime.NewDateFormat(datetime.DateOptions{Min: &earliest})
	if err != nil {
		panic(err)
	}
	_, err = format.Parse("2025-12-31")
	fmt.Println(err)
	d, err := format.Parse("2026-01-01")
	fmt.Println(d, err)
	// A value is written where it is read, and a value outside the bounds is refused alike.
	before, _ := datetime.NewDate(2025, 12, 31)
	fmt.Println(format.Writable(d), format.Writable(before))
	// Output:
	// datetime: the value is before Min
	// 2026-01-01 <nil>
	// true false
}

func ExampleNewDateTimeFormat() {
	// A fraction of three digits at the most, to the millisecond.
	millis, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{FractionDigits: new(int64(3))})
	if err != nil {
		panic(err)
	}
	fmt.Println(millis.Valid("2026-05-17T10:00:00.123Z"), millis.Valid("2026-05-17T10:00:00.1234Z"))
	// Output:
	// true false
}

func ExampleDate_MarshalText() {
	type record struct {
		Born   datetime.Date   `json:"born"`
		Every  datetime.Period `json:"every"`
		Waking time.Time       `json:"waking"`
	}
	born, _ := datetime.NewDate(1990, 12, 31)
	out, err := json.Marshal(record{Born: born, Every: datetime.NewPeriod(3),
		Waking: time.Date(2026, 5, 17, 6, 30, 0, 0, time.UTC)})
	fmt.Println(string(out), err)

	var back record
	err = json.Unmarshal([]byte(`{"born":"2026-02-30"}`), &back)
	fmt.Println(err)
	// Output:
	// {"born":"1990-12-31","every":"P3M","waking":"2026-05-17T06:30:00Z"} <nil>
	// datetime: not a date: a day that the month does not have, at byte 8
}

func ExampleDateFormat_ParseRange() {
	// A range of a larger text is read where it lies, and an index counts from the text's start.
	document := `{"due": "2026-02-30"}`
	_, err := datetime.StandardDate.ParseRange(document, 9, 19)
	fmt.Println(err)
	_, ok := datetime.StandardDate.TryParseBytes([]byte(document), 9, 19)
	fmt.Println(ok)
	// Output:
	// datetime: not a date: a day that the month does not have, at byte 17
	// false
}

func ExampleParseDateValue() {
	// A value function makes a caller's own value of the fields, once the text is judged.
	type day struct {
		year         int64
		month, dayOf int
	}
	d, err := datetime.ParseDateValue(datetime.StandardDate, "2024-02-29",
		func(year int64, month, dayOf int) day { return day{year, month, dayOf} })
	fmt.Println(d, err)
	out, err := datetime.StandardDate.AppendFields(nil, d.year, d.month, d.dayOf)
	fmt.Println(string(out), err)
	// Output:
	// {2024 2 29} <nil>
	// 2024-02-29 <nil>
}

func ExampleDurationFormat_ParseString() {
	// The text as it was given is read and written as it is, under every option; the value is
	// written as its one text.
	text, err := datetime.StandardDuration.ParseString("P0001DT00H")
	fmt.Println(text, err)
	out, _ := datetime.StandardDuration.AppendString(nil, text)
	d, _ := datetime.StandardDuration.Parse(text)
	again, _ := datetime.StandardDuration.Append(nil, d)
	fmt.Println(string(out), string(again))
	// Output:
	// P0001DT00H <nil>
	// P0001DT00H PT24H
}

type logged struct{ datetime.PeriodReadRefusal }

func (logged) Syntax(text string, from, to int, f *datetime.PeriodFormat, reason datetime.Reason, index int) error {
	return fmt.Errorf("field %q: %s at %d", text[from:to], reason, index-from)
}

func ExamplePeriodReadRefusal() {
	// A caller's refusal is handed the text and makes the error of its own, which may quote it.
	format, err := datetime.NewPeriodFormat(datetime.PeriodOptions{ReadRefusal: logged{}})
	if err != nil {
		panic(err)
	}
	_, err = format.ParseRange("every=P1D;", 6, 9)
	fmt.Println(err)
	// Output:
	// field "P1D": COMPONENT at 2
}

func ExampleEpochSecondsFormat_Parse() {
	t, err := datetime.StandardEpochSeconds.Parse("1779013800")
	fmt.Println(t.UTC().Format(time.RFC3339), t.Location() == datetime.UnknownOffset(), err)
	seconds, err := datetime.StandardEpochSeconds.ParseSeconds("-1")
	fmt.Println(seconds, err)

	// A count names no offset, so a date-time format writes its instant with the unknown offset.
	out, _ := datetime.StandardDateTime.Append(nil, t)
	fmt.Println(string(out))

	// No leading zero is read unless a format allows it, and the years are 0000 to 9999.
	_, err = datetime.StandardEpochSeconds.Parse("007")
	fmt.Println(err)
	_, err = datetime.StandardEpochSeconds.Parse("253402300800")
	fmt.Println(err)
	// Output:
	// 2026-05-17T10:30:00Z true <nil>
	// -1 <nil>
	// 2026-05-17T10:30:00Z
	// datetime: not a count of seconds: a character that no count holds there, at byte 1
	// datetime: the value is after Max
}

func ExampleNewEpochSecondsFormat() {
	// RFC 9651's Date after its "@": leading zeros, at most fifteen digits, and the widest bounds.
	sf, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{AllowLeadingZeros: true,
		MaxDigits: new(int64(15)), Min: new(int64(-999999999999999)), Max: new(int64(999999999999999))})
	if err != nil {
		panic(err)
	}
	seconds, err := sf.ParseSeconds("0001659578233")
	fmt.Println(seconds, err)
	_, err = sf.ParseSeconds("1000000000000000")
	fmt.Println(err)

	// A count is written with no leading zero, and an instant with a fraction is refused, not cut.
	out, err := sf.AppendSeconds(nil, seconds)
	fmt.Println(string(out), err)
	_, err = sf.Append(nil, time.UnixMilli(1500))
	fmt.Println(err)
	// Output:
	// 1659578233 <nil>
	// datetime: not a count of seconds: a character that no count holds there, at byte 15
	// 1659578233 <nil>
	// datetime: the instant has a fraction of a second, which a count of seconds cannot write
}

// The README's examples are these, which run: a block of the README that no example holds fails.
func TestReadmeExamplesAreRun(t *testing.T) {
	source, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```go\n(.*?)```").FindAllStringSubmatch(string(readme), -1)
	if len(blocks) < 8 {
		t.Errorf("the README has %d examples", len(blocks))
	}
	unindented := regexp.MustCompile(`(?m)^[\t ]+`)
	run := unindented.ReplaceAllString(string(source), "")
	for _, block := range blocks {
		if !strings.Contains(run, unindented.ReplaceAllString(block[1], "")) {
			t.Errorf("no example test has this of the README:\n%s", block[1])
		}
	}
}
