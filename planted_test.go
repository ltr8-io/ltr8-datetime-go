package datetime_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// plantedHub makes a copy of the hub's cases, edits it, and judges it as the suite is judged: by
// judgeHub, which is the function that runs the suite.
func plantedHub(t *testing.T, edit func(dir string)) *result {
	t.Helper()
	src := filepath.Join(hubDirectory(t, hubName, hubVariable), "conformance", "cases")
	hub := t.TempDir()
	dir := filepath.Join(hub, "conformance", "cases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit(dir)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatalf("the planted suite is not read: %v", err)
	}
	return res
}

// inCase replaces the first old of the line of the case id with replacement. It fails where the
// case or the old text is not there, so that a plant that changes nothing is no plant.
func inCase(t *testing.T, dir, id, old, replacement string) {
	t.Helper()
	family, _, _ := strings.Cut(id, ".")
	path := filepath.Join(dir, family+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	found := false
	for i, line := range lines {
		if !strings.HasPrefix(line, `{"id": "`+id+`", `) {
			continue
		}
		if !strings.Contains(line, old) || old == replacement {
			t.Fatalf("%s holds no %q to change to %q: %s", id, old, replacement, line)
		}
		lines[i] = strings.Replace(line, old, replacement, 1)
		found = true
	}
	if !found {
		t.Fatalf("no case %s", id)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

type plant struct{ name, id, old, replacement string }

// A reader that passed a wrong answer would hold the library to nothing. Each plant is a wrong
// answer in a copy of the cases, in a case that nothing else would refuse, and each member that a
// case can state has one: the format, each option, the input, the octets, the value, each field of
// an answer, the written text, the reason, a reason that names no index, the index, the constraint,
// and the verdict of each format. The reader is judgeHub, as it is for the suite, and it must fail
// the very case, and read the copy without a fault. A refused text is planted as accepted too.
func TestAPlantedWrongAnswerFailsTheReader(t *testing.T) {
	control := plantedHub(t, func(string) {})
	if len(control.failures) != 0 || len(control.faults) != 0 || len(countsFault(control)) != 0 {
		t.Fatalf("the copy fails before anything is planted: %v %v %v", control.failures, control.faults, countsFault(control))
	}
	const rfc = "rfc-examples.date-time.1"
	for _, p := range []plant{
		{"a year", rfc, `"year": 1985`, `"year": 1986`},
		{"a month", rfc, `"month": 4`, `"month": 5`},
		{"a day", rfc, `"day": 12`, `"day": 13`},
		{"an hour", rfc, `"hour": 23`, `"hour": 22`},
		{"a minute", rfc, `"minute": 20`, `"minute": 21`},
		{"a second", rfc, `"second": 50`, `"second": 51`},
		{"a nanosecond", rfc, `"nanosecond": 520000000`, `"nanosecond": 52000000`},
		{"an offset", "rfc-examples.date-time.2", `"offset_minutes": -480`, `"offset_minutes": 480`},
		{"an unknown offset, false for true", "host-values.instant.5", `"unknown_offset": true`, `"unknown_offset": false`},
		{"an unknown offset, false for true, of a Z", rfc, `"unknown_offset": true`, `"unknown_offset": false`},
		{"a date's year", "rfc-examples.date.1", `"year": 1985`, `"year": 1984`},
		{"a date's month", "rfc-examples.date.1", `"month": 4`, `"month": 3`},
		{"a date's day", "rfc-examples.date.1", `"day": 12`, `"day": 11`},
		{"a time's hour", "rfc-examples.time.1", `"hour": 23`, `"hour": 22`},
		{"a time's offset", "rfc-examples.time.1", `"offset_minutes": 0`, `"offset_minutes": 60`},
		{"a time's unknown offset", "host-values.unknown.3", `"unknown_offset": true`, `"unknown_offset": false`},
		{"a duration's nanoseconds", "duration-values.duration.2", `"nanoseconds": "0"`, `"nanoseconds": "1"`},
		{"a duration's nanoseconds, negative for none", "options.duration.1", `"nanoseconds": "-3600000000000"`,
			`"nanoseconds": "3600000000000"`},
		{"a period's months", "period-values.period.1", `"months": 0`, `"months": 1`},
		{"a written date-time, its offset", "rfc-examples.date-time.2", `-08:00"}`, `-07:00"}`},
		{"a written date-time, its fraction", rfc, `"written": "1985-04-12T23:20:50.52Z"`, `"written": "1985-04-12T23:20:50.520Z"`},
		{"a written date-time, the unknown offset", "host-values.instant.5", `"written": "0000-02-29T12:00:00Z"`,
			`"written": "0000-02-29T12:00:00-00:00"`},
		{"a written date", "rfc-examples.date.1", `"written": "1985-04-12"`, `"written": "1985-4-12"`},
		{"a written time", "rfc-examples.time.1", `"written": "23:20:50.52Z"`, `"written": "23:20:50.520Z"`},
		{"a written duration", "duration-values.duration.2", `"written": "PT0S"`, `"written": "P0D"`},
		{"a written period", "period-values.period.1", `"written": "P0M"`, `"written": "P0Y"`},
		{"a value written", "choice-writing.date.1", `"written": "2026-01-31"`, `"written": "2026-01-30"`},
		{"a value's field", "choice-writing.date.1", `"day": 31`, `"day": 30`},
		{"a value's year", "choice-writing.date.2", `"year": 0`, `"year": 1`},
		{"an input", "rfc-examples.date.1", `"input": "1985-04-12"`, `"input": "1985-04-13"`},
		{"an input of octets", "octets.date.1", `"octets": "323032362d30ff2d3031"`, `"octets": "323032362d30302d3031"`},
		{"a verdict, accepted for refused", "rfc-examples.date.1",
			`"accepted": {"day": 12, "month": 4, "year": 1985}, "written": "1985-04-12"`, `"refused": {"reason": "DIGIT", "index": 0}`},
		{"a verdict, refused for accepted (a date)", "date-grammar.date.2", `"refused": {"reason": "DIGIT", "index": 0}`,
			`"accepted": {"day": 31, "month": 1, "year": 2026}, "written": "2026-01-31"`},
		{"a verdict, refused for accepted (a time)", "time-grammar.time.2", `"refused": {"reason": "DIGIT", "index": 0}`,
			`"accepted": {"hour": 2, "minute": 34, "nanosecond": 0, "offset_minutes": 0, "second": 56, "unknown_offset": false}, "written": "02:34:56Z"`},
		{"a verdict, refused for accepted (a date-time)", "date-time-grammar.date-time.2",
			`"refused": {"reason": "DIGIT", "index": 0}`, `"accepted": {"day": 31, "hour": 12, "minute": 34, "month": 1, "nanosecond": 0, "offset_minutes": 0, "second": 56, "unknown_offset": false, "year": 2026}, "written": "2026-01-31T12:34:56Z"`},
		{"a verdict, refused for accepted (a duration)", "duration-grammar.duration.2", `"refused": {"reason": "DESIGNATOR", "index": 0}`,
			`"accepted": {"nanoseconds": "0"}, "written": "PT0S"`},
		{"a verdict, refused for accepted (a period)", "period-grammar.period.2", `"refused": {"reason": "DESIGNATOR", "index": 0}`,
			`"accepted": {"months": 0}, "written": "P0M"`},
		{"a verdict of a refused leap second", "choice-leap-second.date-time.3", `"refused": {"reason": "LEAP_SECOND", "index": 17}`,
			`"accepted": {"day": 31, "hour": 23, "minute": 59, "month": 12, "nanosecond": 0, "offset_minutes": 0, "second": 59, "unknown_offset": false, "year": 2016}, "written": "2016-12-31T23:59:59Z"`},
		{"a verdict of a refused fraction of ten digits", "choice-fraction-length.time.1",
			`"refused": {"reason": "FRACTION_LENGTH", "index": 18}`,
			`"accepted": {"hour": 12, "minute": 0, "nanosecond": 123456789, "offset_minutes": 0, "second": 0, "unknown_offset": false}, "written": "12:00:00.123456789Z"`},
		{"a verdict of a value, refused for written", "choice-writing.date.1", `"written": "2026-01-31"`,
			`"refused": {"reason": "YEAR"}`},
		{"a verdict of a value, written for refused", "choice-writing.date.4", `"refused": {"reason": "YEAR"}`,
			`"written": "10000-01-01"`},
		{"a reason", "date-grammar.date.2", `"reason": "DIGIT"`, `"reason": "SEPARATOR"`},
		{"a reason of a time", "time-grammar.time.2", `"reason": "DIGIT"`, `"reason": "HOUR"`},
		{"a reason of a duration", "duration-grammar.duration.2", `"reason": "DESIGNATOR"`, `"reason": "ORDER"`},
		{"a reason of a period", "period-grammar.period.2", `"reason": "DESIGNATOR"`, `"reason": "COMPONENT"`},
		{"a reason that is the first of two faults", "first-fault.date-time.1", `"reason": "MONTH"`, `"reason": "DAY"`},
		{"an index", "first-fault.date-time.1", `"index": 5`, `"index": 6`},
		{"an index, one less", "first-fault.date-time.2", `"index": 8`, `"index": 7`},
		{"an index of octets", "octets.date.1", `"index": 6`, `"index": 5`},
		{"a constraint", "options.date.39", `"constraint": "max"`, `"constraint": "min"`},
		{"an option, exclusive_min, on an accepted text", "options.date.11", `"exclusive_min": "2026-01-01"`,
			`"exclusive_min": "2026-01-02"`},
		{"a format, date for time", "rfc-examples.date.1", `"format": "date"`, `"format": "time"`},
		{"a format, time for date", "rfc-examples.time.1", `"format": "time"`, `"format": "date"`},
		{"an option that is no date", "options.date.1", `"min": "2026-01-01"`, `"min": "2026-1-01"`},
		{"an accepted with a field short", "rfc-examples.date.1", `"day": 12, `, ``},
		{"an accepted with a field more", "rfc-examples.date.1", `"day": 12, `, `"day": 12, "hour": 1, `},
		{"an option, min", "options.date.1", `"min": "2026-01-01"`, `"min": "2025-12-31"`},
		{"an option, fraction_digits", "options.time.1", `"fraction_digits": 0`, `"fraction_digits": 3`},
		{"an option, multiple_of", "options.duration.85", `"multiple_of": "PT15M"`, `"multiple_of": "PT7M"`},
		{"an option, min_length", "choice-length-limit.duration.upper-bound.9", `"min_length": 512`, `"min_length": 513`},
		{"an option, max_length", "choice-length-limit.duration.upper-bound.9", `"max_length": 512`, `"max_length": 511`},
		{"an option below 0, made", "choice-length-limit.duration.refused.1", `"min_length": -1`, `"min_length": 1`},
		{"an option, a bound that is a time at another offset", "host-values.unknown.3", `"min": "09:00:00-00:00"`,
			`"min": "09:00:01-00:00"`},
		{"a count's seconds", "epoch-seconds-range.conversion.1", `"seconds": 0`, `"seconds": 1`},
		{"a count's text", "epoch-seconds-grammar.issue.2", `"text": "0"`, `"text": "-0"`},
		{"a count's date-time", "epoch-seconds-range.conversion.1", `"date_time": "1970-01-01T00:00:00Z"`,
			`"date_time": "1970-01-01T00:00:01Z"`},
		{"a count's seconds, as a value", "epoch-seconds-writing.written.5", `"seconds": 1659578233`,
			`"seconds": 1659578234`},
		{"a count's fraction, as a value", "epoch-seconds-writing.written.5", `"nanosecond": 0`, `"nanosecond": 1`},
		{"a count of a read", "choice-length-limit.duration.default.8", `"count": 65`, `"count": 64`},
		{"a count of a write", "epoch-seconds-writing.options.7", `"count": 10`, `"count": 9`},
		{"a count of a text written past a bound", "epoch-seconds-length.set.19", `"written": "7"`, `"written": "07"`},
		{"a constraint of a write", "writing-options.date.11", `"constraint": "min"`, `"constraint": "exclusive_max"`},
		{"a reason of a write, DIGIT", "epoch-seconds-writing.options.3", `"reason": "DIGIT"`, `"reason": "FRACTION"`},
		{"a verdict of a value under options, written for refused", "writing-options.date.3",
			`"refused": {"constraint": "min"}`, `"written": "2025-12-31"`},
		{"an option of a value", "writing-options.date.1", `"max": "2026-12-31"`, `"max": "2026-06-14"`},
	} {
		t.Run("failure/"+p.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { inCase(t, dir, p.id, p.old, p.replacement) })
			if len(res.faults) != 0 {
				t.Errorf("the plant is a fault of the suite and no wrong answer: %v", res.faults)
			}
			if !slices.ContainsFunc(res.failures, func(f string) bool { return strings.HasPrefix(f, p.id+": ") }) {
				t.Errorf("the reader passed a wrong answer; failures %v", res.failures)
			}
			if len(res.failures) != 1 {
				t.Errorf("%d cases failed, want the one: %v", len(res.failures), res.failures)
			}
		})
	}
	for _, p := range []plant{
		{"a constraint, exclusive", "options.date.45", `"constraint": "max"`, `"constraint": "exclusive_max"`},
		{"a reason that names no index, given one", "choice-writing.date.4", `"reason": "YEAR"`, `"reason": "YEAR", "index": 0`},
		{"a reason that names an index, given none", "date-grammar.date.2", `, "index": 0`, ``},
		{"a reason of a value", "choice-writing.duration.16", `"reason": "MAGNITUDE"`, `"reason": "YEAR"`},
		{"a format the hub does not list", "rfc-examples.date.1", `"format": "date"`, `"format": "uri"`},
		{"a key the contract does not name", "rfc-examples.date.1", `"written"`, `"planted": 1, "written"`},
		{"a key of another case", "rfc-examples.date.1", `"written"`, `"Written"`},
		{"an id of another family", "rfc-examples.date.1", `{"id": "rfc-examples.`, `{"id": "options.`},
		{"an id not of the form", "rfc-examples.date.1", `"rfc-examples.date.1"`, `"rfc-examples.Date.1"`},
		{"an index outside the text", "first-fault.date-time.1", `"index": 5`, `"index": 99`},
		{"an index below 0", "first-fault.date-time.1", `"index": 5`, `"index": -1`},
		{"an index that is no integer", "first-fault.date-time.1", `"index": 5`, `"index": 5.0`},
		{"an index past 2^53 - 1", "first-fault.date-time.1", `"index": 5`, `"index": 9007199254740992`},
		{"an index with an exponent", "first-fault.date-time.1", `"index": 5`, `"index": 5e0`},
		{"a reason the hub does not list", "first-fault.date-time.1", `"reason": "MONTH"`, `"reason": "YEARS"`},
		{"a reason of another format", "date-grammar.date.2", `"reason": "DIGIT"`, `"reason": "DESIGNATOR"`},
		{"an option the hub does not list", "options.date.1", `"min": "2026-01-01"`, `"least": "2026-01-01"`},
		{"an option of another format", "options.date.1", `"min": "2026-01-01"`, `"fraction_digits": 1`},
		{"an option that is no integer", "options.time.1", `"fraction_digits": 0`, `"fraction_digits": 0.5`},
		{"a refusal that is two", "first-fault.date-time.1", `"refused": {"reason": "MONTH", "index": 5}`,
			`"refused": {"reason": "MONTH", "index": 5, "constraint": "min"}`},
		{"a refusal of nothing", "first-fault.date-time.1", `"refused": {"reason": "MONTH", "index": 5}`, `"refused": {}`},
		{"options refused beside a text", "choice-length-limit.duration.refused.1", `"refused": {"options": true}`,
			`"input": "PT1S", "refused": {"options": true}`},
		{"options refused as false", "choice-length-limit.duration.refused.1", `"options": true`, `"options": false`},
		{"a string that holds a lone surrogate", "rfc-examples.date.1", `"input": "1985`, `"input": "\ud8001985`},
		{"two of input and octets", "octets.date.1", `"octets"`, `"input": "x", "octets"`},
		{"two of refused and accepted", "rfc-examples.date.1", `"accepted"`, `"refused": {"reason": "DIGIT", "index": 0}, "accepted"`},
		{"a written beside a refusal", "date-grammar.date.2", `"refused"`, `"written": "x", "refused"`},
		{"a value beside an input", "rfc-examples.date.1", `"input": "1985-04-12"`, `"input": "1985-04-12", "value": {"day": 1}`},
		{"no id", "rfc-examples.date.1", `{"id": "rfc-examples.date.1", `, `{`},
		{"no format", "rfc-examples.date.1", `"format": "date", `, ``},
		{"an accepted with no written", "rfc-examples.date.1", `, "written": "1985-04-12"`, ``},
		{"a refusal for a length without a count", "choice-length-limit.duration.default.8", `, "count": 65`, ``},
		{"a count beside a constraint that bounds no length", "options.date.39", `"constraint": "max"`,
			`"constraint": "max", "count": 1`},
		{"a count beside a reason", "date-grammar.date.2", `"index": 0`, `"index": 0, "count": 1`},
		{"a count below 0", "choice-length-limit.duration.default.8", `"count": 65`, `"count": -1`},
		{"a writer's reason beside a text", "date-grammar.date.2", `"reason": "DIGIT"`, `"reason": "YEAR"`},
		{"a reason of no read and no writer, of a value", "choice-writing.date.4", `"reason": "YEAR"`,
			`"reason": "MAGNITUDE"`},
		{"keys of a case out of order", "rfc-examples.date.1", `"id": "rfc-examples.date.1", "format": "date"`,
			`"format": "date", "id": "rfc-examples.date.1"`},
		{"keys of a refusal out of order", "choice-length-limit.duration.default.8",
			`{"constraint": "max_length", "count": 65}`, `{"count": 65, "constraint": "max_length"}`},
		{"keys of options out of order", "options.date.39", `{"max": "2026-12-31", "min": "2026-01-01"}`,
			`{"min": "2026-01-01", "max": "2026-12-31"}`},
		{"a space where the layout has none", "rfc-examples.date.1", `"format": "date"`, `"format":  "date"`},
		{"a character escaped where the layout writes it", "rfc-examples.date.1", `"input": "1985-04-12"`,
			`"input": "1985\u002d04-12"`},
		{"an id twice", "rfc-examples.date.1", `"rfc-examples.date.1"`, `"rfc-examples.date.2"`},
	} {
		t.Run("fault/"+p.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { inCase(t, dir, p.id, p.old, p.replacement) })
			if len(res.faults) == 0 {
				t.Errorf("the reader passed a fault of the suite; failures %v", res.failures)
			}
		})
	}
}

