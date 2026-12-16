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
}

// The cases of the suite at the commit that scripts/fetch-references.sh pins, by family and by
// format, as the hub's README counts them. A moved pin changes them, and shows here what it brings.
var wantCases = map[string]int{
	"choice-duration-forms": 16, "choice-fraction-length": 22, "choice-leap-second": 11, "choice-length-limit": 200,
	"choice-span-range": 29, "choice-writing": 46, "choice-z-reading": 812, "date-fields": 428, "date-grammar": 122, "date-time-grammar": 192,
	"duration-grammar": 375, "duration-values": 43, "first-fault": 35, "fractions": 108, "host-patterns": 322,
	"host-values": 328, "module-tables": 98, "octets": 444, "offsets": 72, "options": 513, "period-grammar": 158,
	"period-values": 22, "rfc-examples": 9, "sampled": 399, "time-fields": 99, "time-grammar": 461,
}

var wantFormats = map[string]int{"date": 872, "time": 1549, "date-time": 1283, "duration": 1061, "period": 599}

const wantCasesTotal = 5364

// The capabilities of the suite, and the cases that each marks.
var wantMarked = map[string]int{"octets": 488, "lone_surrogates": 20, "YEAR": 8, "MAGNITUDE": 4, "MONTHS_RANGE": 2}

// The port's declarations of what it lacks, which docs/differences.md of the hub states. A Go
// string is bytes and holds no lone surrogate; a time.Duration holds -2^63 and no more than
// 2^63 - 1 in magnitude, and its one value past the library's range is tested by TestDurationText;
// a Period is 32 bits of months.
var declared = []string{"lone_surrogates", "MAGNITUDE", "MONTHS_RANGE"}

const (
	// wantSkipped is the cases that the declarations mark, a case that two of them mark counted
	// once.
	wantSkipped = 20 + 4 + 2
	// wantOctets is the cases of the capability this port has, which the one read of a string
	// serves. They are run, and their number is asserted.
	wantOctets = 488
	// wantNegative is the cases that state an option below 0, which this port's int holds and
	// refuses: the contract's seven, run and not skipped.
	wantNegative = 7
	// wantUnholdable is the cases whose options an int of this platform cannot hold: none, since no
	// number of the suite is beyond 512 and an int of 32 bits holds it.
	wantUnholdable = 0
	// wantYear is the cases of a year that the form cannot write, which this port asks, since a
	// Date and a time.Time hold a year of any sign.
	wantYear = 8
)

