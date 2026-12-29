package datetime_test

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// The -00:00 of RFC 3339 section 4.3 is known by the pointer of the location, and by no other
// mark. Each method of time.Time that the documentation says keeps it or loses it is run.
func TestTheUnknownOffsetAndWhatTheHostDoesWithIt(t *testing.T) {
	u := datetime.UnknownOffset()
	if u != datetime.UnknownOffset() || u == time.UTC || u == time.Local {
		t.Fatal("UnknownOffset is not one pointer of its own")
	}
	if u.String() != "-00:00" {
		t.Errorf("the name of the location is %q", u.String())
	}
	got, err := datetime.StandardDateTime.Parse("2026-05-17T10:30:15.25-00:00")
	must(t, err)
	if got.Location() != u {
		t.Fatal("a text of -00:00 is read at another location")
	}
	if _, offset := got.Zone(); offset != 0 {
		t.Errorf("the offset is %d", offset)
	}
	zulu, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15.25Z")
	known, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15.25+00:00")
	if zulu.Location() != u || known.Location() != time.UTC {
		t.Error("under the default, Z is not the unknown offset or +00:00 is not time.UTC")
	}
	// What is kept and what is lost, by the host's methods, each by its pointer.
	keeps := map[string]time.Time{
		"Add":       got.Add(time.Hour),
		"Add(0)":    got.Add(0),
		"AddDate":   got.AddDate(1, 2, 3),
		"AddDate 0": got.AddDate(0, 0, 0),
		"Round":     got.Round(time.Hour),
		"Round(0)":  got.Round(0),
		"Truncate":  got.Truncate(time.Hour),
		"a copy":    got,
	}
	for name, v := range keeps {
		if v.Location() != u {
			t.Errorf("%s loses -00:00", name)
		}
	}
	loses := map[string]time.Time{
		"UTC":       got.UTC(),
		"Local":     got.Local(),
		"In UTC":    got.In(time.UTC),
		"In Fixed":  got.In(time.FixedZone("", 0)),
		"In Local":  got.In(time.Local),
		"Unix":      time.Unix(got.Unix(), 0),
		"UnixMilli": time.UnixMilli(got.UnixMilli()),
		"Date":      time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("-00:00", 0)),
	}
	for name, v := range loses {
		if v.Location() == u {
			t.Errorf("%s keeps -00:00", name)
		}
	}
	// A trip through text, JSON, binary and gob loses it: the host writes and reads a zero offset
	// as
	// Z or +00:00.
	text, _ := got.MarshalText()
	var back time.Time
	must(t, back.UnmarshalText(text))
	if back.Location() == u || string(text) != "2026-05-17T10:30:15.25Z" {
		t.Errorf("MarshalText gives %s, read at %v", text, back.Location())
	}
	out, _ := json.Marshal(got)
	var viaJSON time.Time
	must(t, json.Unmarshal(out, &viaJSON))
	if viaJSON.Location() == u || string(out) != `"2026-05-17T10:30:15.25Z"` {
		t.Errorf("JSON gives %s, read at %v", out, viaJSON.Location())
	}
	binary, _ := got.MarshalBinary()
	var viaBinary time.Time
	must(t, viaBinary.UnmarshalBinary(binary))
	if viaBinary.Location() == u {
		t.Error("MarshalBinary keeps -00:00")
	}
	var buf bytes.Buffer
	must(t, gob.NewEncoder(&buf).Encode(got))
	var viaGob time.Time
	must(t, gob.NewDecoder(&buf).Decode(&viaGob))
	if viaGob.Location() == u {
		t.Error("gob keeps -00:00")
	}
	// The instant is the same in every case, so Equal holds and == does not.
	if !got.Equal(known) && got.Format(time.RFC3339Nano) != known.Format(time.RFC3339Nano) {
		t.Error("the instants differ")
	}
	if got == known || !got.Equal(known) {
		t.Error("== of -00:00 and +00:00, or Equal of them")
	}
	if got != zulu {
		t.Error("-00:00 and Z are two values under the default")
	}
	if s := got.Format(time.RFC3339Nano); s != "2026-05-17T10:30:15.25Z" {
		t.Errorf("Format writes %s, which the README says loses the mark", s)
	}
	// The text of the library writes it: Z under the default, and -00:00 under rfc3339.
	for name, v := range keeps {
		text, err := dateTimeText(v)
		as3339, err3339 := dateTimeTextAs(v, datetime.ZReadingRFC3339)
		if err != nil || err3339 != nil || !strings.HasSuffix(text, "Z") || !strings.HasSuffix(as3339, "-00:00") {
			t.Errorf("%s: %q, %q, %v, %v", name, text, as3339, err, err3339)
		}
	}
	// What is lost is a known 0: +00:00 under the default, and Z under rfc3339.
	for name, v := range loses {
		if _, offset := v.Zone(); offset != 0 {
			continue // The machine's own zone is not a zero offset.
		}
		text, err := dateTimeText(v)
		as3339, err3339 := dateTimeTextAs(v, datetime.ZReadingRFC3339)
		if err != nil || err3339 != nil || !strings.HasSuffix(text, "+00:00") || !strings.HasSuffix(as3339, "Z") {
			t.Errorf("%s: %q, %q, %v, %v", name, text, as3339, err, err3339)
		}
	}
	// A location of the same name and offset that this package did not give is no such location.
	other := time.Date(2026, 5, 17, 10, 30, 15, 250_000_000, time.FixedZone("-00:00", 0))
	if text, _ := dateTimeText(other); text != "2026-05-17T10:30:15.25+00:00" {
		t.Errorf("a location of the name -00:00 is %q", text)
	}
}