// A fault of the directory or the file as a whole, and a suite that is not the one that was pinned.
func TestAPlantedFaultOfTheSuiteFailsTheReader(t *testing.T) {
	cases := func(dir string) string { return filepath.Join(dir, "rfc-examples.json") }
	for name, edit := range map[string]func(t *testing.T, dir string){
		"a family that is not the file's": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `{"family": "rfc-examples"`, `{"family": "rfc-exampl3s"`)
		},
		"a key of the file that the contract does not name": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `{"family": "rfc-examples"`, `{"planted": 1, "family": "rfc-examples"`)
		},
		"a file that lacks its cases": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `"cases"`, `"kases"`)
		},
		"a directory whose name ends in .json": func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "planted.json"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"a link whose name ends in .json": func(t *testing.T, dir string) {
			if err := os.Symlink("rfc-examples.json", filepath.Join(dir, "planted.json")); err != nil {
				t.Skip("no link here:", err) // Windows, which CI does not run.
			}
		},
		"a byte order mark": func(t *testing.T, dir string) {
			raw, err := os.ReadFile(cases(dir))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(cases(dir), append([]byte("\xef\xbb\xbf"), raw...), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"a version of the case format that is not read": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "version 3 of the case format.", "version 2 of the case format.")
		},
		"a writer's reason whose row says no case, of which a value is refused": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "| a fraction of a second, which the form cannot write (A count of seconds) |",
				"| no case: planted |")
		},
		"a README with no section of the writer's reasons": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "\n## The writer's reasons\n", "\n## The writers' reasons\n")
		},
		"a README with no section of the writer's options": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "\n## The writer's options\n", "\n## The writers' options\n")
		},
		"a README with no row of the writer's reasons": func(t *testing.T, dir string) {
			readme := filepath.Join(dir, "README.md")
			raw, err := os.ReadFile(readme)
			if err != nil {
				t.Fatal(err)
			}
			kept := slices.DeleteFunc(strings.Split(string(raw), "\n"), func(line string) bool {
				return writerReasonRow.MatchString(line)
			})
			if err := os.WriteFile(readme, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"a README with no row of the writer's options": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "| `z_reading` | `time`, `date-time` |", "")
		},
		"a README that states no version": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "The cases are written to version 3", "The cases are written for 3")
		},
	} {
		t.Run(name, func(t *testing.T) {
			var res *result
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("the reader panicked: %v", r)
					}
				}()
				res = plantedHub(t, func(dir string) { edit(t, dir) })
			}()
			if len(res.faults) == 0 {
				t.Errorf("the reader passed a fault of the suite")
			}
		})
	}
	t.Run("count/a file of no case", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw := `{"family": "planted", "about": "Nothing.", "cases": [` + "\n]}\n"
			if err := os.WriteFile(filepath.Join(dir, "planted.json"), []byte(raw), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(res.faults) != 0 || len(countsFault(res)) == 0 {
			t.Errorf("a file of no case: faults %v, counts %v", res.faults, countsFault(res))
		}
	})
	t.Run("count/a file gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			if err := os.Remove(filepath.Join(dir, "rfc-examples.json")); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite without a family passed")
		}
	})
	t.Run("count/a case gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw, err := os.ReadFile(cases(dir))
			if err != nil {
				t.Fatal(err)
			}
			lines := slices.Delete(strings.Split(string(raw), "\n"), 2, 3)
			if err := os.WriteFile(cases(dir), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite with a case less passed")
		}
	})
	t.Run("count/the last case gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw, err := os.ReadFile(filepath.Join(dir, "rfc-examples.json"))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(raw), "\n")
			last := len(lines) - 3 // Before the closing "]}" and the line feed.
			lines[last-1] = strings.TrimSuffix(lines[last-1], ",")
			lines = slices.Delete(lines, last, last+1)
			if err := os.WriteFile(filepath.Join(dir, "rfc-examples.json"), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(res.faults) != 0 || len(countsFault(res)) == 0 {
			t.Errorf("a suite with its last case gone: faults %v, counts %v", res.faults, countsFault(res))
		}
	})
	t.Run("count/a case of a lone surrogate gone, which the declaration marks", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw, err := os.ReadFile(filepath.Join(dir, "choice-length-limit.json"))
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(raw), "\n")
			lines = slices.DeleteFunc(lines, func(line string) bool {
				return strings.Contains(line, `"input": [`)
			})
			if err := os.WriteFile(filepath.Join(dir, "choice-length-limit.json"), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite of no case that the lone_surrogates declaration marks passed")
		}
	})
}

func rewrite(t *testing.T, path, old, replacement string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s holds no %q", path, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, replacement, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}