type result struct {
	files, cases, run, passed, unholdable, negative, octets, year int
	skipped                                                       int
	marked                                                        map[string]int // Cases a capability marks.
	perFamily, perFormat                                          map[string]int
	failures                                                      []string
	faults                                                        []string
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
		if c.ofOctets {
			res.octets++
		}
		if skip {
			res.skipped++
			continue
		}
		res.run++
		if c.value != nil && c.reason == "YEAR" {
			res.year++
		}
		unholdable, negative, err := ask(c)
		if unholdable {
			res.unholdable++
		}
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
	if res.unholdable != wantUnholdable {
		problems = append(problems, fmt.Sprintf("%d cases of an option no int holds, want %d", res.unholdable, wantUnholdable))
	}
	if res.octets != wantOctets {
		problems = append(problems, fmt.Sprintf("%d cases of octets, want %d", res.octets, wantOctets))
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
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\| ([0-9]+) \\|").FindAllStringSubmatch(readme, -1) {
		capabilities[m[1]], _ = strconv.Atoi(m[2])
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

// A formatParser is a parser of one of the five formats, as the reader asks it.
type formatParser struct {
	parse     func(string) (any, error)
	valid     func(string) bool
	violation func(any) (datetime.Constraint, bool)
}

// A format is what the reader knows of one of the five: how to make a parser of options, and the
// plain reads, and how to judge and write a value.
type format struct {
	parser func(o optionValues) (formatParser, error)
	plain  []namedRead
	zero   any
	// read and write: the value a case states, and its text.
	judge func(c suiteCase, got any) error
	make  func(c suiteCase) (any, error)
	text  func(v any, z datetime.ZReading) (string, error)
}

type namedRead struct {
	by    string
	parse func(string) (any, error)
	valid func(string) bool
}

// optionValues are the options of a case, made as the library takes them.
type optionValues struct {
	minLength, maxLength, fractionDigits *int
	min, exclusiveMin, max, exclusiveMax any
	multipleOf                           any
	zReading                             datetime.ZReading
}

func boxed[T any](f func(string) (T, error)) func(string) (any, error) {
	return func(s string) (any, error) { return f(s) }
}

func zeroParser[T any](p interface {
	Parse(string) (T, error)
	Valid(string) bool
}) namedRead {
	return namedRead{"the zero parser", boxed(p.Parse), p.Valid}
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
		parser: func(o optionValues) (formatParser, error) {
			p, err := datetime.NewDateParser(datetime.DateOptions{Min: ptr[datetime.Date](o.min),
				ExclusiveMin: ptr[datetime.Date](o.exclusiveMin), Max: ptr[datetime.Date](o.max),
				ExclusiveMax: ptr[datetime.Date](o.exclusiveMax)})
			if err != nil {
				return formatParser{}, err
			}
			return formatParser{boxed(p.Parse), p.Valid, func(v any) (datetime.Constraint, bool) {
				return p.Violation(v.(datetime.Date))
			}}, nil
		},
		plain: []namedRead{{"the function", boxed(datetime.ParseDate), datetime.ValidDate},
			zeroParser[datetime.Date](datetime.DateParser{})},
		zero:  datetime.Date{},
		judge: judgeDate,
		make:  makeDate,
		text:  func(v any, _ datetime.ZReading) (string, error) { return v.(datetime.Date).Text() },
	},
	"time": {
		parser: func(o optionValues) (formatParser, error) {
			p, err := datetime.NewOffsetTimeParser(datetime.OffsetTimeOptions{ZReading: o.zReading, FractionDigits: o.fractionDigits,
				Min: ptr[datetime.OffsetTime](o.min), ExclusiveMin: ptr[datetime.OffsetTime](o.exclusiveMin),
				Max: ptr[datetime.OffsetTime](o.max), ExclusiveMax: ptr[datetime.OffsetTime](o.exclusiveMax)})
			if err != nil {
				return formatParser{}, err
			}
			return formatParser{boxed(p.Parse), p.Valid, func(v any) (datetime.Constraint, bool) {
				return p.Violation(v.(datetime.OffsetTime))
			}}, nil
		},
		plain: []namedRead{{"the function", boxed(datetime.ParseOffsetTime), datetime.ValidOffsetTime},
			zeroParser[datetime.OffsetTime](datetime.OffsetTimeParser{})},
		zero:  datetime.OffsetTime{},
		judge: judgeTime,
		make:  makeTime,
		text:  func(v any, z datetime.ZReading) (string, error) { return v.(datetime.OffsetTime).TextAs(z), nil },
	},
	"date-time": {
		parser: func(o optionValues) (formatParser, error) {
			p, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{ZReading: o.zReading, FractionDigits: o.fractionDigits,
				Min: ptr[time.Time](o.min), ExclusiveMin: ptr[time.Time](o.exclusiveMin),
				Max: ptr[time.Time](o.max), ExclusiveMax: ptr[time.Time](o.exclusiveMax)})
			if err != nil {
				return formatParser{}, err
			}
			return formatParser{boxed(p.Parse), p.Valid, func(v any) (datetime.Constraint, bool) {
				return p.Violation(v.(time.Time))
			}}, nil
		},
		plain: []namedRead{{"the function", boxed(datetime.ParseDateTime), datetime.ValidDateTime},
			zeroParser[time.Time](datetime.DateTimeParser{})},
		zero:  time.Time{},
		judge: judgeDateTime,
		make:  makeDateTime,
		text:  func(v any, z datetime.ZReading) (string, error) { return datetime.DateTimeTextAs(v.(time.Time), z) },
	},
	"duration": {
		parser: func(o optionValues) (formatParser, error) {
			p, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: o.minLength,
				MaxLength: o.maxLength, FractionDigits: o.fractionDigits, Min: ptr[time.Duration](o.min),
				ExclusiveMin: ptr[time.Duration](o.exclusiveMin), Max: ptr[time.Duration](o.max),
				ExclusiveMax: ptr[time.Duration](o.exclusiveMax), MultipleOf: ptr[time.Duration](o.multipleOf)})
			if err != nil {
				return formatParser{}, err
			}
			return formatParser{boxed(p.Parse), p.Valid, func(v any) (datetime.Constraint, bool) {
				return p.Violation(v.(time.Duration))
			}}, nil
		},
		plain: []namedRead{{"the function", boxed(datetime.ParseDuration), datetime.ValidDuration},
			zeroParser[time.Duration](datetime.DurationParser{})},
		zero:  time.Duration(0),
		judge: judgeDuration,
		make:  makeDuration,
		text:  func(v any, _ datetime.ZReading) (string, error) { return datetime.DurationText(v.(time.Duration)) },
	},
	"period": {
		parser: func(o optionValues) (formatParser, error) {
			p, err := datetime.NewPeriodParser(datetime.PeriodOptions{MinLength: o.minLength, MaxLength: o.maxLength,
				Min: ptr[datetime.Period](o.min), ExclusiveMin: ptr[datetime.Period](o.exclusiveMin),
				Max: ptr[datetime.Period](o.max), ExclusiveMax: ptr[datetime.Period](o.exclusiveMax),
				MultipleOf: ptr[datetime.Period](o.multipleOf)})
			if err != nil {
				return formatParser{}, err
			}
			return formatParser{boxed(p.Parse), p.Valid, func(v any) (datetime.Constraint, bool) {
				return p.Violation(v.(datetime.Period))
			}}, nil
		},
		plain: []namedRead{{"the function", boxed(datetime.ParsePeriod), datetime.ValidPeriod},
			zeroParser[datetime.Period](datetime.PeriodParser{})},
		zero:  datetime.Period{},
		judge: judgePeriod,
		make:  makePeriod,
		text:  func(v any, _ datetime.ZReading) (string, error) { return v.(datetime.Period).String(), nil },
	},
}

