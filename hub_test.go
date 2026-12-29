package datetime_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

const hubName = "ltr8-datetime"
const hubVariable = "LTR8_HUB_DATETIME"

var (
	dateTimeReasons = []string{"DIGIT", "SEPARATOR", "OFFSET", "END", "TRAILING", "FRACTION_LENGTH", "MONTH", "DAY", "HOUR",
		"MINUTE", "SECOND", "LEAP_SECOND", "OFFSET_HOUR", "OFFSET_MINUTE"}
	spanReasons = []string{"DIGIT", "DESIGNATOR", "COMPONENT", "ORDER", "END", "TRAILING", "EMPTY"}
	bounds      = []string{"min", "exclusive_min", "max", "exclusive_max"}
)

// withNames is the names that a list is made of, and then those added.
func withNames(list []string, more ...string) []string { return append(slices.Clone(list), more...) }

var formats = map[string]suiteFormat{
	"date": {
		options:     bounds,
		reasons:     withNames(dateTimeReasons, "YEAR"),
		constraints: bounds,
		indexed:     true,
		writes:      true,
	},
	"time": {
		options:     withNames(bounds, "fraction_digits", "z_reading"),
		reasons:     dateTimeReasons,
		constraints: withNames(bounds, "fraction_digits"),
		indexed:     true,
		writes:      true,
	},
	"date-time": {
		options:     withNames(bounds, "fraction_digits", "z_reading"),
		reasons:     withNames(dateTimeReasons, "YEAR"),
		constraints: withNames(bounds, "fraction_digits"),
		indexed:     true,
		writes:      true,
	},
	"duration": {
		options:     withNames(bounds, "min_length", "max_length", "fraction_digits", "multiple_of"),
		reasons:     withNames(spanReasons, "FRACTION_LENGTH", "MAGNITUDE"),
		constraints: withNames(bounds, "min_length", "max_length", "fraction_digits", "multiple_of"),
		defaults:    []string{"max_length"},
		indexed:     true,
		writes:      true,
	},
	"period": {
		options:     withNames(bounds, "min_length", "max_length", "multiple_of"),
		reasons:     withNames(spanReasons, "MONTHS_RANGE"),
		constraints: withNames(bounds, "min_length", "max_length", "multiple_of"),
		defaults:    []string{"max_length"},
		indexed:     true,
		writes:      true,
	},
	"epoch-seconds": {
		options:     withNames(bounds, "min_length", "max_length", "allow_leading_zeros", "max_digits"),
		reasons:     []string{"DIGIT", "FRACTION"},
		constraints: withNames(bounds, "min_length", "max_length"),
		defaults:    []string{"max_length", "min", "max"},
		indexed:     true,
		writes:      true,
	},
}

// The cases of the suite at the commit that scripts/fetch-references.sh pins, by family and by
// format, as the hub's README counts them. A moved pin changes them, and shows here what it brings.
var wantCases = map[string]int{
	"choice-duration-forms": 16, "choice-fraction-length": 22, "choice-leap-second": 11, "choice-length-limit": 200,
	"choice-span-range": 29, "choice-writing": 46, "choice-z-reading": 812, "date-fields": 428, "date-grammar": 122,
	"date-time-grammar": 192, "duration-grammar": 375, "duration-values": 43, "epoch-seconds-digits": 360,
	"epoch-seconds-grammar": 394, "epoch-seconds-leading-zeros": 75, "epoch-seconds-length": 92,
	"epoch-seconds-options": 357, "epoch-seconds-range": 127, "epoch-seconds-writing": 33, "first-fault": 35,
	"fractions": 108, "host-patterns": 322, "host-values": 328, "module-tables": 98, "octets": 457, "offsets": 72,
	"options": 513, "period-grammar": 158, "period-values": 22, "rfc-examples": 9, "sampled": 399, "time-fields": 99,
	"time-grammar": 461,
}

var wantFormats = map[string]int{"date": 872, "time": 1549, "date-time": 1283, "duration": 1061, "period": 599,
	"epoch-seconds": 1451}

const wantCasesTotal = 6815

// The capabilities of the suite, and the cases that each marks.
var wantMarked = map[string]int{"octets": 511, "lone_surrogates": 27, "YEAR": 8, "MAGNITUDE": 4, "MONTHS_RANGE": 2,
	"FRACTION": 15, "epoch_seconds": 1451, "max_digits": 360}

// The port's declarations of what it lacks, which docs/differences.md of the hub states. A Go
// string is bytes and holds no lone surrogate; a time.Duration holds -2^63 and no more than
// 2^63 - 1 in magnitude, and its one value past the library's range is tested by TestDurationText;
// and a Period is 32 bits of months.
var declared = []string{"lone_surrogates", "MAGNITUDE", "MONTHS_RANGE"}

const (
	// wantSkipped is the cases that the declarations mark: the 27 of a lone surrogate, 7 of them of
	// a count of seconds, and the values past a duration's and a period's range.
	wantSkipped = 27 + 4 + 2
	// wantOctets is the cases of the capability this port has that are run, which the one read of a
	// string serves, and their number is asserted: all of them.
	wantOctets = 511
	// wantNegative is the cases that state a length, fraction_digits or max_digits below 0, which
	// this port's int64 holds and refuses: the contract's ten.
	wantNegative = 10
	// wantYear is the cases of a year that the form cannot write, which this port asks, since a
	// Date and a time.Time hold a year of any sign.
	wantYear = 8
)

type result struct {
	files, cases, run, passed, negative, octets, year int
	skipped                                           int
	marked                                            map[string]int // Cases a capability marks.
	perFamily, perFormat                              map[string]int
	failures                                          []string
	faults                                            []string
}

// marks says which capabilities of the suite a case marks, by its content as the contract says.
func marks(c suiteCase) (names []string) {
	if c.ofOctets {
		names = append(names, "octets")
	}
	if c.loneSurrogate {
		names = append(names, "lone_surrogates")
	}
	if c.value != nil && c.reason != "" {
		names = append(names, c.reason)
	}
	if c.format == "epoch-seconds" {
		names = append(names, "epoch_seconds")
		if _, ok := c.options["max_digits"]; ok {
			names = append(names, "max_digits")
		}
	}
	return names
}

// listedLimits are the refusals that the hub's README lists under "The limits", by their reason,
// and the formats each reads. A refusal for one is a *datetime.LimitError, and no other is.
var listedLimits = map[string][]string{}

// readLimits reads the README's list of limits: a row of a table of Refusal, Reads, What it holds
// and Bound, in the section of that name.
func readLimits(readme string) map[string][]string {
	limits := map[string][]string{}
	_, after, ok := strings.Cut(readme, "\n## The limits\n")
	if !ok {
		return limits
	}
	section, _, _ := strings.Cut(after, "\n## ")
	for _, m := range regexp.MustCompile("(?m)^\\| `([A-Z_]+)` \\| ([^|]+) \\| [^|]+ \\| [^|]+ \\|$").FindAllStringSubmatch(section, -1) {
		for _, name := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(m[2], -1) {
			limits[m[1]] = append(limits[m[1]], name[1])
		}
	}
	return limits
}

// judgeHub asks the library every case of the suite of the hub checked out at hub.
func judgeHub(hub string) (*result, error) {
	if readme, err := os.ReadFile(filepath.Join(hub, "conformance", "cases", "README.md")); err == nil {
		listedLimits = readLimits(string(readme))
	}
	cases, err := readSuite(hub, formats)
	res := &result{cases: len(cases), perFamily: map[string]int{}, perFormat: map[string]int{},
		marked: map[string]int{}}
	if err != nil {
		res.faults = strings.Split(err.Error(), "\n")
	}
	entries, dirErr := os.ReadDir(filepath.Join(hub, "conformance", "cases"))
	if dirErr != nil {
		return nil, dirErr
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			res.files++
		}
	}
	for _, c := range cases {
		family, _, _ := strings.Cut(c.id, ".")
		res.perFamily[family]++
		res.perFormat[c.format]++
		skip := false
		for _, name := range marks(c) {
			res.marked[name]++
			skip = skip || slices.Contains(declared, name)
		}
		if skip {
			res.skipped++
			continue
		}
		if c.ofOctets {
			res.octets++
		}
		res.run++
		if c.value != nil && c.reason == "YEAR" {
			res.year++
		}
		negative, err := ask(c)
		if negative {
			res.negative++
		}
		if err != nil {
			res.failures = append(res.failures, fmt.Sprintf("%s: %v", c.id, err))
			continue
		}
		res.passed++
	}
	return res, nil
}

