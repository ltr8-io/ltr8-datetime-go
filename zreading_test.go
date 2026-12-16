package datetime_test

import (
	"encoding/json"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// The reading of Z, for what no case of the suite states: the construction rule for each host
// value the port takes, the plain writers under the default, and a round trip under each reading.

var readings = []datetime.ZReading{datetime.ZReadingRFC9557, datetime.ZReadingRFC3339}

func TestZReadingNames(t *testing.T) {
	var zero datetime.ZReading
	if zero != datetime.ZReadingRFC9557 {
		t.Error("the zero ZReading is not the default, rfc9557")
	}
	if got := datetime.ZReadingRFC9557.String(); got != "rfc9557" {
		t.Errorf("rfc9557 is named %q", got)
	}
	if got := datetime.ZReadingRFC3339.String(); got != "rfc3339" {
		t.Errorf("rfc3339 is named %q", got)
	}
}

func TestAZReadingThatIsNeitherIsRefused(t *testing.T) {
	bad := datetime.ZReading(2)
	if _, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{ZReading: bad}); err == nil {
		t.Error("an OffsetTimeParser of no reading was made")
	}
	if _, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{ZReading: bad}); err == nil {
		t.Error("a DateTimeParser of no reading was made")
	}
}

// The parsers and the zero parser read as the table says, and the plain functions read the default.
func TestEachReadingOfEachSpelling(t *testing.T) {
	for _, tc := range []struct {
		offset  string
		unknown map[datetime.ZReading]bool
	}{
		{"Z", map[datetime.ZReading]bool{datetime.ZReadingRFC9557: true, datetime.ZReadingRFC3339: false}},
		{"z", map[datetime.ZReading]bool{datetime.ZReadingRFC9557: true, datetime.ZReadingRFC3339: false}},
		{"+00:00", map[datetime.ZReading]bool{datetime.ZReadingRFC9557: false, datetime.ZReadingRFC3339: false}},
		{"-00:00", map[datetime.ZReading]bool{datetime.ZReadingRFC9557: true, datetime.ZReadingRFC3339: true}},
		{"+01:00", map[datetime.ZReading]bool{datetime.ZReadingRFC9557: false, datetime.ZReadingRFC3339: false}},
		{"-01:00", map[datetime.ZReading]bool{datetime.ZReadingRFC9557: false, datetime.ZReadingRFC3339: false}},
	} {
		for _, z := range readings {
			want := tc.unknown[z]
			tp, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{ZReading: z})
			must(t, err)
			ot, err := tp.Parse("10:00:00" + tc.offset)
			must(t, err)
			if ot.UnknownOffset() != want {
				t.Errorf("a time of %s under %v: unknown %v, want %v", tc.offset, z, ot.UnknownOffset(), want)
			}
			dp, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{ZReading: z})
			must(t, err)
			dt, err := dp.Parse("2026-05-17T10:00:00" + tc.offset)
			must(t, err)
			if got := dt.Location() == datetime.UnknownOffset(); got != want {
				t.Errorf("a date-time of %s under %v: unknown %v, want %v", tc.offset, z, got, want)
			}
		}
		// The plain functions, the zero parsers and the text unmarshalled read the default.
		def := tc.unknown[datetime.ZReadingRFC9557]
		ot, _ := datetime.ParseOffsetTime("10:00:00" + tc.offset)
		zero, _ := datetime.OffsetTimeParser{}.Parse("10:00:00" + tc.offset)
		var viaText datetime.OffsetTime
		must(t, viaText.UnmarshalText([]byte("10:00:00"+tc.offset)))
		dt, _ := datetime.ParseDateTime("2026-05-17T10:00:00" + tc.offset)
		dzero, _ := datetime.DateTimeParser{}.Parse("2026-05-17T10:00:00" + tc.offset)
		if ot.UnknownOffset() != def || zero != ot || viaText != ot ||
			(dt.Location() == datetime.UnknownOffset()) != def || dzero != dt {
			t.Errorf("the default of %s is not rfc9557's", tc.offset)
		}
	}
}

// The reading changes no refusal, no bound and no instant.
func TestTheReadingMovesNoBoundAndNoRefusal(t *testing.T) {
	lo, _ := datetime.ParseOffsetTime("09:00:00-00:00")
	for _, z := range readings {
		p, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{ZReading: z, Min: &lo})
		must(t, err)
		for _, text := range []string{"09:00:00Z", "09:00:00+00:00", "08:59:59Z"} {
			_, err := p.Parse(text)
			wantRefused := text == "08:59:59Z"
			if (err != nil) != wantRefused || p.Valid(text) == wantRefused {
				t.Errorf("%s under %v: %v", text, z, err)
			}
		}
		_, err = p.Parse("10:00:00x")
		if se, ok := err.(*datetime.SyntaxError); !ok || se.Reason != datetime.ReasonOffset || se.Index != 8 {
			t.Errorf("under %v, %v", z, err)
		}
	}
}