// readBound reads a bound or a step, which the suite states as a text of the format, with the
// library's own plain read of that format.
func readBound(format string, raw json.RawMessage) (any, error) {
	points, err := readText(raw)
	if err != nil {
		return nil, err
	}
	text := string(points)
	switch format {
	case "date":
		return datetime.ParseDate(text)
	case "time":
		return datetime.ParseOffsetTime(text)
	case "date-time":
		return datetime.ParseDateTime(text)
	case "duration":
		return datetime.ParseDuration(text)
	}
	return datetime.ParsePeriod(text)
}

// optionsOf reads a case's options. A number that an int cannot hold is not made, and the case is
// then one whose parser cannot be asked for: the type refuses it. keep says which options are made.
func optionsOf(c suiteCase, keep func(name string) bool) (o optionValues, unholdable, negative bool, err error) {
	for name, field := range map[string]**int{"min_length": &o.minLength, "max_length": &o.maxLength,
		"fraction_digits": &o.fractionDigits} {
		raw, ok := c.options[name]
		if !ok || !keep(name) {
			continue
		}
		var n int64
		if err := json.Unmarshal(raw, &n); err != nil {
			return o, false, false, err
		}
		negative = negative || n < 0
		if int64(int(n)) != n {
			unholdable = true
			continue
		}
		*field = new(int(n))
	}
	for name, field := range map[string]*any{"min": &o.min, "exclusive_min": &o.exclusiveMin, "max": &o.max,
		"exclusive_max": &o.exclusiveMax, "multiple_of": &o.multipleOf} {
		raw, ok := c.options[name]
		if !ok || !keep(name) {
			continue
		}
		if *field, err = readBound(c.format, raw); err != nil {
			return o, false, false, fmt.Errorf("the option %s: %w", name, err)
		}
	}
	if raw, ok := c.options["z_reading"]; ok && keep("z_reading") {
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			return o, false, false, err
		}
		switch name {
		case "rfc9557":
			o.zReading = datetime.ZReadingRFC9557
		case "rfc3339":
			o.zReading = datetime.ZReadingRFC3339
		default:
			return o, false, false, fmt.Errorf("a z_reading %q, which the contract does not name", name)
		}
	}
	return o, unholdable, negative, nil
}