func TestHub(t *testing.T) {
	hub := hubDirectory(t, hubName, hubVariable)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range res.faults {
		t.Errorf("the suite is at fault: %s", fault)
	}
	for _, failure := range res.failures {
		t.Error(failure)
	}
	for _, problem := range countsFault(res) {
		t.Error(problem)
	}
	readme, err := os.ReadFile(filepath.Join(hub, "conformance", "cases", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	checkAgainstReadme(t, string(readme))
	if want := map[string][]string{"FRACTION_LENGTH": {"date-time", "duration", "time"}, "MAGNITUDE": {"duration"},
		"MONTHS_RANGE": {"period"}}; !maps.EqualFunc(listedLimits, want, func(a, b []string) bool {
		return slices.Equal(slices.Sorted(slices.Values(a)), b)
	}) {
		t.Errorf("the README's limits are %v, want %v", listedLimits, want)
	}
	t.Logf("%d files, %d cases: %d ran, %d passed, %d skipped (%d of octets run, %d of an option below 0)",
		res.files, res.cases, res.run, res.passed, res.skipped, res.octets, res.negative)
}

// countsFault says where the suite is not the one these counts are of: a moved pin, or a suite of
// which a file is gone.
func countsFault(res *result) (problems []string) {
	if !maps.Equal(res.perFamily, wantCases) {
		problems = append(problems, fmt.Sprintf("the cases by family:\n got %v\nwant %v", res.perFamily, wantCases))
	}
	if !maps.Equal(res.perFormat, wantFormats) {
		problems = append(problems, fmt.Sprintf("the cases by format:\n got %v\nwant %v", res.perFormat, wantFormats))
	}
	if !maps.Equal(res.marked, wantMarked) {
		problems = append(problems, fmt.Sprintf("the cases a capability marks:\n got %v\nwant %v", res.marked, wantMarked))
	}
	// A declaration that marks no case fails the reader.
	for _, name := range declared {
		if res.marked[name] == 0 {
			problems = append(problems, "the declaration of "+name+" marks no case")
		}
	}
	if res.files != len(wantCases) {
		problems = append(problems, fmt.Sprintf("%d files, want %d", res.files, len(wantCases)))
	}
	if res.cases != wantCasesTotal {
		problems = append(problems, fmt.Sprintf("%d cases, want %d", res.cases, wantCasesTotal))
	}
	if res.skipped != wantSkipped {
		problems = append(problems, fmt.Sprintf("%d cases skipped, want %d", res.skipped, wantSkipped))
	}
	if res.run != wantCasesTotal-wantSkipped {
		problems = append(problems, fmt.Sprintf("%d cases ran, want %d", res.run, wantCasesTotal-wantSkipped))
	}
	if res.run != res.passed+len(res.failures) {
		problems = append(problems, fmt.Sprintf("%d ran, %d passed and %d failed", res.run, res.passed, len(res.failures)))
	}
	if res.octets != wantOctets {
		problems = append(problems, fmt.Sprintf("%d cases of octets ran, want %d", res.octets, wantOctets))
	}
	if res.negative != wantNegative {
		problems = append(problems, fmt.Sprintf("%d cases of an option below 0 ran, want %d", res.negative, wantNegative))
	}
	if res.year != wantYear {
		problems = append(problems, fmt.Sprintf("%d cases of a year the form cannot write ran, want %d", res.year, wantYear))
	}
	return problems
}

// The README of the hub counts what these constants count, so a moved pin that changes one and not
// the other is found.
func checkAgainstReadme(t *testing.T, readme string) {
	t.Helper()
	families := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| \\[`([^`]+)`\\]\\([^)]+\\) \\| ([0-9,]+) \\|").
		FindAllStringSubmatch(readme, -1) {
		families[m[1]], _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	}
	if !maps.Equal(families, wantCases) {
		t.Errorf("the README's families:\n got %v\nwant %v", families, wantCases)
	}
	if m := regexp.MustCompile(`(?m)^\| Total \| ([0-9,]+) \|`).FindStringSubmatch(readme); m == nil ||
		strings.ReplaceAll(m[1], ",", "") != strconv.Itoa(wantCasesTotal) {
		t.Errorf("the README's total is %v, want %d", m, wantCasesTotal)
	}
	capabilities := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\| ([0-9,]+) \\|").FindAllStringSubmatch(readme, -1) {
		capabilities[m[1]], _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	}
	if !maps.Equal(capabilities, wantMarked) {
		t.Errorf("the README's capabilities:\n got %v\nwant %v", capabilities, wantMarked)
	}
}

// The suite is the commit that the script pins, unless a directory is named to try a change to the
// suite before it is pinned.
func TestTheSuiteIsAtItsPin(t *testing.T) {
	if os.Getenv(hubVariable) != "" {
		t.Log("another checkout of the hub is named, which the pin does not hold")
		return
	}
	script, err := os.ReadFile(filepath.Join("scripts", "fetch-references.sh"))
	if err != nil {
		t.Fatal(err)
	}
	pin := regexp.MustCompile(`(?m)^HUB_PIN="([0-9a-f]{40})"$`).FindSubmatch(script)
	if pin == nil {
		t.Fatal("the script pins no commit by its full SHA")
	}
	dir := hubDirectory(t, hubName, hubVariable)
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("the suite is no checkout of the hub: %v", err)
	}
	if got := strings.TrimSpace(string(head)); got != string(pin[1]) {
		t.Errorf("the suite is at %s, and the script pins %s", got, pin[1])
	}
}

// A suite that is not there is a failure and not a pass, and a failure and not a skip.
func TestAMissingSuiteFails(t *testing.T) {
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, "conformance", "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if res, err := judgeHub(empty); err == nil && len(res.faults) == 0 {
		t.Error("a suite with no README passed")
	}
	readme := "The cases are written to version 2 of the case format.\n"
	if err := os.WriteFile(filepath.Join(empty, "conformance", "cases", "README.md"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := judgeHub(empty)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.faults) == 0 || len(countsFault(res)) == 0 {
		t.Error("a suite of no case passed")
	}
	// A directory with no checkout is an error, which hubDirectory fails the test with, and does
	// not skip it for.
	t.Setenv(hubVariable, "")
	t.Chdir(t.TempDir())
	if dir, err := findHub(hubName, hubVariable); err == nil || dir != "" ||
		!strings.Contains(err.Error(), "fetch-references.sh fetches it") {
		t.Errorf("a suite that is not fetched is %q, %v", dir, err)
	}
	var seen recorder
	if got := hubDirectory(&seen, hubName, hubVariable); got != "" || seen.failed != 1 || seen.skipped != 0 {
		t.Errorf("hubDirectory gives %q, fails %d times and skips %d, want none, once and never",
			got, seen.failed, seen.skipped)
	}
	t.Setenv(hubVariable, empty)
	if dir, err := findHub(hubName, hubVariable); err != nil || dir != empty {
		t.Errorf("a named checkout is %q, %v", dir, err)
	}
}

// recorder is a failer that keeps what it is told, so that a test can see that hubDirectory fails
// and does not skip.
type recorder struct{ failed, skipped int }

func (*recorder) Helper()        {}
func (r *recorder) Fatal(...any) { r.failed++ }
func (r *recorder) Skip(...any)  { r.skipped++ }

// A format of the library, as the reader asks it: every read in its three forms, and the writes.
// Each is a closure over one *XFormat, so that the reader asks one format the way it asks another.
type asked struct {
	reads  []namedRead
	writes writes
}

// A namedRead is one read of a text: its name, how far the index of a refusal is moved by the text
// that stands before the range, and the call. A Try read answers no error, and is held to answer
// false where the case refuses; zero is what each answers beside a refusal.
type namedRead struct {
	by   string
	try  bool
	zero any
	// string says that the read answers the text as it was given, and not a value.
	string bool
	call   func(text string) answer
}

type answer struct {
	v   any
	err error
	ok  bool
}

func errorAnswer[V any](v V, err error) answer { return answer{v: v, err: err, ok: err == nil} }
func tryAnswer[V any](v V, ok bool) answer     { return answer{v: v, ok: ok} }

// The text a range read is given: the case's text with this before it and after it. A digit and a
// character beyond U+FFFF stand before, so that a port that counts an index in another unit is
// found, and digits after, so that one that reads past the range's end is.
const (
	before = "5\U0001F600"
	after  = "00"
)

// whole, inRange and inBytes put a read of a text to each of the three forms.
func whole[V any](f func(string) (V, error)) func(string) answer {
	return func(s string) answer { return errorAnswer(f(s)) }
}

func inRange[V any](f func(string, int, int) (V, error)) func(string) answer {
	return func(s string) answer { return errorAnswer(f(before+s+after, len(before), len(before)+len(s))) }
}

func inBytes[V any](f func([]byte, int, int) (V, error)) func(string) answer {
	return func(s string) answer {
		return errorAnswer(f([]byte(before+s+after), len(before), len(before)+len(s)))
	}
}

func tryWhole[V any](f func(string) (V, bool)) func(string) answer {
	return func(s string) answer { return tryAnswer(f(s)) }
}

func tryRange[V any](f func(string, int, int) (V, bool)) func(string) answer {
	return func(s string) answer { return tryAnswer(f(before+s+after, len(before), len(before)+len(s))) }
}

func tryBytes[V any](f func([]byte, int, int) (V, bool)) func(string) answer {
	return func(s string) answer {
		return tryAnswer(f([]byte(before+s+after), len(before), len(before)+len(s)))
	}
}

// The forms of a read, by the suffix of their name, and whether the index of a refusal is moved.
func forms[V any](name string, zero any, isString bool, p func(string) (V, error), pr func(string, int, int) (V, error),
	pb func([]byte, int, int) (V, error), t func(string) (V, bool), tr func(string, int, int) (V, bool),
	tb func([]byte, int, int) (V, bool)) []namedRead {
	return []namedRead{
		{by: name, zero: zero, string: isString, call: whole(p)},
		{by: name + "Range", zero: zero, string: isString, call: inRange(pr)},
		{by: name + "Bytes", zero: zero, string: isString, call: inBytes(pb)},
		{by: "Try" + name, try: true, zero: zero, string: isString, call: tryWhole(t)},
		{by: "Try" + name + "Range", try: true, zero: zero, string: isString, call: tryRange(tr)},
		{by: "Try" + name + "Bytes", try: true, zero: zero, string: isString, call: tryBytes(tb)},
	}
}

// moved says how far a read moves the index of a refusal: a read of a range is of the larger text.
func (r namedRead) moved() int {
	if strings.HasSuffix(r.by, "Range") || strings.HasSuffix(r.by, "Bytes") {
		return len(before)
	}
	return 0
}

// formatOf is what every format of the library answers, of its value V.
type formatOf[V any] interface {
	Parse(string) (V, error)
	ParseRange(string, int, int) (V, error)
	ParseBytes([]byte, int, int) (V, error)
	TryParse(string) (V, bool)
	TryParseRange(string, int, int) (V, bool)
	TryParseBytes([]byte, int, int) (V, bool)
	ParseString(string) (string, error)
	ParseStringRange(string, int, int) (string, error)
	ParseStringBytes([]byte, int, int) (string, error)
	TryParseString(string) (string, bool)
	TryParseStringRange(string, int, int) (string, bool)
	TryParseStringBytes([]byte, int, int) (string, bool)
	Valid(string) bool
	ValidRange(string, int, int) bool
	ValidBytes([]byte, int, int) bool
	Append([]byte, V) ([]byte, error)
	AppendString([]byte, string) ([]byte, error)
	Writable(V) bool
	WritableString(string) bool
}

// The writes of a format, of a value of any of the five types.
type writes struct {
	append         func(dst []byte, v any) ([]byte, error)
	appendParts    func(dst []byte, v any) ([]byte, error) // nil where a value has no parts to write.
	appendString   func(dst []byte, text string) ([]byte, error)
	writable       func(v any) bool
	writableParts  func(v any) bool
	writableString func(text string) bool
}

// askedOf makes what the reader asks of a format, with its reads by a value function, and a
// narrower read where it has one, made by the caller, and the writes of the value's parts.
func askedOf[V any](f formatOf[V], zero V, extra []namedRead, parts func(dst []byte, v V) ([]byte, error),
	writableParts func(v V) bool) asked {
	reads := []namedRead{
		{by: "Valid", try: true, zero: zero, call: func(s string) answer {
			return answer{v: zero, ok: f.Valid(s)}
		}},
		{by: "ValidRange", try: true, zero: zero, call: func(s string) answer {
			return answer{v: zero, ok: f.ValidRange(before+s+after, len(before), len(before)+len(s))}
		}},
		{by: "ValidBytes", try: true, zero: zero, call: func(s string) answer {
			return answer{v: zero, ok: f.ValidBytes([]byte(before+s+after), len(before), len(before)+len(s))}
		}},
	}
	reads = append(reads, forms("Parse", any(zero), false, f.Parse, f.ParseRange, f.ParseBytes, f.TryParse,
		f.TryParseRange, f.TryParseBytes)...)
	reads = append(reads, forms("ParseString", any(""), true, f.ParseString, f.ParseStringRange,
		f.ParseStringBytes, f.TryParseString, f.TryParseStringRange, f.TryParseStringBytes)...)
	reads = append(reads, extra...)
	w := writes{
		append:         func(dst []byte, v any) ([]byte, error) { return f.Append(dst, v.(V)) },
		appendString:   f.AppendString,
		writable:       func(v any) bool { return f.Writable(v.(V)) },
		writableString: f.WritableString,
	}
	if parts != nil {
		w.appendParts = func(dst []byte, v any) ([]byte, error) { return parts(dst, v.(V)) }
		w.writableParts = func(v any) bool { return writableParts(v.(V)) }
	}
	return asked{reads: reads, writes: w}
}

// locationOf is the location the reader gives a date-time of an offset in minutes.
func locationOf(offsetMinutes int, unknown bool) *time.Location {
	switch {
	case unknown:
		return datetime.UnknownOffset()
	case offsetMinutes == 0:
		return time.UTC
	}
	return time.FixedZone("", offsetMinutes*60)
}

func mustDate(year int64, month, day int) any {
	d, err := datetime.NewDate(year, month, day)
	if err != nil {
		panic(err)
	}
	return d
}

func mustTime(hour, minute, second, nanosecond, offset int, unknown bool) any {
	t, err := datetime.NewOffsetTime(hour, minute, second, nanosecond, offset, unknown)
	if err != nil {
		panic(err)
	}
	return t
}

func dateTimeOfParts(year int64, month, day, hour, minute, second, nanosecond, offset int, unknown bool) any {
	return time.Date(int(year), time.Month(month), day, hour, minute, second, nanosecond, locationOf(offset, unknown))
}

func dateValue(year int64, month, day int) any { return mustDate(year, month, day) }

func timeValue(hour, minute, second, nanosecond, offset int, unknown bool) any {
	return mustTime(hour, minute, second, nanosecond, offset, unknown)
}

func durationValue(nanoseconds int64) any { return time.Duration(nanoseconds) }

func periodValue(months int32) any { return datetime.NewPeriod(months) }

// The value functions as the generic functions take them, of V any.
func valueOfDate(f *datetime.DateFormat) []namedRead {
	return forms("ParseValue", any(nil), false,
		func(s string) (any, error) { return datetime.ParseDateValue(f, s, dateValue) },
		func(s string, from, to int) (any, error) {
			return datetime.ParseDateValueRange(f, s, from, to, dateValue)
		},
		func(s []byte, from, to int) (any, error) {
			return datetime.ParseDateValueBytes(f, s, from, to, dateValue)
		},
		func(s string) (any, bool) { return datetime.TryParseDateValue(f, s, dateValue) },
		func(s string, from, to int) (any, bool) {
			return datetime.TryParseDateValueRange(f, s, from, to, dateValue)
		},
		func(s []byte, from, to int) (any, bool) {
			return datetime.TryParseDateValueBytes(f, s, from, to, dateValue)
		})
}

func valueOfTime(f *datetime.TimeFormat) []namedRead {
	return forms("ParseValue", any(nil), false,
		func(s string) (any, error) { return datetime.ParseTimeValue(f, s, timeValue) },
		func(s string, from, to int) (any, error) {
			return datetime.ParseTimeValueRange(f, s, from, to, timeValue)
		},
		func(s []byte, from, to int) (any, error) {
			return datetime.ParseTimeValueBytes(f, s, from, to, timeValue)
		},
		func(s string) (any, bool) { return datetime.TryParseTimeValue(f, s, timeValue) },
		func(s string, from, to int) (any, bool) {
			return datetime.TryParseTimeValueRange(f, s, from, to, timeValue)
		},
		func(s []byte, from, to int) (any, bool) {
			return datetime.TryParseTimeValueBytes(f, s, from, to, timeValue)
		})
}

func valueOfDateTime(f *datetime.DateTimeFormat) []namedRead {
	return forms("ParseValue", any(nil), false,
		func(s string) (any, error) { return datetime.ParseDateTimeValue(f, s, dateTimeOfParts) },
		func(s string, from, to int) (any, error) {
			return datetime.ParseDateTimeValueRange(f, s, from, to, dateTimeOfParts)
		},
		func(s []byte, from, to int) (any, error) {
			return datetime.ParseDateTimeValueBytes(f, s, from, to, dateTimeOfParts)
		},
		func(s string) (any, bool) { return datetime.TryParseDateTimeValue(f, s, dateTimeOfParts) },
		func(s string, from, to int) (any, bool) {
			return datetime.TryParseDateTimeValueRange(f, s, from, to, dateTimeOfParts)
		},
		func(s []byte, from, to int) (any, bool) {
			return datetime.TryParseDateTimeValueBytes(f, s, from, to, dateTimeOfParts)
		})
}

func valueOfDuration(f *datetime.DurationFormat) []namedRead {
	return forms("ParseValue", any(nil), false,
		func(s string) (any, error) { return datetime.ParseDurationValue(f, s, durationValue) },
		func(s string, from, to int) (any, error) {
			return datetime.ParseDurationValueRange(f, s, from, to, durationValue)
		},
		func(s []byte, from, to int) (any, error) {
			return datetime.ParseDurationValueBytes(f, s, from, to, durationValue)
		},
		func(s string) (any, bool) { return datetime.TryParseDurationValue(f, s, durationValue) },
		func(s string, from, to int) (any, bool) {
			return datetime.TryParseDurationValueRange(f, s, from, to, durationValue)
		},
		func(s []byte, from, to int) (any, bool) {
			return datetime.TryParseDurationValueBytes(f, s, from, to, durationValue)
		})
}

func valueOfPeriod(f *datetime.PeriodFormat) []namedRead {
	return forms("ParseValue", any(nil), false,
		func(s string) (any, error) { return datetime.ParsePeriodValue(f, s, periodValue) },
		func(s string, from, to int) (any, error) {
			return datetime.ParsePeriodValueRange(f, s, from, to, periodValue)
		},
		func(s []byte, from, to int) (any, error) {
			return datetime.ParsePeriodValueBytes(f, s, from, to, periodValue)
		},
		func(s string) (any, bool) { return datetime.TryParsePeriodValue(f, s, periodValue) },
		func(s string, from, to int) (any, bool) {
			return datetime.TryParsePeriodValueRange(f, s, from, to, periodValue)
		},
		func(s []byte, from, to int) (any, bool) {
			return datetime.TryParsePeriodValueBytes(f, s, from, to, periodValue)
		})
}

// The narrower reads, of the count that a time.Duration or a Period is, answered as the value so
// that the reader judges it alike.
func nanosecondsOf(f *datetime.DurationFormat) []namedRead {
	to := func(n int64, err error) (any, error) { return asDuration(n, err == nil), err }
	try := func(n int64, ok bool) (any, bool) { return asDuration(n, ok), ok }
	return forms("ParseNanoseconds", any(time.Duration(0)), false,
		func(s string) (any, error) { return to(f.ParseNanoseconds(s)) },
		func(s string, from, end int) (any, error) { return to(f.ParseNanosecondsRange(s, from, end)) },
		func(s []byte, from, end int) (any, error) { return to(f.ParseNanosecondsBytes(s, from, end)) },
		func(s string) (any, bool) { return try(f.TryParseNanoseconds(s)) },
		func(s string, from, end int) (any, bool) { return try(f.TryParseNanosecondsRange(s, from, end)) },
		func(s []byte, from, end int) (any, bool) { return try(f.TryParseNanosecondsBytes(s, from, end)) })
}

// asDuration is the count as a time.Duration, and 0 where the read refused: a count beside a
// refusal is 0, which the reader holds as the zero time.Duration.
func asDuration(n int64, _ bool) any { return time.Duration(n) }

func monthsOf(f *datetime.PeriodFormat) []namedRead {
	to := func(n int32, err error) (any, error) { return datetime.NewPeriod(n), err }
	try := func(n int32, ok bool) (any, bool) { return datetime.NewPeriod(n), ok }
	return forms("ParseMonths", any(datetime.Period{}), false,
		func(s string) (any, error) { return to(f.ParseMonths(s)) },
		func(s string, from, end int) (any, error) { return to(f.ParseMonthsRange(s, from, end)) },
		func(s []byte, from, end int) (any, error) { return to(f.ParseMonthsBytes(s, from, end)) },
		func(s string) (any, bool) { return try(f.TryParseMonths(s)) },
		func(s string, from, end int) (any, bool) { return try(f.TryParseMonthsRange(s, from, end)) },
		func(s []byte, from, end int) (any, bool) { return try(f.TryParseMonthsBytes(s, from, end)) })
}

func valueOfEpochSeconds(f *datetime.EpochSecondsFormat) []namedRead {
	return forms("ParseValue", any(nil), false,
		func(s string) (any, error) { return datetime.ParseEpochSecondsValue(f, s, epochValue) },
		func(s string, from, to int) (any, error) {
			return datetime.ParseEpochSecondsValueRange(f, s, from, to, epochValue)
		},
		func(s []byte, from, to int) (any, error) {
			return datetime.ParseEpochSecondsValueBytes(f, s, from, to, epochValue)
		},
		func(s string) (any, bool) { return datetime.TryParseEpochSecondsValue(f, s, epochValue) },
		func(s string, from, to int) (any, bool) {
			return datetime.TryParseEpochSecondsValueRange(f, s, from, to, epochValue)
		},
		func(s []byte, from, to int) (any, bool) {
			return datetime.TryParseEpochSecondsValueBytes(f, s, from, to, epochValue)
		})
}

// epochValue is the instant of a count as the reader makes it, and the zero time.Time is what a
// refused read of the count answers beside its 0.
func epochValue(seconds int64) any { return time.Unix(seconds, 0).In(datetime.UnknownOffset()) }

func secondsOf(f *datetime.EpochSecondsFormat) []namedRead {
	to := func(n int64, err error) (any, error) {
		if err != nil {
			return time.Time{}, err
		}
		return epochValue(n), nil
	}
	try := func(n int64, ok bool) (any, bool) {
		if !ok {
			if n != 0 {
				return n, false
			}
			return time.Time{}, false
		}
		return epochValue(n), true
	}
	return forms("ParseSeconds", any(time.Time{}), false,
		func(s string) (any, error) { return to(f.ParseSeconds(s)) },
		func(s string, from, end int) (any, error) { return to(f.ParseSecondsRange(s, from, end)) },
		func(s []byte, from, end int) (any, error) { return to(f.ParseSecondsBytes(s, from, end)) },
		func(s string) (any, bool) { return try(f.TryParseSeconds(s)) },
		func(s string, from, end int) (any, bool) { return try(f.TryParseSecondsRange(s, from, end)) },
		func(s []byte, from, end int) (any, bool) { return try(f.TryParseSecondsBytes(s, from, end)) })
}

// A count's write by its parts is of its seconds, where the instant holds no fraction; one that
// does the count cannot state, and Append is asked in its place.
func appendSecondsOf(f *datetime.EpochSecondsFormat) func([]byte, time.Time) ([]byte, error) {
	return func(dst []byte, t time.Time) ([]byte, error) {
		if t.Nanosecond() != 0 {
			return f.Append(dst, t)
		}
		return f.AppendSeconds(dst, t.Unix())
	}
}

func writableSecondsOf(f *datetime.EpochSecondsFormat) func(time.Time) bool {
	return func(t time.Time) bool {
		if t.Nanosecond() != 0 {
			return f.Writable(t)
		}
		return f.WritableSeconds(t.Unix())
	}
}

// widest is the widest a count's bound may be, either side of zero.
const widest = 999999999999999

// epochWriting writes every count a bound may be, of any length a count's text has: the count's
// text, which the case's text states, is what it writes.
var epochWriting = func() *datetime.EpochSecondsFormat {
	f, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{Min: new(int64(-widest)),
		Max: new(int64(widest)), MaxLength: new(int64(512))})
	if err != nil {
		panic(err)
	}
	return f
}()

func judgeEpochSeconds(c suiteCase, got any) error {
	m, err := object(c.accepted, []string{"seconds", "text"}, []string{"date_time"})
	if err != nil {
		return err
	}
	n, err := integers(m, "seconds")
	if err != nil {
		return err
	}
	var text string
	if err := json.Unmarshal(m["text"], &text); err != nil {
		return err
	}
	t := got.(time.Time)
	if t.Unix() != n["seconds"] || t.Nanosecond() != 0 || t.Location() != datetime.UnknownOffset() {
		return fmt.Errorf("the instant is %d.%09d seconds in %v, want %d seconds in the unknown offset", t.Unix(),
			t.Nanosecond(), t.Location(), n["seconds"])
	}
	// The case's text is the count's canonical text. No read of this port answers it: ParseString
	// answers the text as given, "-0" and, under AllowLeadingZeros, "007", as the Java's readString
	// does. So the runner holds the text to the writer of the count in place of a read, until the
	// hub rules which read, if any, answers the canonical text (its README's choices, awaiting a
	// ruling).
	out, err := epochWriting.AppendSeconds(nil, t.Unix())
	if err != nil || string(out) != text {
		return fmt.Errorf("the count's text is %q, %v, want %q", out, err, text)
	}
	if raw, ok := m["date_time"]; ok {
		var want string
		if err := json.Unmarshal(raw, &want); err != nil {
			return err
		}
		out, err := datetime.StandardDateTime.Append(nil, t)
		if err != nil || string(out) != want {
			return fmt.Errorf("the date-time of the count is %q, %v, want %q", out, err, want)
		}
	}
	return nil
}

func makeEpochSeconds(c suiteCase) (any, error) {
	m, err := fieldsOf(c.value, "seconds", "nanosecond")
	if err != nil {
		return nil, err
	}
	n, err := integers(m, "seconds", "nanosecond")
	if err != nil {
		return nil, err
	}
	return time.Unix(n["seconds"], n["nanosecond"]).In(datetime.UnknownOffset()), nil
}

// partsOfDateTime are the fields a write by parts is given for a time.Time, and false where its
// offset holds seconds, which no part in minutes states.
func partsOfDateTime(t time.Time) (year int64, month, day, hour, minute, second, nanosecond, offset int, unknown, ok bool) {
	y, mo, d := t.Date()
	h, mi, s := t.Clock()
	_, off := t.Zone()
	return int64(y), int(mo), d, h, mi, s, t.Nanosecond(), off / 60, t.Location() == datetime.UnknownOffset(), off%60 == 0
}

// A format is what the reader knows of one of the five: how to make one of options, how to judge
// and make a value, and the zero value.
type format struct {
	make  func(o optionValues) (asked, error)
	zero  any
	judge func(c suiteCase, got any) error
	value func(c suiteCase) (any, error)
}

// optionValues are the options of a case, made as the library takes them.
type optionValues struct {
	minLength, maxLength, fractionDigits *int64
	maxDigits                            *int64
	allowLeadingZeros                    bool
	min, exclusiveMin, max, exclusiveMax any
	multipleOf                           any
	zReading                             datetime.ZReading
}

func ptr[T any](v any) *T {
	if v == nil {
		return nil
	}
	x := v.(T)
	return &x
}

var theFormats = map[string]format{
	"date": {
		make: func(o optionValues) (asked, error) {
			f, err := datetime.NewDateFormat(datetime.DateOptions{Min: ptr[datetime.Date](o.min),
				ExclusiveMin: ptr[datetime.Date](o.exclusiveMin), Max: ptr[datetime.Date](o.max),
				ExclusiveMax: ptr[datetime.Date](o.exclusiveMax)})
			if err != nil {
				return asked{}, nilBeside(f, err)
			}
			return askedOf(f, datetime.Date{}, valueOfDate(f), func(dst []byte, d datetime.Date) ([]byte, error) {
				return f.AppendFields(dst, d.Year(), d.Month(), d.Day())
			}, func(d datetime.Date) bool { return f.WritableFields(d.Year(), d.Month(), d.Day()) }), nil
		},
		zero:  datetime.Date{},
		judge: judgeDate,
		value: makeDate,
	},
	"time": {
		make: func(o optionValues) (asked, error) {
			f, err := datetime.NewTimeFormat(datetime.OffsetTimeOptions{ZReading: o.zReading,
				FractionDigits: o.fractionDigits, Min: ptr[datetime.OffsetTime](o.min),
				ExclusiveMin: ptr[datetime.OffsetTime](o.exclusiveMin), Max: ptr[datetime.OffsetTime](o.max),
				ExclusiveMax: ptr[datetime.OffsetTime](o.exclusiveMax)})
			if err != nil {
				return asked{}, nilBeside(f, err)
			}
			return askedOf(f, datetime.OffsetTime{}, valueOfTime(f), func(dst []byte, t datetime.OffsetTime) ([]byte, error) {
				return f.AppendFields(dst, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.OffsetMinutes(), t.UnknownOffset())
			}, func(t datetime.OffsetTime) bool {
				return f.WritableFields(t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.OffsetMinutes(), t.UnknownOffset())
			}), nil
		},
		zero:  datetime.OffsetTime{},
		judge: judgeTime,
		value: makeTime,
	},
	"date-time": {
		make: func(o optionValues) (asked, error) {
			f, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: o.zReading,
				FractionDigits: o.fractionDigits, Min: ptr[time.Time](o.min), ExclusiveMin: ptr[time.Time](o.exclusiveMin),
				Max: ptr[time.Time](o.max), ExclusiveMax: ptr[time.Time](o.exclusiveMax)})
			if err != nil {
				return asked{}, nilBeside(f, err)
			}
			return askedOf(f, time.Time{}, valueOfDateTime(f), func(dst []byte, t time.Time) ([]byte, error) {
				year, month, day, hour, minute, second, nanosecond, offset, unknown, ok := partsOfDateTime(t)
				if !ok {
					return f.Append(dst, t)
				}
				return f.AppendFields(dst, year, month, day, hour, minute, second, nanosecond, offset, unknown)
			}, func(t time.Time) bool {
				year, month, day, hour, minute, second, nanosecond, offset, unknown, ok := partsOfDateTime(t)
				if !ok {
					return f.Writable(t)
				}
				return f.WritableFields(year, month, day, hour, minute, second, nanosecond, offset, unknown)
			}), nil
		},
		zero:  time.Time{},
		judge: judgeDateTime,
		value: makeDateTime,
	},
	"duration": {
		make: func(o optionValues) (asked, error) {
			f, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: o.minLength,
				MaxLength: o.maxLength, FractionDigits: o.fractionDigits, Min: ptr[time.Duration](o.min),
				ExclusiveMin: ptr[time.Duration](o.exclusiveMin), Max: ptr[time.Duration](o.max),
				ExclusiveMax: ptr[time.Duration](o.exclusiveMax), MultipleOf: ptr[time.Duration](o.multipleOf)})
			if err != nil {
				return asked{}, nilBeside(f, err)
			}
			return askedOf(f, time.Duration(0), append(valueOfDuration(f), nanosecondsOf(f)...),
				func(dst []byte, d time.Duration) ([]byte, error) { return f.AppendNanoseconds(dst, int64(d)) },
				func(d time.Duration) bool { return f.WritableNanoseconds(int64(d)) }), nil
		},
		zero:  time.Duration(0),
		judge: judgeDuration,
		value: makeDuration,
	},
	"period": {
		make: func(o optionValues) (asked, error) {
			f, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: o.minLength, MaxLength: o.maxLength,
				Min: ptr[datetime.Period](o.min), ExclusiveMin: ptr[datetime.Period](o.exclusiveMin),
				Max: ptr[datetime.Period](o.max), ExclusiveMax: ptr[datetime.Period](o.exclusiveMax),
				MultipleOf: ptr[datetime.Period](o.multipleOf)})
			if err != nil {
				return asked{}, nilBeside(f, err)
			}
			return askedOf(f, datetime.Period{}, append(valueOfPeriod(f), monthsOf(f)...),
				func(dst []byte, p datetime.Period) ([]byte, error) { return f.AppendMonths(dst, p.Months()) },
				func(p datetime.Period) bool { return f.WritableMonths(p.Months()) }), nil
		},
		zero:  datetime.Period{},
		judge: judgePeriod,
		value: makePeriod,
	},
	"epoch-seconds": {
		make: func(o optionValues) (asked, error) {
			f, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{
				AllowLeadingZeros: o.allowLeadingZeros, MinLength: o.minLength, MaxLength: o.maxLength,
				MaxDigits: o.maxDigits, Min: ptr[int64](o.min), ExclusiveMin: ptr[int64](o.exclusiveMin),
				Max: ptr[int64](o.max), ExclusiveMax: ptr[int64](o.exclusiveMax)})
			if err != nil {
				return asked{}, nilBeside(f, err)
			}
			return askedOf(f, time.Time{}, append(valueOfEpochSeconds(f), secondsOf(f)...), appendSecondsOf(f),
				writableSecondsOf(f)), nil
		},
		zero:  time.Time{},
		judge: judgeEpochSeconds,
		value: makeEpochSeconds,
	},
}

// nilBeside is the error of options that make no format, and is itself an error where a format
// stands beside it, which the shape forbids.
func nilBeside[F any](f *F, err error) error {
	if f != nil {
		return fmt.Errorf("a format beside the error %w", err)
	}
	return err
}

// standard is the format of no option of each, which a case of no option is asked of besides the
// one made of its options.
var standard = map[string]func() asked{
	"date": func() asked {
		f := datetime.StandardDate
		return askedOf(f, datetime.Date{}, valueOfDate(f), func(dst []byte, d datetime.Date) ([]byte, error) {
			return f.AppendFields(dst, d.Year(), d.Month(), d.Day())
		}, func(d datetime.Date) bool { return f.WritableFields(d.Year(), d.Month(), d.Day()) })
	},
	"time": func() asked {
		f := datetime.StandardTime
		return askedOf(f, datetime.OffsetTime{}, valueOfTime(f), nil, nil)
	},
	"date-time": func() asked {
		f := datetime.StandardDateTime
		return askedOf(f, time.Time{}, valueOfDateTime(f), nil, nil)
	},
	"duration": func() asked {
		f := datetime.StandardDuration
		return askedOf(f, time.Duration(0), append(valueOfDuration(f), nanosecondsOf(f)...), nil, nil)
	},
	"period": func() asked {
		f := datetime.StandardPeriod
		return askedOf(f, datetime.Period{}, append(valueOfPeriod(f), monthsOf(f)...), nil, nil)
	},
	"epoch-seconds": func() asked {
		f := datetime.StandardEpochSeconds
		return askedOf(f, time.Time{}, append(valueOfEpochSeconds(f), secondsOf(f)...), appendSecondsOf(f),
			writableSecondsOf(f))
	},
}

// readBound reads a bound or a step, which the suite states as a text of the format, with the
// library's standard format of that form.
func readBound(format string, raw json.RawMessage) (any, error) {
	if format == "epoch-seconds" {
		// A count's bound is a count, an integer of the case format.
		var n int64
		err := json.Unmarshal(raw, &n)
		return n, err
	}
	points, err := readText(raw)
	if err != nil {
		return nil, err
	}
	text := string(points)
	switch format {
	case "date":
		return datetime.StandardDate.Parse(text)
	case "time":
		return datetime.StandardTime.Parse(text)
	case "date-time":
		return datetime.StandardDateTime.Parse(text)
	case "duration":
		return datetime.StandardDuration.Parse(text)
	}
	return datetime.StandardPeriod.Parse(text)
}

// optionsOf reads a case's options. keep says which options are made, and widest that a read for
// the writer is made: the greatest length a format holds and no other option of the text.
func optionsOf(c suiteCase, keep func(name string) bool) (o optionValues, negative bool, err error) {
	for name, field := range map[string]**int64{"min_length": &o.minLength, "max_length": &o.maxLength,
		"fraction_digits": &o.fractionDigits, "max_digits": &o.maxDigits} {
		raw, ok := c.options[name]
		if !ok || !keep(name) {
			continue
		}
		var n int64
		if err := json.Unmarshal(raw, &n); err != nil {
			return o, false, err
		}
		negative = negative || n < 0
		*field = new(n)
	}
	for name, field := range map[string]*any{"min": &o.min, "exclusive_min": &o.exclusiveMin, "max": &o.max,
		"exclusive_max": &o.exclusiveMax, "multiple_of": &o.multipleOf} {
		raw, ok := c.options[name]
		if !ok || !keep(name) {
			continue
		}
		if *field, err = readBound(c.format, raw); err != nil {
			return o, false, fmt.Errorf("the option %s: %w", name, err)
		}
	}
	if raw, ok := c.options["allow_leading_zeros"]; ok && keep("allow_leading_zeros") {
		if err := json.Unmarshal(raw, &o.allowLeadingZeros); err != nil {
			return o, false, err
		}
	}
	if raw, ok := c.options["z_reading"]; ok && keep("z_reading") {
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			return o, false, err
		}
		switch name {
		case "rfc9557":
			o.zReading = datetime.ZReadingRFC9557
		case "rfc3339":
			o.zReading = datetime.ZReadingRFC3339
		default:
			return o, false, fmt.Errorf("a z_reading %q, which the contract does not name", name)
		}
	}
	return o, negative, nil
}

func allOptions(string) bool { return true }

// onTheText says which options are of the text: those that name a length, and a count's leading
// zeros and bound on its digits.
func onTheText(name string) bool {
	return name == "min_length" || name == "max_length" || name == "allow_leading_zeros" || name == "max_digits"
}

// onTheValue says which options judge the value, all but those of the text.
func onTheValue(name string) bool { return !onTheText(name) }

// writer is the format a value is written by, as the contract says: the case's reading of Z, and
// the greatest bounds, which are none on the value and the greatest length.
func writer(c suiteCase) (asked, error) {
	o, _, err := optionsOf(c, func(name string) bool { return name == "z_reading" })
	if err != nil {
		return asked{}, err
	}
	if c.format == "duration" || c.format == "period" || c.format == "epoch-seconds" {
		o.maxLength = new(int64(512))
	}
	if c.format == "epoch-seconds" {
		o.min, o.max = int64(-widest), int64(widest)
	}
	return theFormats[c.format].make(o)
}

// ask asks the library one case through every read and write it has. It says whether the case
// states an option below 0.
func ask(c suiteCase) (negative bool, err error) {
	f := theFormats[c.format]
	options, negative, err := optionsOf(c, allOptions)
	if err != nil {
		return false, err
	}
	switch {
	case c.refusesOption:
		_, err := f.make(options)
		if err == nil {
			return negative, errors.New("the options make a format, and the case refuses them")
		}
		var refusal datetime.ParserError
		if errors.As(err, &refusal) {
			return negative, fmt.Errorf("the refusal of options is a %T: %w", err, err)
		}
		return negative, nil
	case c.value != nil:
		return negative, askValue(c, f)
	}
	made, err := f.make(options)
	if err != nil {
		return negative, fmt.Errorf("the options are refused: %w", err)
	}
	formats := []struct {
		by string
		asked
	}{{"the format of the options", made}}
	if len(c.options) == 0 {
		formats = append(formats, struct {
			by string
			asked
		}{"the standard format", standard[c.format]()})
	}
	for _, of := range formats {
		for _, r := range of.reads {
			if err := judgeRead(c, f, r, r.call(c.text)); err != nil {
				return negative, fmt.Errorf("%s, %s: %w", of.by, r.by, err)
			}
		}
		if err := judgeString(c, of.writes); err != nil {
			return negative, fmt.Errorf("%s: %w", of.by, err)
		}
	}
	if c.accepted != nil {
		return negative, judgeWrites(c, f, made)
	}
	return negative, nil
}

// wantBound is the exact figure of a limit that a case is refused for: 9 digits of a fraction, the
// greatest int64 of nanoseconds, and the months of a period, 2^31 - 1 or -2^31 where it is
// negative.
func wantBound(c suiteCase) int64 {
	switch c.reason {
	case "FRACTION_LENGTH":
		return 9
	case "MAGNITUDE":
		return math.MaxInt64
	}
	if strings.HasPrefix(c.text, "-") {
		return math.MinInt32
	}
	return math.MaxInt32
}

// judgeRefusal holds a refusal to the case, its index moved by the text before a range.
func judgeRefusal(c suiteCase, err error, moved int) error {
	switch {
	case c.reason != "" && slices.Contains(listedLimits[c.reason], c.format):
		refusal, ok := err.(*datetime.LimitError)
		if !ok {
			return fmt.Errorf("got %T %v, want a *LimitError for %s", err, err, c.reason)
		}
		if string(refusal.Limit) != c.reason || refusal.Index != c.index+moved || refusal.Bound != wantBound(c) {
			return fmt.Errorf("refused for %s at %d with bound %d, want %s at %d", refusal.Limit, refusal.Index,
				refusal.Bound, c.reason, c.index+moved)
		}
	case c.reason != "":
		refusal, ok := err.(*datetime.SyntaxError)
		if !ok {
			return fmt.Errorf("got %T %v, want a *SyntaxError for %s", err, err, c.reason)
		}
		if string(refusal.Reason) != c.reason || refusal.Index != c.index+moved {
			return fmt.Errorf("refused for %s at %d, want %s at %d", refusal.Reason, refusal.Index, c.reason, c.index+moved)
		}
	default:
		refusal, ok := err.(*datetime.ConstraintError)
		if !ok {
			return fmt.Errorf("got %T %v, want a *ConstraintError for %s", err, err, c.constraint)
		}
		if string(refusal.Constraint) != camel(c.constraint) {
			return fmt.Errorf("refused by %s, want %s", refusal.Constraint, camel(c.constraint))
		}
		want, count := int64(-1), int64(-1)
		if c.constraint == "min_length" || c.constraint == "max_length" {
			want, count = lengthBound(c), int64(codePointsOf(c.text))
		}
		if refusal.Bound != want {
			return fmt.Errorf("refused with the bound %d, want %d", refusal.Bound, want)
		}
		// The suite states no count; a length's is the text's own, counted here apart from the
		// library.
		if refusal.Count != count {
			return fmt.Errorf("refused with the count %d, want %d", refusal.Count, count)
		}
	}
	return nil
}

// lengthBound is the figure of a length that a case is refused for: its own option, or the
// default of 64 for a maximum.
func lengthBound(c suiteCase) int64 {
	var n int64 = 64
	if raw, ok := c.options[c.constraint]; ok {
		if err := json.Unmarshal(raw, &n); err != nil {
			return math.MinInt64
		}
	}
	return n
}

// judgeRead holds one read of a text to the case.
func judgeRead(c suiteCase, f format, r namedRead, got answer) error {
	refused := c.accepted == nil
	switch {
	case refused && r.try:
		if got.ok {
			return errors.New("answers true, and the case refuses")
		}
	case refused:
		if got.ok || got.err == nil {
			return fmt.Errorf("reads %v, and the case refuses", got.v)
		}
		if err := judgeRefusal(c, got.err, r.moved()); err != nil {
			return err
		}
	case !got.ok:
		return fmt.Errorf("refused: %v", got.err)
	case r.by == "Valid" || r.by == "ValidRange" || r.by == "ValidBytes":
		return nil
	case r.string:
		if got.v != c.text {
			return fmt.Errorf("answers %q, want the text as it was given", got.v)
		}
		return nil
	default:
		return f.judge(c, got.v)
	}
	if !equalValues(got.v, r.zero) {
		return fmt.Errorf("a value, %v, beside a refusal", got.v)
	}
	if refused && c.constraint != "" && !onTheText(c.constraint) && r.by == "Parse" {
		return judgeViolation(c, f)
	}
	return nil
}

// judgeString holds the write of the case's text as it is to the case: written as it is where the
// case accepts it, and refused as the read refuses it.
func judgeString(c suiteCase, w writes) error {
	dst, sentinel := destination()
	out, err := w.appendString(dst, c.text)
	if c.accepted != nil {
		if err != nil || string(out[1:]) != c.text || out[0] != 'x' || !w.writableString(c.text) {
			return fmt.Errorf("AppendString writes %q, %v", out, err)
		}
		return nil
	}
	if w.writableString(c.text) {
		return errors.New("WritableString answers true, and the case refuses")
	}
	if err := untouched(out, dst, sentinel); err != nil {
		return fmt.Errorf("AppendString: %w", err)
	}
	if err := judgeRefusal(c, err, 0); err != nil {
		return fmt.Errorf("AppendString: %w", err)
	}
	return nil
}

// destination is a dst for a write that holds one byte and room past it, every byte of which is a
// sentinel, so that a write that writes past a refusal is found.
func destination() (dst []byte, sentinel byte) {
	const s = 0xA5
	b := make([]byte, 64)
	for i := range b {
		b[i] = s
	}
	b[0] = 'x'
	return b[:1], s
}

// untouched says whether a refused write answered dst as it was and wrote nothing past its length.
func untouched(out, dst []byte, sentinel byte) error {
	if len(out) != len(dst) || &out[0] != &dst[0] || out[0] != 'x' {
		return fmt.Errorf("a refused write answers %q, and not dst", out)
	}
	for i, b := range dst[len(dst):cap(dst)] {
		if b != sentinel {
			return fmt.Errorf("a refused write wrote %#x past dst, at %d", b, i)
		}
	}
	return nil
}

// judgeViolation asks the judgement of a value by the options, as the contract says: where the
// constraint is on the value, the text is read again with the options that are of the text alone,
// and the value is judged by those of the value: a write of it is refused for the constraint, and
// Writable answers false.
func judgeViolation(c suiteCase, f format) error {
	of, _, err := optionsOf(c, onTheText)
	if err != nil {
		return err
	}
	if c.format == "duration" || c.format == "period" {
		if of.maxLength == nil {
			of.maxLength = new(int64(512))
		}
	}
	if c.format == "epoch-seconds" {
		// A count's default range would refuse it again, so the widest bounds stand in for the
		// case's; a count past them no read gives, and no judgement is asked.
		of.min, of.max = int64(-widest), int64(widest)
	}
	reading, err := f.make(of)
	if err != nil {
		return fmt.Errorf("the options without those of the value are refused: %w", err)
	}
	value := reading.reads[3].call(c.text) // Parse
	if value.err != nil {
		if c.format == "epoch-seconds" {
			return nil
		}
		return fmt.Errorf("the text read with no option on the value is refused: %w", value.err)
	}
	all, _, err := optionsOf(c, onTheValue)
	if err != nil {
		return err
	}
	if c.format == "duration" || c.format == "period" || c.format == "epoch-seconds" {
		all.maxLength = new(int64(512))
	}
	judging, err := f.make(all)
	if err != nil {
		return err
	}
	if judging.writes.writable(value.v) {
		return errors.New("Writable answers true of the value the case refuses")
	}
	dst, sentinel := destination()
	out, err := judging.writes.append(dst, value.v)
	var refusal *datetime.ConstraintError
	if !errors.As(err, &refusal) || string(refusal.Constraint) != camel(c.constraint) {
		return fmt.Errorf("the write of the value is refused with %v, want %s", err, camel(c.constraint))
	}
	return untouched(out, dst, sentinel)
}

// camel names an option as the contract spells it, and the port in its own casing.
func camel(name string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(name, "_") {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return out.String()
}

// judgeWrites holds the writes of an accepted value to the case: the writer of the case's reading
// writes written, by the value and by its parts, and the text written is read again as an equal
// value. The format of the case's options writes it too, but where the text written breaks a
// length that the case sets, which is a bound on the text's spelling and no part of the value.
func judgeWrites(c suiteCase, f format, made asked) error {
	if c.written == nil {
		return errors.New("an accepted case that holds no written")
	}
	read := made.reads[3].call(c.text) // Parse
	if read.err != nil {
		return read.err
	}
	w, err := writer(c)
	if err != nil {
		return err
	}
	if err := judgeWritten(c, w.writes, read.v); err != nil {
		return fmt.Errorf("the writer: %w", err)
	}
	dst, sentinel := destination()
	out, err := made.writes.append(dst, read.v)
	var refusal *datetime.ConstraintError
	switch {
	case err == nil:
		if string(out[1:]) != *c.written {
			return fmt.Errorf("the format of the options writes %q, want %q", out[1:], *c.written)
		}
	case errors.As(err, &refusal) && onTheText(snake(string(refusal.Constraint))):
		if uerr := untouched(out, dst, sentinel); uerr != nil {
			return uerr
		}
		length := int64(len([]rune(*c.written)))
		if refusal.Constraint == datetime.ConstraintMinLength && length >= lengthBound(suiteCase{options: c.options,
			constraint: "min_length"}) || refusal.Constraint == datetime.ConstraintMaxLength &&
			length <= lengthBound(suiteCase{options: c.options, constraint: "max_length"}) {
			return fmt.Errorf("the format of the options refuses the write for %s, which %q does not break",
				refusal.Constraint, *c.written)
		}
	default:
		return fmt.Errorf("the format of the options refuses to write the value it read: %v", err)
	}
	// What is written is read again by the writer, as an equal value. It is read under the
	// reading of Z that wrote it.
	back := w.reads[3].call(*c.written)
	if back.err != nil || !equalValues(back.v, read.v) {
		return fmt.Errorf("the text written reads again as %v, %v", back.v, back.err)
	}
	return nil
}

// snake is the contract's spelling of the port's name of a constraint.
func snake(name string) string {
	var out strings.Builder
	for i, r := range name {
		if 'A' <= r && r <= 'Z' {
			if i > 0 {
				out.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		out.WriteRune(r)
	}
	return out.String()
}

// judgeWritten holds each write of a value by a writer to the case: written exactly, by the value
// and by its parts, into a dst that holds a byte already, and judged Writable; or refused for the
// reason the case gives, with dst as it was.
func judgeWritten(c suiteCase, w writes, v any) error {
	type write struct {
		by       string
		append   func([]byte, any) ([]byte, error)
		writable func(any) bool
	}
	all := []write{{"Append", w.append, w.writable}}
	if w.appendParts != nil {
		all = append(all, write{"AppendFields", w.appendParts, w.writableParts})
	}
	for _, x := range all {
		dst, sentinel := destination()
		out, err := x.append(dst, v)
		if c.written != nil {
			if err != nil || string(out[1:]) != *c.written || out[0] != 'x' {
				return fmt.Errorf("%s writes %q, %v, want %q", x.by, out, err, *c.written)
			}
			if !x.writable(v) {
				return fmt.Errorf("%s: Writable answers false of a value written", x.by)
			}
			continue
		}
		refusal, ok := err.(*datetime.TextError)
		if !ok {
			return fmt.Errorf("%s writes %q, %v, want a *TextError for %s", x.by, out, err, c.reason)
		}
		if string(refusal.Reason) != c.reason {
			return fmt.Errorf("%s: refused for %s, want %s", x.by, refusal.Reason, c.reason)
		}
		if err := untouched(out, dst, sentinel); err != nil {
			return fmt.Errorf("%s: %w", x.by, err)
		}
		if x.writable(v) {
			return fmt.Errorf("%s: Writable answers true of a value refused", x.by)
		}
	}
	return nil
}

// equalValues compares two values of one format: a time.Time by its instant and its offset, as
// Equal and Zone give them, and the others as they are.
func equalValues(a, b any) bool {
	if x, ok := a.(time.Time); ok {
		y, ok := b.(time.Time)
		if !ok {
			return false
		}
		_, ox := x.Zone()
		_, oy := y.Zone()
		return x.Equal(y) && ox == oy && (x.Location() == datetime.UnknownOffset()) == (y.Location() == datetime.UnknownOffset())
	}
	return a == b
}

// askValue asks the writer of a case of a value: the host's value is made of the fields, and
// written by the writer of the case's reading, by the value and by its parts. The text is exactly
// the case's, or each write refuses, for the reason that the case gives.
func askValue(c suiteCase, f format) error {
	v, err := f.value(c)
	if err != nil {
		return fmt.Errorf("the value is not made: %w", err)
	}
	w, err := writer(c)
	if err != nil {
		return err
	}
	if t, ok := v.(time.Time); ok && c.format == "epoch-seconds" && c.written != nil &&
		(t.Unix() < -widest || t.Unix() > widest) {
		return pastTheWidest(c, w.writes, t)
	}
	return judgeWritten(c, w.writes, v)
}

// pastTheWidest asks the write of a count past the widest bound, which a case states and no format
// writes: a format writes only what its read reads, and no bound reaches the count, so each write
// is refused for Min or Max. The count's text, which the case states, is the host's: strconv writes
// "-" and the digits with no leading zero, as the format writes every count it admits.
func pastTheWidest(c suiteCase, w writes, t time.Time) error {
	want := datetime.ConstraintMax
	if t.Unix() < 0 {
		want = datetime.ConstraintMin
	}
	for _, write := range []func([]byte, any) ([]byte, error){w.append, w.appendParts} {
		dst, sentinel := destination()
		out, err := write(dst, t)
		var refusal *datetime.ConstraintError
		if !errors.As(err, &refusal) || refusal.Constraint != want {
			return fmt.Errorf("a count past the widest bound is written %q, %v, want a refusal for %s", out, err, want)
		}
		if err := untouched(out, dst, sentinel); err != nil {
			return err
		}
	}
	if w.writable(t) || w.writableParts(t) {
		return errors.New("Writable answers true of a count past the widest bound")
	}
	if got := strconv.FormatInt(t.Unix(), 10); got != *c.written {
		return fmt.Errorf("the count's text is %q, want %q", got, *c.written)
	}
	return nil
}

// fieldsOf reads the fields of an accepted case, or of a value.
func fieldsOf(raw json.RawMessage, names ...string) (map[string]json.RawMessage, error) {
	return object(raw, names, nil)
}

func integers(members map[string]json.RawMessage, names ...string) (map[string]int64, error) {
	out := map[string]int64{}
	for _, name := range names {
		var n int64
		if err := json.Unmarshal(members[name], &n); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[name] = n
	}
	return out, nil
}

func judgeDate(c suiteCase, got any) error {
	d := got.(datetime.Date)
	m, err := fieldsOf(c.accepted, "year", "month", "day")
	if err != nil {
		return err
	}
	n, err := integers(m, "year", "month", "day")
	if err != nil {
		return err
	}
	if d.Year() != n["year"] || int64(d.Month()) != n["month"] || int64(d.Day()) != n["day"] {
		return fmt.Errorf("the date is %d-%d-%d, want %v", d.Year(), d.Month(), d.Day(), n)
	}
	return nil
}

func makeDate(c suiteCase) (any, error) {
	m, err := fieldsOf(c.value, "year", "month", "day")
	if err != nil {
		return nil, err
	}
	n, err := integers(m, "year", "month", "day")
	if err != nil {
		return nil, err
	}
	return datetime.NewDate(n["year"], int(n["month"]), int(n["day"]))
}

var timeFields = []string{"hour", "minute", "second", "nanosecond", "offset_minutes"}

func readTimeFields(raw json.RawMessage, extra ...string) (map[string]int64, bool, error) {
	m, err := fieldsOf(raw, append(slices.Clone(timeFields), append(extra, "unknown_offset")...)...)
	if err != nil {
		return nil, false, err
	}
	n, err := integers(m, append(slices.Clone(timeFields), extra...)...)
	if err != nil {
		return nil, false, err
	}
	var unknown bool
	if err := json.Unmarshal(m["unknown_offset"], &unknown); err != nil {
		return nil, false, err
	}
	return n, unknown, nil
}

func judgeTime(c suiteCase, got any) error {
	t := got.(datetime.OffsetTime)
	n, unknown, err := readTimeFields(c.accepted)
	if err != nil {
		return err
	}
	have := map[string]int64{"hour": int64(t.Hour()), "minute": int64(t.Minute()), "second": int64(t.Second()),
		"nanosecond": int64(t.Nanosecond()), "offset_minutes": int64(t.OffsetMinutes())}
	if !maps.Equal(have, n) || t.UnknownOffset() != unknown {
		return fmt.Errorf("the time is %v, unknown %v, want %v, %v", have, t.UnknownOffset(), n, unknown)
	}
	return nil
}

func makeTime(c suiteCase) (any, error) {
	n, unknown, err := readTimeFields(c.value)
	if err != nil {
		return nil, err
	}
	return datetime.NewOffsetTime(int(n["hour"]), int(n["minute"]), int(n["second"]), int(n["nanosecond"]),
		int(n["offset_minutes"]), unknown)
}

func judgeDateTime(c suiteCase, got any) error {
	t := got.(time.Time)
	n, unknown, err := readTimeFields(c.accepted, "year", "month", "day")
	if err != nil {
		return err
	}
	_, offset := t.Zone()
	year, month, day := t.Date()
	hour, minute, second := t.Clock()
	have := map[string]int64{"year": int64(year), "month": int64(month), "day": int64(day), "hour": int64(hour),
		"minute": int64(minute), "second": int64(second), "nanosecond": int64(t.Nanosecond()),
		"offset_minutes": int64(offset / 60)}
	if !maps.Equal(have, n) || (t.Location() == datetime.UnknownOffset()) != unknown || offset%60 != 0 {
		return fmt.Errorf("the date-time is %v, unknown %v, want %v, %v", have, t.Location() == datetime.UnknownOffset(), n, unknown)
	}
	// The location is time.UTC for a known zero, never time.Local, and the offset as written.
	switch {
	case unknown:
	case offset == 0 && t.Location() != time.UTC:
		return fmt.Errorf("a known offset of 0 has the location %v", t.Location())
	case t.Location() == time.Local && offset != 0:
		return errors.New("the location is time.Local")
	}
	return nil
}

func makeDateTime(c suiteCase) (any, error) {
	n, unknown, err := readTimeFields(c.value, "year", "month", "day")
	if err != nil {
		return nil, err
	}
	location := time.UTC
	switch {
	case unknown:
		location = datetime.UnknownOffset()
	case n["offset_minutes"] != 0:
		location = time.FixedZone("", int(n["offset_minutes"])*60)
	}
	return time.Date(int(n["year"]), time.Month(n["month"]), int(n["day"]), int(n["hour"]), int(n["minute"]),
		int(n["second"]), int(n["nanosecond"]), location), nil
}

// wideNumber reads the string that states a quantity beyond 2^53 - 1, which is an integer in
// decimal digits with a sign.
func wideNumber(raw json.RawMessage) (int64, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return 0, err
	}
	if !integer.MatchString(s) {
		return 0, fmt.Errorf("%q is no integer", s)
	}
	return strconv.ParseInt(s, 10, 64)
}

func judgeDuration(c suiteCase, got any) error {
	m, err := fieldsOf(c.accepted, "nanoseconds")
	if err != nil {
		return err
	}
	want, err := wideNumber(m["nanoseconds"])
	if err != nil {
		return err
	}
	if int64(got.(time.Duration)) != want {
		return fmt.Errorf("the duration is %d nanoseconds, want %d", int64(got.(time.Duration)), want)
	}
	return nil
}

func makeDuration(c suiteCase) (any, error) {
	m, err := fieldsOf(c.value, "nanoseconds")
	if err != nil {
		return nil, err
	}
	n, err := wideNumber(m["nanoseconds"])
	return time.Duration(n), err
}

func judgePeriod(c suiteCase, got any) error {
	m, err := fieldsOf(c.accepted, "months")
	if err != nil {
		return err
	}
	n, err := integers(m, "months")
	if err != nil {
		return err
	}
	if int64(got.(datetime.Period).Months()) != n["months"] {
		return fmt.Errorf("the period is %d months, want %d", got.(datetime.Period).Months(), n["months"])
	}
	return nil
}

func makePeriod(c suiteCase) (any, error) {
	m, err := fieldsOf(c.value, "months")
	if err != nil {
		return nil, err
	}
	n, err := integers(m, "months")
	if err != nil {
		return nil, err
	}
	if n["months"] < math.MinInt32 || n["months"] > math.MaxInt32 {
		return nil, errors.New("months outside 32 bits, which a skipped case states")
	}
	return datetime.NewPeriod(int32(n["months"])), nil
}

// The cases that a declaration marks are the skipped ones, and no other is: a case of a lone
// surrogate, and a case whose writer's refusal is the reason of a capability that is declared.
func TestWhatIsSkippedIsWhatIsDeclared(t *testing.T) {
	hub := hubDirectory(t, hubName, hubVariable)
	cases, err := readSuite(hub, formats)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		skipped := slices.ContainsFunc(marks(c), func(name string) bool { return slices.Contains(declared, name) })
		want := c.loneSurrogate || c.value != nil && (c.reason == "MAGNITUDE" || c.reason == "MONTHS_RANGE")
		if skipped != want {
			t.Errorf("%s: skipped %v, and holds a lone surrogate or a refusal of a declared reason %v", c.id,
				skipped, want)
		}
	}
}