// A location is known by its pointer, which no caller can assign to: UnknownOffset is a function.
// Two hosts reads of one text have the one location for UnknownOffset, and for time.UTC, but the
// zone of an offset that is not a whole hour from -12 to +14 is a new one each time.
func TestTheLocationOfEachRead(t *testing.T) {
	a, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15+01:00")
	b, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15+01:00")
	if a != b {
		t.Error("== of one text read twice is false for +01:00, whose zone FixedZone shares")
	}
	c, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15+05:45")
	d, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15+05:45")
	if c == d || !c.Equal(d) {
		t.Error("== of one text read twice is true for +05:45, or Equal is false")
	}
	e, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15+15:00")
	f, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15+15:00")
	if e == f {
		t.Error("== of +15:00 read twice is true, which is past the hours that FixedZone shares")
	}
	for _, text := range []string{"2026-05-17T10:30:15Z", "2026-05-17T10:30:15z", "2026-05-17T10:30:15-00:00"} {
		v, _ := datetime.StandardDateTime.Parse(text)
		if v.Location() != datetime.UnknownOffset() {
			t.Errorf("%s is at %v", text, v.Location())
		}
	}
	if v, _ := datetime.StandardDateTime.Parse("2026-05-17T10:30:15+00:00"); v.Location() != time.UTC {
		t.Errorf("+00:00 is at %v", v.Location())
	}
	// No read gives time.Local, though the machine's own offset is the one that time.Parse would
	// take it for.
	_, offset := time.Now().Zone()
	for _, off := range []int{offset, 0, 3600} {
		var sign byte = '+'
		if off < 0 {
			sign, off = '-', -off
		}
		text := "2026-05-17T10:30:15" + string(sign) + twoDigits(off/3600) + ":" + twoDigits(off%3600/60)
		if v, err := datetime.StandardDateTime.Parse(text); err == nil && v.Location() == time.Local {
			t.Errorf("%s is read at time.Local", text)
		}
	}
}

func twoDigits(n int) string { return string([]byte{byte('0' + n/10), byte('0' + n%10)}) }