// The plain writers write under rfc9557, and a writer that takes the reading writes under either.
func TestThePlainWritersWriteUnderRFC9557(t *testing.T) {
	unknown, _ := datetime.NewOffsetTime(10, 0, 0, 0, 0, true)
	known, _ := datetime.NewOffsetTime(10, 0, 0, 0, 0, false)
	for _, tc := range []struct {
		name           string
		v              datetime.OffsetTime
		plain, rfc3339 string
	}{
		{"the unknown offset", unknown, "10:00:00Z", "10:00:00-00:00"},
		{"a known 0", known, "10:00:00+00:00", "10:00:00Z"},
	} {
		if got := tc.v.String(); got != tc.plain {
			t.Errorf("%s: String is %q, want %q", tc.name, got, tc.plain)
		}
		if got := tc.v.TextAs(datetime.ZReadingRFC9557); got != tc.plain {
			t.Errorf("%s: TextAs rfc9557 is %q, want %q", tc.name, got, tc.plain)
		}
		if got := tc.v.TextAs(datetime.ZReadingRFC3339); got != tc.rfc3339 {
			t.Errorf("%s: TextAs rfc3339 is %q, want %q", tc.name, got, tc.rfc3339)
		}
		if got, _ := tc.v.MarshalText(); string(got) != tc.plain {
			t.Errorf("%s: MarshalText is %q, want %q", tc.name, got, tc.plain)
		}
	}
	instant := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name           string
		t              time.Time
		plain, rfc3339 string
	}{
		{"the unknown offset", instant.In(datetime.UnknownOffset()), "2026-05-17T10:00:00Z", "2026-05-17T10:00:00-00:00"},
		{"time.UTC", instant, "2026-05-17T10:00:00+00:00", "2026-05-17T10:00:00Z"},
		{"a fixed zone of 0", instant.In(time.FixedZone("GMT", 0)), "2026-05-17T10:00:00+00:00", "2026-05-17T10:00:00Z"},
		{"a zone of +1", instant.In(time.FixedZone("", 3600)), "2026-05-17T11:00:00+01:00", "2026-05-17T11:00:00+01:00"},
	} {
		if got, err := datetime.DateTimeText(tc.t); err != nil || got != tc.plain {
			t.Errorf("%s: DateTimeText is %q, %v, want %q", tc.name, got, err, tc.plain)
		}
		if got, err := datetime.DateTimeTextAs(tc.t, datetime.ZReadingRFC9557); err != nil || got != tc.plain {
			t.Errorf("%s: DateTimeTextAs rfc9557 is %q, %v, want %q", tc.name, got, err, tc.plain)
		}
		if got, err := datetime.DateTimeTextAs(tc.t, datetime.ZReadingRFC3339); err != nil || got != tc.rfc3339 {
			t.Errorf("%s: DateTimeTextAs rfc3339 is %q, %v, want %q", tc.name, got, err, tc.rfc3339)
		}
	}
}

// A text read under a reading and written under the same gives back its meaning, and a bare
// instant, which names no offset, is the unknown offset by the location.
func TestARoundTripUnderEachReading(t *testing.T) {
	texts := []string{"10:00:00Z", "10:00:00z", "10:00:00+00:00", "10:00:00-00:00", "10:00:00+05:30", "10:00:00.5-08:00"}
	for _, z := range readings {
		tp, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{ZReading: z})
		must(t, err)
		dp, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{ZReading: z})
		must(t, err)
		for _, text := range texts {
			a, err := tp.Parse(text)
			must(t, err)
			b, err := tp.Parse(a.TextAs(z))
			must(t, err)
			if a != b {
				t.Errorf("%s under %v: %q reads as %v", text, z, a.TextAs(z), b)
			}
			full := "2026-05-17T" + text
			c, err := dp.Parse(full)
			must(t, err)
			written, err := datetime.DateTimeTextAs(c, z)
			must(t, err)
			d, err := dp.Parse(written)
			must(t, err)
			_, oc := c.Zone()
			_, od := d.Zone()
			if !c.Equal(d) || oc != od || (c.Location() == datetime.UnknownOffset()) != (d.Location() == datetime.UnknownOffset()) {
				t.Errorf("%s under %v: %q reads as %v", full, z, written, d)
			}
		}
	}
	// Under rfc9557 a Z is written Z and a -00:00 is written Z, which says what it said.
	for text, want := range map[string]string{"10:00:00Z": "10:00:00Z", "10:00:00-00:00": "10:00:00Z",
		"10:00:00+00:00": "10:00:00+00:00"} {
		v, _ := datetime.ParseOffsetTime(text)
		if got := v.String(); got != want {
			t.Errorf("%s is written %q, want %q", text, got, want)
		}
	}
	// Under rfc3339 a Z and a +00:00 are written Z, and a -00:00 is written -00:00.
	p, _ := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{ZReading: datetime.ZReadingRFC3339})
	for text, want := range map[string]string{"10:00:00Z": "10:00:00Z", "10:00:00+00:00": "10:00:00Z",
		"10:00:00-00:00": "10:00:00-00:00"} {
		v, _ := p.Parse(text)
		if got := v.TextAs(datetime.ZReadingRFC3339); got != want {
			t.Errorf("%s is written %q under rfc3339, want %q", text, got, want)
		}
	}
}

