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

func ExampleParseDate() {
	d, err := datetime.ParseDate("2026-05-17")
	fmt.Println(d.Year(), d.Month(), d.Day(), err)

	_, err = datetime.ParseDate("2026-02-30")
	var refusal *datetime.SyntaxError
	if errors.As(err, &refusal) {
		fmt.Println(refusal.Reason, refusal.Index)
	}
	// Output:
	// 2026 5 17 <nil>
	// DAY 8
}

func ExampleParseOffsetTime() {
	t, err := datetime.ParseOffsetTime("10:30:15.25+05:30")
	fmt.Println(t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.OffsetMinutes(), err)

	// A leap second is refused, which RFC 3339 admits.
	_, err = datetime.ParseOffsetTime("23:59:60Z")
	fmt.Println(err)
	// Output:
	// 10 30 15 250000000 330 <nil>
	// datetime: not a time: a leap second, which this library refuses, at byte 6
}

func ExampleParseDateTime() {
	t, err := datetime.ParseDateTime("1996-12-19T16:39:57-08:00")
	_, offset := t.Zone()
	fmt.Println(t.UTC().Format(time.RFC3339), offset, err)

	// Z is the offset that is not known, as RFC 9557 reads it, and +00:00 is a known 0. The
	// location tells them apart.
	z, _ := datetime.ParseDateTime("2026-05-17T10:00:00Z")
	plus, _ := datetime.ParseDateTime("2026-05-17T10:00:00+00:00")
	fmt.Println(z.Location() == datetime.UnknownOffset(), plus.Location() == datetime.UnknownOffset(),
		z.Equal(plus))

	// RFC 3339 as first published reads Z as a known 0, and a parser takes that reading.
	p, _ := datetime.NewDateTimeParser(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339})
	old, _ := p.Parse("2026-05-17T10:00:00Z")
	fmt.Println(old.Location() == time.UTC)
	// Output:
	// 1996-12-20T00:39:57Z -28800 <nil>
	// true false true
	// true
}

func ExampleDateTimeTextAs() {
	// A Z is the unknown offset, and writes as a Z. +00:00 is a known 0, and writes as +00:00.
	z, _ := datetime.ParseDateTime("2026-05-17T10:00:00Z")
	text, _ := datetime.DateTimeText(z)
	fmt.Println(text)

	// Under RFC 3339 as first published, the unknown offset is -00:00 and a known 0 is Z.
	text, _ = datetime.DateTimeTextAs(z, datetime.ZReadingRFC3339)
	fmt.Println(text)

	// A caller's own time.Time in UTC names an offset, and is a known 0.
	now := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
	text, _ = datetime.DateTimeText(now)
	fmt.Println(text)

	// A bare instant, with no offset to name, is the unknown offset by the location.
	text, _ = datetime.DateTimeText(now.In(datetime.UnknownOffset()))
	fmt.Println(text)
	// Output:
	// 2026-05-17T10:00:00Z
	// 2026-05-17T10:00:00-00:00
	// 2026-05-17T10:00:00+00:00
	// 2026-05-17T10:00:00Z
}

func ExampleParseDuration() {
	d, err := datetime.ParseDuration("P1DT2H3M4.5S")
	fmt.Println(d, err)

	text, _ := datetime.DurationText(90 * time.Minute)
	fmt.Println(text)

	// The year and the month are not a number of nanoseconds, and a period holds them.
	_, err = datetime.ParseDuration("P1Y")
	fmt.Println(err)
	// Output:
	// 26h3m4.5s <nil>
	// PT1H30M
	// datetime: not a duration: a component that the format does not hold, at byte 2
}

func ExampleParsePeriod() {
	p, err := datetime.ParsePeriod("P1Y6M")
	fmt.Println(p.Months(), p, err)
	// Output:
	// 18 P1Y6M <nil>
}

func ExampleDateTimeText() {
	t := time.Date(2026, 5, 17, 10, 30, 0, 0, time.FixedZone("", 5*3600+1800))
	text, err := datetime.DateTimeText(t)
	fmt.Println(text, err)

	// A year that the form cannot write is refused, and is not written as the host does.
	_, err = datetime.DateTimeText(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
	fmt.Println(err)
	// Output:
	// 2026-05-17T10:30:00+05:30 <nil>
	// datetime: the year is outside 0000 to 9999, which the form cannot write
}

func ExampleNewDurationParser() {
	// The default length is 64 code points. A caller raises it, up to 512, with one option.
	text := "PT" + strings.Repeat("0", 100) + "5S"
	_, err := datetime.ParseDuration(text)
	fmt.Println(err)

	parser, err := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(512)})
	if err != nil {
		panic(err)
	}
	d, err := parser.Parse(text)
	fmt.Println(d, err)
	// Output:
	// datetime: the text is longer than MaxLength, 64 code points
	// 5s <nil>
}

func ExampleNewDateParser() {
	earliest, _ := datetime.NewDate(2026, 1, 1)
	parser, err := datetime.NewDateParser(datetime.DateOptions{Min: &earliest})
	if err != nil {
		panic(err)
	}
	_, err = parser.Parse("2025-12-31")
	fmt.Println(err)
	d, err := parser.Parse("2026-01-01")
	fmt.Println(d, err)
	// Output:
	// datetime: the value is before Min
	// 2026-01-01 <nil>
}

func ExampleNewDateTimeParser() {
	// A fraction of three digits at the most, to the millisecond.
	parser, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{FractionDigits: new(3)})
	if err != nil {
		panic(err)
	}
	fmt.Println(parser.Valid("2026-05-17T10:00:00.123Z"), parser.Valid("2026-05-17T10:00:00.1234Z"))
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
