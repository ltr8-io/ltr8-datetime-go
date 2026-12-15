package datetime_test

import (
	"encoding"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	datetime "github.com/ltr8-io/ltr8-datetime-go"
)

type document struct {
	Date   datetime.Date       `json:"date"`
	Time   datetime.OffsetTime `json:"time"`
	Period datetime.Period     `json:"period"`
	Named  map[string]datetime.Date
}

func TestJSONOfAField(t *testing.T) {
	date, _ := datetime.NewDate(2026, 5, 17)
	clock, _ := datetime.NewOffsetTime(10, 30, 15, 250_000_000, 330, false)
	period := datetime.NewPeriod(18)
	out, err := json.Marshal(document{Date: date, Time: clock, Period: period})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"date":"2026-05-17","time":"10:30:15.25+05:30","period":"P1Y6M","Named":null}`; string(out) != want {
		t.Errorf("%s, want %s", out, want)
	}
	var back document
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	if back.Date != date || back.Time != clock || back.Period != period {
		t.Errorf("%+v", back)
	}
	// The JSON may spell the text with escapes, which the decoder resolves before the read.
	if err := json.Unmarshal([]byte(`{"date":"2026-01-02","time":"10:00:00Z","period":"P1Y"}`), &back); err != nil {
		t.Fatal(err)
	}
	if back.Date.String() != "2026-01-02" || back.Time.String() != "10:00:00Z" || back.Period.String() != "P1Y" {
		t.Errorf("%+v", back)
	}
	// A struct with no exported field is written as {} by encoding/json, which these are not.
	for _, v := range []any{date, clock, period, &date, &clock, &period} {
		if out, err := json.Marshal(v); err != nil || string(out) == "{}" {
			t.Errorf("%T is written as %s, %v", v, out, err)
		}
	}
}

func TestJSONOfAMapValue(t *testing.T) {
	a, _ := datetime.NewDate(2026, 1, 1)
	b, _ := datetime.NewDate(2027, 12, 31)
	out, err := json.Marshal(map[string]datetime.Date{"x": a, "y": b})
	if err != nil || string(out) != `{"x":"2026-01-01","y":"2027-12-31"}` {
		t.Fatalf("%s, %v", out, err)
	}
	var back map[string]datetime.Date
	if err := json.Unmarshal(out, &back); err != nil || back["x"] != a || back["y"] != b {
		t.Errorf("%v, %v", back, err)
	}
	// A Date is a key of a map, as text.
	out, err = json.Marshal(map[datetime.Date]int{a: 1})
	if err != nil || string(out) != `{"2026-01-01":1}` {
		t.Errorf("%s, %v", out, err)
	}
	var keys map[datetime.Date]int
	if err := json.Unmarshal(out, &keys); err != nil || keys[a] != 1 {
		t.Errorf("%v, %v", keys, err)
	}
}

// The zero values are values: 0000-01-01, 00:00:00Z and P0M, and each is written and read again.
func TestJSONOfTheZeroValue(t *testing.T) {
	out, err := json.Marshal(document{})
	if err != nil || string(out) != `{"date":"0000-01-01","time":"00:00:00Z","period":"P0M","Named":null}` {
		t.Errorf("%s, %v", out, err)
	}
	var back document
	if err := json.Unmarshal(out, &back); err != nil || back.Date != (datetime.Date{}) {
		t.Errorf("%+v, %v", back, err)
	}
	// A Date that the form cannot write is an error and not a text that no read accepts.
	d, _ := datetime.NewDate(10000, 1, 1)
	out, err = json.Marshal(struct{ D datetime.Date }{d})
	if err == nil || out != nil {
		t.Errorf("%s, %v", out, err)
	}
	// encoding/json words its own part of the message by its version: Go 1.26 names the type, and
	// Go 1.27 the pointer to it. The rest is compared whole.
	const rest = ": datetime: the year is outside 0000 to 9999, which the form cannot write"
	if err.Error() != "json: error calling MarshalText for type datetime.Date"+rest &&
		err.Error() != "json: error calling MarshalText for type *datetime.Date"+rest {
		t.Errorf("%v", err)
	}
	if _, err := d.MarshalText(); err == nil || err.Error() != "datetime: the year is outside 0000 to 9999, which the form cannot write" {
		t.Errorf("%v", err)
	}
	if _, ok := errors.AsType[*datetime.TextError](err); !ok {
		t.Errorf("%T", err)
	}
	// With omitzero the zero field is left out, and a pointer that is nil is null.
	date, _ := datetime.NewDate(2026, 1, 1)
	out, err = json.Marshal(struct {
		Z datetime.Date  `json:"z,omitzero"`
		P *datetime.Date `json:"p"`
		Q *datetime.Date `json:"q"`
	}{P: nil, Q: &date})
	if err != nil || string(out) != `{"p":null,"q":"2026-01-01"}` {
		t.Errorf("%s, %v", out, err)
	}
}

// null is no text, so encoding/json does not call UnmarshalText and leaves the field as it was.
func TestJSONNull(t *testing.T) {
	date, _ := datetime.NewDate(2026, 1, 1)
	v := document{Date: date}
	if err := json.Unmarshal([]byte(`{"date":null,"time":null,"period":null}`), &v); err != nil || v.Date != date {
		t.Errorf("%v, %v", v.Date, err)
	}
	var p *datetime.Date
	if err := json.Unmarshal([]byte(`null`), &p); err != nil || p != nil {
		t.Errorf("%v, %v", p, err)
	}
}

func TestUnmarshalTextRefusalsLeaveTheReceiver(t *testing.T) {
	date, _ := datetime.NewDate(2026, 1, 1)
	clock, _ := datetime.NewOffsetTime(1, 2, 3, 4, 5, false)
	period := datetime.NewPeriod(7)
	type read struct {
		text   string
		reason datetime.Reason
		index  int
		length bool
	}
	for _, tc := range []struct {
		name  string
		reads []read
		apply func(text string) error
		after func() bool // The receiver is as it was.
	}{
		{"a Date", []read{{"", datetime.ReasonEnd, 0, false}, {"2026-02-30", datetime.ReasonDay, 8, false},
			{"2026-01-01 ", datetime.ReasonTrailing, 10, false}, {"2026-01-0\xe9", datetime.ReasonDigit, 9, false},
			{"�026-01-01", datetime.ReasonDigit, 0, false}, {"2026-01-01" + strings.Repeat("0", 1<<16), datetime.ReasonTrailing, 10, false}},
			func(s string) error { return date.UnmarshalText([]byte(s)) }, func() bool { return date.String() == "2026-01-01" }},
		{"an OffsetTime", []read{{"", datetime.ReasonEnd, 0, false}, {"10:00:60Z", datetime.ReasonLeapSecond, 6, false},
			{"10:00:00.1234567890Z", datetime.ReasonFractionLength, 18, false}, {"10:00:00Zx", datetime.ReasonTrailing, 9, false}},
			func(s string) error { return clock.UnmarshalText([]byte(s)) }, func() bool { return clock.String() == "01:02:03.000000004+00:05" }},
		{"a Period", []read{{"", datetime.ReasonEnd, 0, false}, {"P1D", datetime.ReasonComponent, 2, false},
			{"P2147483648M", datetime.ReasonMonthsRange, 1, false}, {strings.Repeat("P", 65), "", 0, true},
			{"P" + strings.Repeat("0", 70) + "1M", "", 0, true}},
			func(s string) error { return period.UnmarshalText([]byte(s)) }, func() bool { return period == datetime.NewPeriod(7) }},
	} {
		for _, r := range tc.reads {
			err := tc.apply(r.text)
			if r.length {
				c, ok := err.(*datetime.ConstraintError)
				if !ok || c.Constraint != datetime.ConstraintMaxLength {
					t.Errorf("%s %.20q: %v", tc.name, r.text, err)
				}
			} else if p, ok := err.(*datetime.ParseError); !ok || p.Reason != r.reason || p.Index != r.index {
				t.Errorf("%s %.20q: %v", tc.name, r.text, err)
			}
			if !tc.after() {
				t.Errorf("%s %.20q: the receiver changed", tc.name, r.text)
			}
		}
	}
}

// UnmarshalText reads to the default length, as ParsePeriod does, and a period of a raised limit is
// written and refused when it is read as text: its field is a string.
func TestUnmarshalTextReadsToTheDefault(t *testing.T) {
	long := "P" + strings.Repeat("0", 70) + "1M" // 74 octets.
	parser, err := datetime.NewPeriodParser(datetime.PeriodOptions{MaxLength: new(512)})
	must(t, err)
	p, err := parser.Parse(long)
	must(t, err)
	out, err := json.Marshal(p)
	if err != nil || string(out) != `"P1M"` {
		t.Fatalf("%s, %v", out, err)
	}
	var back datetime.Period
	if err := json.Unmarshal([]byte(`"`+long+`"`), &back); err == nil {
		t.Error("a period of 74 octets is read as text")
	} else if c, ok := errors.AsType[*datetime.ConstraintError](err); !ok || c.Constraint != datetime.ConstraintMaxLength {
		t.Errorf("%v", err)
	}
	// 64 is the default, and is read.
	ok64 := "P" + strings.Repeat("0", 61) + "1M"
	if err := json.Unmarshal([]byte(`"`+ok64+`"`), &back); err != nil || back != datetime.NewPeriod(1) {
		t.Errorf("%v, %v", back, err)
	}
	// What is written is read again, whatever the limit of the parser that made it.
	for _, months := range []int32{0, 1, -1, 12, 2147483647, -2147483648} {
		v := datetime.NewPeriod(months)
		out, _ := json.Marshal(v)
		var again datetime.Period
		if err := json.Unmarshal(out, &again); err != nil || again != v {
			t.Errorf("%d: %s, %v, %v", months, out, again, err)
		}
	}
}

// Nothing of the octets is kept: a value holds numbers, and the octets that a caller gave may
// change
// afterwards.
func TestUnmarshalTextKeepsNothing(t *testing.T) {
	octets := []byte("2026-05-17")
	var d datetime.Date
	must(t, d.UnmarshalText(octets))
	for i := range octets {
		octets[i] = 'x'
	}
	if d.String() != "2026-05-17" {
		t.Errorf("%v", d)
	}
	clock := []byte("10:00:00Z")
	var o datetime.OffsetTime
	must(t, o.UnmarshalText(clock))
	clear(clock)
	if o.String() != "10:00:00Z" {
		t.Errorf("%v", o)
	}
	span := []byte("P1Y")
	var p datetime.Period
	must(t, p.UnmarshalText(span))
	clear(span)
	if p.String() != "P1Y" {
		t.Errorf("%v", p)
	}
	for _, text := range [][]byte{nil, {}} {
		if err := d.UnmarshalText(text); err == nil {
			t.Error("an empty text is a date")
		}
	}
}

// encoding/json makes U+FFFD of a lone surrogate or an octet that is no UTF-8, which may be a valid
// text with another meaning. Each is refused where it stands, and never taken for a character.
func TestJSONOfWhatIsNoUnicode(t *testing.T) {
	for _, in := range []string{`{"date":"2026-01-0\ud800"}`, "{\"date\":\"2026-01-0\xff\"}", `{"date":"\ud800"}`,
		"{\"date\":\"2026-01-01\xff\"}"} {
		var v document
		err := json.Unmarshal([]byte(in), &v)
		p, ok := errors.AsType[*datetime.ParseError](err)
		if !ok || (p.Reason != datetime.ReasonDigit && p.Reason != datetime.ReasonTrailing) {
			t.Errorf("%q: %T %v", in, err, err)
		}
		if v.Date != (datetime.Date{}) {
			t.Errorf("%q: the field became %v", in, v.Date)
		}
	}
}

func TestUnmarshalTextOfANonString(t *testing.T) {
	for _, in := range []string{`{"date":1}`, `{"date":true}`, `{"date":{}}`, `{"date":[]}`, `{"period":2}`, `{"time":1.5}`} {
		var v document
		err := json.Unmarshal([]byte(in), &v)
		if _, ok := errors.AsType[*json.UnmarshalTypeError](err); !ok {
			t.Errorf("%s: %T %v", in, err, err)
		}
		if _, ok := errors.AsType[*datetime.ParseError](err); ok {
			t.Errorf("%s: the value reached the read", in)
		}
	}
}

// The types name the interfaces that encoding/json and the other packages look for.
var (
	_ encoding.TextMarshaler   = datetime.Date{}
	_ encoding.TextMarshaler   = datetime.OffsetTime{}
	_ encoding.TextMarshaler   = datetime.Period{}
	_ encoding.TextUnmarshaler = (*datetime.Date)(nil)
	_ encoding.TextUnmarshaler = (*datetime.OffsetTime)(nil)
	_ encoding.TextUnmarshaler = (*datetime.Period)(nil)
)

// A struct with no exported field is written {} by encoding/json unless it marshals itself, which
// each of the three does. The fields of each are unexported, so that the rule is the reason.
func TestTheTypesHaveNoExportedField(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeFor[datetime.Date](), reflect.TypeFor[datetime.OffsetTime](),
		reflect.TypeFor[datetime.Period]()} {
		for i := range typ.NumField() {
			if typ.Field(i).IsExported() {
				t.Errorf("%s.%s is exported", typ, typ.Field(i).Name)
			}
		}
	}
}

// No period that MarshalText writes is longer than 14 octets, and each is read again as text.
func TestNoPeriodIsWrittenLongerThanItIsRead(t *testing.T) {
	longest := 0
	for _, months := range []int32{math.MinInt32, math.MinInt32 + 1, math.MaxInt32, -1, 1, 0, -1_000_000_000,
		1_999_999_999, -178956970 * 12} {
		p := datetime.NewPeriod(months)
		text, err := p.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		longest = max(longest, len(text))
		var back datetime.Period
		if err := back.UnmarshalText(text); err != nil || back != p {
			t.Errorf("%s: read as %v, %v", text, back, err)
		}
	}
	if text, _ := datetime.NewPeriod(math.MinInt32).MarshalText(); string(text) != "-P178956970Y8M" || longest != 14 {
		t.Errorf("the longest is %q, %d octets", text, longest)
	}
	_, err := datetime.ParsePeriod("P")
	if refusal, ok := err.(*datetime.ParseError); !ok || refusal.Reason != datetime.ReasonEmpty || refusal.Index != 1 {
		t.Errorf("P alone: %v", err)
	}
}