// The construction rule for a host value: a bare instant is the unknown offset, a value that
// names an offset other than 0 is known, and a 0 is known where the host's value tells it from the
// unknown offset, as time.UTC does against UnknownOffset(). The Go's time.Time holds the mark, so
// no writer asks the caller which a 0 is.
func TestTheConstructionRuleOfAHostValue(t *testing.T) {
	instant := time.Unix(1_779_000_000, 0)
	zones := map[string]struct {
		in      *time.Location
		unknown bool
		text    string
	}{
		"a bare instant, put at UnknownOffset": {datetime.UnknownOffset(), true, "Z"},
		"time.UTC":                             {time.UTC, false, "+00:00"},
		"a fixed zone of 0":                    {time.FixedZone("", 0), false, "+00:00"},
		"a named zone of 0":                    {time.FixedZone("UTC", 0), false, "+00:00"},
		"a zone of +05:30":                     {time.FixedZone("", 5*3600+1800), false, "+05:30"},
	}
	for name, tc := range zones {
		v := instant.In(tc.in)
		text, err := datetime.DateTimeText(v)
		must(t, err)
		if got := text[len(text)-len(tc.text):]; got != tc.text {
			t.Errorf("%s is written %q, want the offset %q", name, text, tc.text)
		}
		back, err := datetime.ParseDateTime(text)
		must(t, err)
		if (back.Location() == datetime.UnknownOffset()) != tc.unknown {
			t.Errorf("%s: %q reads back at %v", name, text, back.Location())
		}
	}
	// The location is the mark, and a trip through JSON loses it: the time.Time of the host writes
	// Z for a zero offset, which the host's read gives as time.UTC, a known 0.
	v := instant.In(datetime.UnknownOffset())
	out, err := json.Marshal(v)
	must(t, err)
	var viaJSON time.Time
	must(t, json.Unmarshal(out, &viaJSON))
	if viaJSON.Location() == datetime.UnknownOffset() {
		t.Error("the host's JSON keeps the unknown offset")
	}
	if text, _ := datetime.DateTimeText(viaJSON); text[len(text)-6:] != "+00:00" {
		t.Errorf("a time.Time that has lost the mark is written %q, a known 0", text)
	}
}

// The OffsetTime holds the mark in its fields, and NewOffsetTime takes it from the caller: the
// unknown offset only where the offset is 0.
func TestNewOffsetTimeTakesTheMark(t *testing.T) {
	if v, err := datetime.NewOffsetTime(1, 2, 3, 0, 0, true); err != nil || !v.UnknownOffset() {
		t.Errorf("the unknown offset: %v, %v", v, err)
	}
	if v, err := datetime.NewOffsetTime(1, 2, 3, 0, 0, false); err != nil || v.UnknownOffset() {
		t.Errorf("a known 0: %v, %v", v, err)
	}
	if _, err := datetime.NewOffsetTime(1, 2, 3, 0, 60, true); err == nil {
		t.Error("an unknown offset of 60 minutes was made")
	}
}

// DateTimeTextAs refuses a reading that is neither, with no text, and TextAs, which has no error to
// give, writes the default.
func TestAZReadingThatIsNeitherIsRefusedByTheWriter(t *testing.T) {
	now := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
	if text, err := datetime.DateTimeTextAs(now, datetime.ZReading(2)); err == nil || text != "" {
		t.Errorf("DateTimeTextAs of no reading wrote %q, %v", text, err)
	}
	v, _ := datetime.NewOffsetTime(10, 0, 0, 0, 0, true)
	if got := v.TextAs(datetime.ZReading(2)); got != "10:00:00Z" {
		t.Errorf("TextAs of no reading wrote %q, want the default", got)
	}
}
