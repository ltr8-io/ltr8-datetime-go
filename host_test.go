package datetime_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// hostCounts asks the host's own reads of the texts of the suite that have no option and no
// octets that are no text, for each format, and counts where it differs from the contract.
type hostCounts struct {
	accepted, refused     int
	takesWhatWeRefuse     int
	refusesWhatWeAccept   int
	differsWhereWeAccept  int
	takenWeRefuseExamples []string
}

// suiteTexts are the distinct texts of the cases of a format that hold input and state no option.
// Every octets case and every case of a lone surrogate is left out.
func suiteTexts(t *testing.T, format string) (accepted, refused []string) {
	t.Helper()
	read, err := readSuite(hubDirectory(t, hubName, hubVariable), formats)
	if err != nil {
		t.Fatal(err)
	}
	cases := read.cases
	seen := map[string]bool{}
	for _, c := range cases {
		if c.format != format || len(c.options) != 0 || !c.hasText || c.ofOctets || c.loneSurrogate || c.value != nil || seen[c.text] {
			continue
		}
		seen[c.text] = true
		if c.accepted != nil {
			accepted = append(accepted, c.text)
		} else {
			refused = append(refused, c.text)
		}
	}
	return accepted, refused
}

func count(texts []string, f func(string) bool) (n int) {
	for _, s := range texts {
		if f(s) {
			n++
		}
	}
	return n
}

// What the README says of time.Parse, run over the suite. The counts are of the cases of the suite
// that state no option and hold a text, which a lone surrogate or octets that are no UTF-8 are not.
func TestWhatTimeParseReads(t *testing.T) {
	accepted, refused := suiteTexts(t, "date")
	parses := func(layout string) func(string) bool {
		return func(s string) bool { _, err := time.Parse(layout, s); return err == nil }
	}
	got := func(layout string, texts []string) int { return count(texts, parses(layout)) }
	if len(accepted) != 259 || len(refused) != 423 {
		t.Errorf("dates: %d accepted, %d refused", len(accepted), len(refused))
	}
	if n := got(time.DateOnly, accepted); n != len(accepted) {
		t.Errorf("time.Parse(DateOnly) reads %d of %d dates", n, len(accepted))
	}
	if n := got(time.DateOnly, refused); n != 0 {
		t.Errorf("time.Parse(DateOnly) reads %d dates that are refused", n)
	}

	accepted, refused = suiteTexts(t, "date-time")
	if len(accepted) != 134 || len(refused) != 405 {
		t.Errorf("date-times: %d accepted, %d refused", len(accepted), len(refused))
	}
	takes := count(refused, parses(time.RFC3339Nano))
	refusesRight := len(accepted) - count(accepted, parses(time.RFC3339Nano))
	if takes != 9 || refusesRight != 5 {
		t.Errorf("time.Parse(RFC3339Nano) takes %d that are refused and refuses %d that are read", takes, refusesRight)
	}
	// What it takes: ten digits of fraction or more, a comma for the point, and an hour of one
	// digit.
	for _, text := range []string{"2026-01-01T00:00:00.1234567890Z", "2026-01-01T1:00:00Z", "2026-01-01T00:00:00,5Z",
		"2026-01-01T00:00:00.12345678901234567890Z"} {
		if _, err := time.Parse(time.RFC3339Nano, text); err != nil {
			t.Errorf("time.Parse refuses %q: %v", text, err)
		}
		if datetime.StandardDateTime.Valid(text) {
			t.Errorf("the library reads %q", text)
		}
	}
	// What it refuses: "t" and "z", which RFC 3339 section 5.6's note admits, and a leap second,
	// which
	// the library refuses too.
	for _, text := range []string{"2026-01-01t00:00:00Z", "2026-01-01T00:00:00z", "2026-01-01t00:00:00z"} {
		if _, err := time.Parse(time.RFC3339Nano, text); err == nil {
			t.Errorf("time.Parse reads %q", text)
		}
		if !datetime.StandardDateTime.Valid(text) {
			t.Errorf("the library refuses %q", text)
		}
	}
	if _, err := time.Parse(time.RFC3339Nano, "1990-12-31T23:59:60Z"); err == nil {
		t.Error("time.Parse reads a leap second")
	}

	// A time has no type of the host's, and time.Parse of its layout reads a time of day alone,
	// with
	// the year 0.
	if v, err := time.Parse("15:04:05Z07:00", "10:00:00+05:30"); err != nil || v.Year() != 0 {
		t.Errorf("%v, %v", v, err)
	}
	// time.Parse gives time.Local where the offset is the machine's own, and the library never
	// does.
	local := time.FixedZone("Test", 5*3600+1800)
	old := time.Local
	time.Local = local
	defer func() { time.Local = old }()
	v, err := time.Parse(time.RFC3339, "2026-01-01T00:00:00+05:30")
	if err != nil || v.Location() != local {
		t.Errorf("time.Parse gives %v, %v", v.Location(), err)
	}
	w, err := datetime.StandardDateTime.Parse("2026-01-01T00:00:00+05:30")
	if err != nil || w.Location() == local {
		t.Errorf("the library gives %v, %v", w.Location(), err)
	}
}