// A time.Time holds what the form cannot write. DateTimeText refuses each, and Format writes it in
// silence.
func TestDateTimeText(t *testing.T) {
	monrovia := time.FixedZone("LMT", -(44*60 + 30)) // 1960's offset, with seconds.
	for _, tc := range []struct {
		name   string
		t      time.Time
		want   string
		reason datetime.TextReason
	}{
		{"an ordinary one", time.Date(1985, 4, 12, 23, 20, 50, 520_000_000, time.UTC), "1985-04-12T23:20:50.52+00:00", ""},
		{"an offset", time.Date(1996, 12, 19, 16, 39, 57, 0, time.FixedZone("", -8*3600)), "1996-12-19T16:39:57-08:00", ""},
		{"an offset of the half hour", time.Date(2026, 1, 1, 0, 0, 0, 1, time.FixedZone("", 5*3600+1800)), "2026-01-01T00:00:00.000000001+05:30", ""},
		{"+23:59", time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 23*3600+59*60)), "2026-01-01T00:00:00+23:59", ""},
		{"-23:59", time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", -(23*3600+59*60))), "2026-01-01T00:00:00-23:59", ""},
		{"year 0000", time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC), "0000-01-01T00:00:00+00:00", ""},
		{"year 9999", time.Date(9999, 12, 31, 23, 59, 59, 999_999_999, time.UTC), "9999-12-31T23:59:59.999999999+00:00", ""},
		{"year -1", time.Date(-1, 12, 31, 23, 59, 59, 0, time.UTC), "", datetime.TextReasonYear},
		{"year 10000", time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), "", datetime.TextReasonYear},
		// The year is that of the value in its own offset, and not at UTC.
		{"year 10000 at UTC and 9999 in its own", time.Date(9999, 12, 31, 23, 0, 0, 0, time.FixedZone("", -3600)), "9999-12-31T23:00:00-01:00", ""},
		{"year 9999 at UTC and 10000 in its own", time.Date(10000, 1, 1, 0, 30, 0, 0, time.FixedZone("", 3600)), "", datetime.TextReasonYear},
		{"year 0000 at UTC and -1 in its own", time.Date(0, 1, 1, 0, 30, 0, 0, time.FixedZone("", 3600)).UTC(), "", datetime.TextReasonYear},
		{"year -1 at UTC and 0000 in its own", time.Date(0, 1, 1, 0, 0, 0, 0, time.FixedZone("", 3600)), "0000-01-01T00:00:00+01:00", ""},
		{"an offset with seconds", time.Date(1960, 1, 1, 0, 0, 0, 0, monrovia), "", datetime.TextReasonOffsetSeconds},
		{"an offset of 24 hours", time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 86400)), "", datetime.TextReasonOffsetRange},
		{"an offset of -24 hours", time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", -86400)), "", datetime.TextReasonOffsetRange},
		{"an offset past 24 hours with seconds", time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 86401)), "", datetime.TextReasonOffsetRange},
		{"an offset of 23:59:59", time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 86399)), "", datetime.TextReasonOffsetSeconds},
		{"year and offset", time.Date(10000, 1, 1, 0, 0, 0, 0, time.FixedZone("", 86400)), "", datetime.TextReasonYear},
		{"the zero time.Time", time.Time{}, "0001-01-01T00:00:00+00:00", ""},
		{"the Unix epoch", time.Unix(0, 0).UTC(), "1970-01-01T00:00:00+00:00", ""},
		{"the last instant", time.Unix(math.MaxInt64, 999_999_999).UTC(), "", datetime.TextReasonYear},
		{"the first instant", time.Unix(math.MinInt64, 0).UTC(), "", datetime.TextReasonYear},
		{"the last instant in +14:00", time.Unix(math.MaxInt64, 0).In(time.FixedZone("", 14*3600)), "", datetime.TextReasonYear},
		{"the first instant in -12:00", time.Unix(math.MinInt64, 0).In(time.FixedZone("", -12*3600)), "", datetime.TextReasonYear},
		{"a year that wraps in 32 bits to 2026", time.Unix(2026*31556952+int64(1<<32)*31556952, 0).UTC(), "", datetime.TextReasonYear},
		{"a year of 2^32 more than 0000, which an int of 32 bits wraps", time.Unix(1<<32*31556952+2026*31556952, 0).UTC(), "", datetime.TextReasonYear},
	} {
		text, err := dateTimeText(tc.t)
		if tc.reason == "" {
			if err != nil || text != tc.want {
				t.Errorf("%s: %q, %v, want %q", tc.name, text, err, tc.want)
			}
			continue
		}
		refusal, ok := err.(*datetime.TextError)
		if !ok || refusal.Reason != tc.reason || text != "" {
			t.Errorf("%s: %q, %v, want a *TextError of %s", tc.name, text, err, tc.reason)
		}
	}
	// What Format writes in silence, which is why DateTimeText is the writer.
	for _, v := range []time.Time{time.Date(-1, 12, 31, 0, 0, 0, 0, time.UTC), time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 0, 0, monrovia), time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 86400))} {
		if s := v.Format(time.RFC3339Nano); s == "" {
			t.Error("Format wrote nothing")
		}
	}
	if s := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano); s != "10000-01-01T00:00:00Z" {
		t.Errorf("Format writes %q for the year 10000", s)
	}
	if s := time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("", 86400)).Format(time.RFC3339Nano); s != "2026-01-01T00:00:00+24:00" {
		t.Errorf("Format writes %q for 24 hours", s)
	}
	if s := time.Date(-1, 12, 31, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano); s != "-0001-12-31T00:00:00Z" {
		t.Errorf("Format writes %q for the year -1", s)
	}
}