// zReadingOf is the reading of Z that a case names, or the default where it names none: the one its
// writer is given, as the contract says.
func zReadingOf(c suiteCase) (datetime.ZReading, error) {
	o, _, _, err := optionsOf(c, func(name string) bool { return name == "z_reading" })
	return o.zReading, err
}

func allOptions(string) bool { return true }

// onTheText says which options are of the text: those that name a length.
func onTheText(name string) bool { return name == "min_length" || name == "max_length" }

// ask asks the library one case through every read it has. It says whether the case states an
// option that an int of this platform cannot hold, which the type refuses, and whether it states
// one below 0.
func ask(c suiteCase) (unholdable, negative bool, err error) {
	f := theFormats[c.format]
	options, unholdable, negative, err := optionsOf(c, allOptions)
	if err != nil {
		return false, false, err
	}
	switch {
	case c.refusesOption:
		if unholdable {
			return true, negative, nil
		}
		_, err := f.parser(options)
		if err == nil {
			return false, negative, errors.New("the options make a parser, and the case refuses them")
		}
		if _, ok := err.(*datetime.SyntaxError); ok {
			return false, negative, fmt.Errorf("the refusal of options is a SyntaxError: %w", err)
		}
		if _, ok := err.(*datetime.ConstraintError); ok {
			return false, negative, fmt.Errorf("the refusal of options is a ConstraintError: %w", err)
		}
		return false, negative, nil
	case unholdable:
		return true, negative, errors.New("a case of an option no int holds does not refuse the options")
	case c.value != nil:
		return false, negative, askValue(c, f)
	}
	parser, err := f.parser(options)
	if err != nil {
		return false, negative, fmt.Errorf("the options are refused: %w", err)
	}
	var reads []namedRead
	if len(c.options) == 0 {
		reads = append(reads, f.plain...)
	}
	reads = append(reads, namedRead{"the parser", parser.parse, parser.valid})
	// A read of a range of a larger text is a read of a slice of it, which no entry point has of
	// its
	// own: what stands before and after the slice changes no answer. TestARangeOfALargerText holds
	// it.
	for _, r := range reads {
		got, err := r.parse(c.text)
		if err := judge(c, f, r, got, err); err != nil {
			return false, negative, fmt.Errorf("%s: %w", r.by, err)
		}
		if valid := r.valid(c.text); valid != (c.accepted != nil) {
			return false, negative, fmt.Errorf("%s.Valid answers %v", r.by, valid)
		}
	}
	return false, negative, nil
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

// judge holds one read of a text to the case.
func judge(c suiteCase, f format, r namedRead, got any, err error) error {
	switch {
	case c.reason != "" && slices.Contains(listedLimits[c.reason], c.format):
		refusal, ok := err.(*datetime.LimitError)
		if !ok {
			return fmt.Errorf("got %T %v, want a *LimitError for %s", err, err, c.reason)
		}
		if string(refusal.Limit) != c.reason || refusal.Index != c.index || refusal.Bound != wantBound(c) {
			return fmt.Errorf("refused for %s at %d with bound %d, want %s at %d", refusal.Limit, refusal.Index,
				refusal.Bound, c.reason, c.index)
		}
	case c.reason != "":
		refusal, ok := err.(*datetime.SyntaxError)
		if !ok {
			return fmt.Errorf("got %T %v, want a *SyntaxError for %s", err, err, c.reason)
		}
		if string(refusal.Reason) != c.reason || refusal.Index != c.index {
			return fmt.Errorf("refused for %s at %d, want %s at %d", refusal.Reason, refusal.Index, c.reason, c.index)
		}
	case c.constraint != "":
		refusal, ok := err.(*datetime.ConstraintError)
		if !ok {
			return fmt.Errorf("got %T %v, want a *ConstraintError for %s", err, err, c.constraint)
		}
		if string(refusal.Constraint) != camel(c.constraint) {
			return fmt.Errorf("refused by %s, want %s", refusal.Constraint, camel(c.constraint))
		}
		if err := judgeViolation(c, f); err != nil {
			return err
		}
	default:
		if err != nil {
			return fmt.Errorf("refused: %w", err)
		}
		return judgeAccepted(c, f, got)
	}
	if got != f.zero {
		return fmt.Errorf("a value, %v, beside a refusal", got)
	}
	return nil
}

// judgeViolation asks the judgement of a value by the options, as the contract says: where the
// constraint is on the value, the text is read again with the options that are of the text alone,
// and the value is judged by all of them. A constraint on the text asks none.
func judgeViolation(c suiteCase, f format) error {
	if onTheText(c.constraint) {
		return nil
	}
	of, _, _, err := optionsOf(c, onTheText)
	if err != nil {
		return err
	}
	reading, err := f.parser(of)
	if err != nil {
		return fmt.Errorf("the options without those of the value are refused: %w", err)
	}
	value, err := reading.parse(c.text)
	if err != nil {
		return fmt.Errorf("the text read with no option on the value is refused: %w", err)
	}
	all, _, _, err := optionsOf(c, allOptions)
	if err != nil {
		return err
	}
	whole, err := f.parser(all)
	if err != nil {
		return err
	}
	if got, ok := whole.violation(value); !ok || string(got) != camel(c.constraint) {
		return fmt.Errorf("Violation answers %q, %v, want %s", got, ok, camel(c.constraint))
	}
	return nil
}

// camel names an option as the contract spells it, and the port in its own casing.
func camel(name string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(name, "_") {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return out.String()
}

func judgeAccepted(c suiteCase, f format, got any) error {
	if c.written == nil {
		return errors.New("an accepted case that holds no written")
	}
	if err := f.judge(c, got); err != nil {
		return err
	}
	z, err := zReadingOf(c)
	if err != nil {
		return err
	}
	text, err := f.text(got, z)
	if err != nil || text != *c.written {
		return fmt.Errorf("written %q, %v, want %q", text, err, *c.written)
	}
	// What is written is read again, with no option, as an equal value: a writer is not held to a
	// limit of length, and no text it writes is longer than the default. It is read under the
	// reading of Z that wrote it.
	again, err := f.parser(optionValues{zReading: z})
	if err != nil {
		return err
	}
	back, err := again.parse(text)
	if err != nil || !equalValues(back, got) {
		return fmt.Errorf("the text written reads again as %v, %v", back, err)
	}
	return nil
}

// equalValues compares two values of one format: a time.Time by its instant and its offset, as
// Equal
// and Zone give them, and the others as they are.
func equalValues(a, b any) bool {
	if x, ok := a.(time.Time); ok {
		y := b.(time.Time)
		_, ox := x.Zone()
		_, oy := y.Zone()
		return x.Equal(y) && ox == oy && (x.Location() == datetime.UnknownOffset()) == (y.Location() == datetime.UnknownOffset())
	}
	return a == b
}

// askValue asks the writer of a case of a value: the host's value is made of the fields, and
// written. The text is exactly the case's, or the writer refuses, for the reason that the case
// gives.
func askValue(c suiteCase, f format) error {
	v, err := f.make(c)
	if err != nil {
		return fmt.Errorf("the value is not made: %w", err)
	}
	z, err := zReadingOf(c)
	if err != nil {
		return err
	}
	text, err := f.text(v, z)
	if c.written != nil {
		if err != nil || text != *c.written {
			return fmt.Errorf("written %q, %v, want %q", text, err, *c.written)
		}
		return nil
	}
	refusal, ok := err.(*datetime.TextError)
	if !ok {
		return fmt.Errorf("written %q, %v, want a *TextError for %s", text, err, c.reason)
	}
	if string(refusal.Reason) != c.reason {
		return fmt.Errorf("refused for %s, want %s", refusal.Reason, c.reason)
	}
	if text != "" {
		return fmt.Errorf("a text, %q, beside a refusal", text)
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
			t.Errorf("%s: skipped %v, and holds a lone surrogate or a refusal of a declared reason %v", c.id, skipped, want)
		}
	}
}