// Format writes in silence what DateTimeText refuses, and writes +00:00 as Z.
func TestWhatFormatWrites(t *testing.T) {
	accepted, _ := suiteTexts(t, "date-time")
	differs := 0
	for _, text := range accepted {
		v, err := datetime.StandardDateTime.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		written, err := dateTimeText(v)
		if err != nil {
			t.Fatal(err)
		}
		if v.Format(time.RFC3339Nano) != written {
			differs++
			if !strings.HasSuffix(written, "+00:00") {
				t.Errorf("%q: Format writes %q, the library %q", text, v.Format(time.RFC3339Nano), written)
			}
		}
	}
	if differs != 3 {
		t.Errorf("Format differs for %d of the %d date-times read, which the README says are three, of +00:00", differs, len(accepted))
	}
}

// time.ParseDuration reads other texts than the library does, and none of the library's.
func TestWhatParseDurationReads(t *testing.T) {
	accepted, refused := suiteTexts(t, "duration")
	if n := count(accepted, func(s string) bool { _, err := time.ParseDuration(s); return err == nil }); n != 0 {
		t.Errorf("time.ParseDuration reads %d of the %d durations", n, len(accepted))
	}
	// The one text of the suite's that is its own, "1h30m", which the family host-patterns asks.
	if n := count(refused, func(s string) bool { _, err := time.ParseDuration(s); return err == nil }); n != 1 {
		t.Errorf("time.ParseDuration reads %d that are refused", n)
	}
	for _, text := range []string{"1h30m", "1.5s", "-1h", "+1h", "0", "1h30m0s", "5ns", "1µs", "100us"} {
		if _, err := time.ParseDuration(text); err != nil {
			t.Errorf("time.ParseDuration refuses %q: %v", text, err)
		}
		if datetime.StandardDuration.Valid(text) {
			t.Errorf("the library reads %q", text)
		}
	}
	d := 90 * time.Minute
	if d.String() != "1h30m0s" {
		t.Errorf("%q", d.String())
	}
	if text, _ := durationText(d); text != "PT1H30M" {
		t.Errorf("%q", text)
	}
}

// time.Time.UnmarshalJSON, which encoding/json calls, reads time.Parse's RFC 3339, and its
// MarshalJSON writes Format's. time.Duration is an integer of nanoseconds. A caller who holds the
// library's text keeps a string.
func TestWhatTheHostsJSONReadsAndWrites(t *testing.T) {
	accepted, refused := suiteTexts(t, "date-time")
	reads := func(s string) bool {
		var v time.Time
		return json.Unmarshal([]byte(`"`+s+`"`), &v) == nil
	}
	if takes, refuses := count(refused, reads), len(accepted)-count(accepted, reads); takes != 9 || refuses != 5 {
		t.Errorf("time.Time.UnmarshalJSON takes %d that are refused and refuses %d that are read", takes, refuses)
	}
	// It reads what time.Parse does: ten digits of fraction, a comma, an hour of one digit.
	for _, text := range []string{"2026-01-01T00:00:00.1234567890Z", "2026-01-01T1:00:00Z", "2026-01-01T00:00:00,5Z"} {
		if !reads(text) {
			t.Errorf("UnmarshalJSON refuses %q", text)
		}
	}
	v, _ := datetime.StandardDateTime.Parse("2026-01-01T00:00:00-00:00")
	out, err := json.Marshal(v)
	if err != nil || string(out) != `"2026-01-01T00:00:00Z"` {
		t.Errorf("%s, %v", out, err)
	}
	out, err = json.Marshal(90 * time.Minute)
	if err != nil || string(out) != `5400000000000` {
		t.Errorf("%s, %v", out, err)
	}
	var d time.Duration
	if json.Unmarshal([]byte(`"PT1H"`), &d) == nil || json.Unmarshal([]byte(`"1h"`), &d) == nil {
		t.Error("a duration is read from a string")
	}
	if err := json.Unmarshal([]byte(`5400000000000`), &d); err != nil || d != 90*time.Minute {
		t.Errorf("%v, %v", d, err)
	}
	// The year of the time.Time that the form cannot write is written by the host as it is.
	big := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := json.Marshal(big); err == nil {
		t.Error("MarshalJSON writes the year 10000")
	}
}