// The fraction is written in the fewest digits that state it, and a monotonic clock reading, which
// time.Now carries, changes nothing.
func TestDateTimeTextOfNow(t *testing.T) {
	now := time.Now()
	if now.Round(0) == now {
		t.Skip("this platform gives no monotonic clock reading")
	}
	a, err := dateTimeText(now)
	must(t, err)
	b, err := dateTimeText(now.Round(0))
	must(t, err)
	if a != b {
		t.Errorf("%s and %s", a, b)
	}
}

func TestDurationText(t *testing.T) {
	for _, tc := range []struct {
		d    time.Duration
		want string
	}{
		{0, "PT0S"}, {time.Hour + 30*time.Minute, "PT1H30M"}, {-time.Hour, "-PT1H"}, {1, "PT0.000000001S"},
		{-10, "-PT0.00000001S"}, {math.MaxInt64, "PT2562047H47M16.854775807S"},
		{-math.MaxInt64, "-PT2562047H47M16.854775807S"}, {504 * time.Hour, "PT504H"}, {61 * time.Second, "PT1M1S"},
		{time.Hour + 30*time.Second, "PT1H30S"}, {100*time.Hour + 1, "PT100H0.000000001S"},
		{1500 * time.Millisecond, "PT1.5S"}, {-1500 * time.Millisecond, "-PT1.5S"}, {time.Minute, "PT1M"},
	} {
		got, err := durationText(tc.d)
		if err != nil || got != tc.want {
			t.Errorf("%d: %q, %v, want %q", int64(tc.d), got, err, tc.want)
		}
	}
	// A time.Duration holds -2^63, one past the range of the library, whose negation is itself and
	// whose Abs is 2^63 - 1.
	min := time.Duration(math.MinInt64)
	if -min != min || min.Abs() != math.MaxInt64 {
		t.Errorf("the host: -min is %d and Abs is %d", int64(-min), int64(min.Abs()))
	}
	got, err := durationText(min)
	refusal, ok := err.(*datetime.TextError)
	if !ok || refusal.Reason != datetime.TextReasonMagnitude || got != "" {
		t.Errorf("%q, %v", got, err)
	}
	// The value just inside, which is read and written, is the one that a read can give.
	back, err := datetime.StandardDuration.Parse("-PT2562047H47M16.854775807S")
	if err != nil || back != min+1 {
		t.Errorf("%d, %v", int64(back), err)
	}
	// And the one past it is refused by a read, for its magnitude.
	if _, err := datetime.StandardDuration.Parse("-PT2562047H47M16.854775808S"); err == nil {
		t.Error("-2^63 nanoseconds is read")
	}
}