// == of two time.Time compares the pointer of the location, which the README says to leave to
// Equal.
func TestEqualityOfTimes(t *testing.T) {
	a, _ := datetime.StandardDateTime.Parse("2026-01-01T00:00:00+05:45")
	b, _ := datetime.StandardDateTime.Parse("2026-01-01T00:00:00+05:45")
	c, _ := datetime.StandardDateTime.Parse("2026-01-01T00:00:00+01:00")
	d, _ := datetime.StandardDateTime.Parse("2026-01-01T00:00:00+01:00")
	if a == b || !a.Equal(b) || c != d || !c.Equal(d) {
		t.Error("== of the same text read twice: false for +05:45, true for +01:00; Equal true for both")
	}
	z, _ := datetime.StandardDateTime.Parse("2026-01-01T01:00:00Z")
	e, _ := datetime.StandardDateTime.Parse("2026-01-01T02:00:00+01:00")
	if z == e || !z.Equal(e) {
		t.Error("one instant in two offsets is == or not Equal")
	}
}

// A driver that answers one value, so that Rows.Scan is run.
type valueDriver struct{ value driver.Value }

func (d valueDriver) Open(string) (driver.Conn, error) { return valueConn(d), nil }

type valueConn struct{ value driver.Value }

func (c valueConn) Prepare(string) (driver.Stmt, error) { return valueStmt(c), nil }
func (valueConn) Close() error                          { return nil }
func (valueConn) Begin() (driver.Tx, error)             { return nil, io.ErrUnexpectedEOF }

type valueStmt struct{ value driver.Value }

func (valueStmt) Close() error                                { return nil }
func (valueStmt) NumInput() int                               { return 0 }
func (valueStmt) Exec([]driver.Value) (driver.Result, error)  { return nil, io.ErrUnexpectedEOF }
func (s valueStmt) Query([]driver.Value) (driver.Rows, error) { return &valueRows{value: s.value}, nil }

type valueRows struct {
	value driver.Value
	done  bool
}

func (*valueRows) Columns() []string { return []string{"v"} }
func (*valueRows) Close() error      { return nil }
func (r *valueRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.value
	return nil
}

var driverNumber int

func scan(t *testing.T, value driver.Value, into any) error {
	t.Helper()
	driverNumber++
	name := fmt.Sprintf("datetime-test-%d", driverNumber)
	sql.Register(name, valueDriver{value})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.QueryContext(context.Background(), "select")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatal("no row")
	}
	return rows.Scan(into)
}

// database/sql's Rows.Scan puts a text into a type that is a string, and a decimal text of
// nanoseconds into a time.Duration, which is an int64. It reads no text as a Date, an OffsetTime or
// a Period, which have no Scan; it reads a time.Time from a time.Time alone. The README says that
// the text itself is given to Parse.
func TestWhatRowsScanReads(t *testing.T) {
	var d time.Duration
	if err := scan(t, "5400000000000", &d); err != nil || d != 90*time.Minute {
		t.Errorf("a decimal text of nanoseconds: %v, %v", d, err)
	}
	d = 0
	if err := scan(t, int64(5400000000000), &d); err != nil || d != 90*time.Minute {
		t.Errorf("an int64: %v, %v", d, err)
	}
	for _, text := range []string{"PT1H", "1h30m", " 1", "1_0", "1e3", "0x10"} {
		d = 0
		if err := scan(t, text, &d); err == nil {
			t.Errorf("a time.Duration is scanned from %q: %v", text, d)
		}
	}
	// A sign is read, which RFC 3339 has none for a count.
	for text, want := range map[string]time.Duration{"+1": 1, "-1": -1, "007": 7} {
		d = 0
		if err := scan(t, text, &d); err != nil || d != want {
			t.Errorf("%q: %v, %v", text, d, err)
		}
	}
	var v time.Time
	if err := scan(t, "2026-01-01T00:00:00Z", &v); err == nil {
		t.Errorf("a time.Time is scanned from a text: %v", v)
	}
	want := time.Date(2026, 1, 1, 0, 0, 0, 0, datetime.UnknownOffset())
	if err := scan(t, want, &v); err != nil || v != want {
		t.Errorf("a time.Time from a time.Time: %v, %v", v, err)
	}
	var date datetime.Date
	if err := scan(t, "2026-01-01", &date); err == nil {
		t.Errorf("a Date is scanned from a text: %v", date)
	}
	var clock datetime.OffsetTime
	if err := scan(t, "10:00:00Z", &clock); err == nil {
		t.Errorf("an OffsetTime is scanned from a text: %v", clock)
	}
	var p datetime.Period
	if err := scan(t, "P1Y", &p); err == nil {
		t.Errorf("a Period is scanned from a text: %v", p)
	}
	// A string takes any text, so the caller who scans one gives the string to ParseDate.
	var s string
	if err := scan(t, "2026-02-30", &s); err != nil || s != "2026-02-30" {
		t.Errorf("%q, %v", s, err)
	}
	if _, err := datetime.StandardDate.Parse(s); err == nil {
		t.Error("the text of a string is no date")
	}
}
