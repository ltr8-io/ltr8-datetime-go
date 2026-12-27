package datetime_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	datetime "ltr8.io/datetime"
)

// A portPlantCase is a wrong answer of one kind, put in place of the port's in one case.
type portPlantCase struct {
	name, id string
	plant    portPlant
}

// The changes a plant makes to an answer of the port, at one entry point of one format alone, so
// that the reader is shown to compare that answer there.
func onRead(at string, change func(answer) answer) func(string, answer) answer {
	return func(by string, got answer) answer {
		if by == at {
			return change(got)
		}
		return got
	}
}

func onWrite(at string, change func(out []byte, err error) ([]byte, error)) func(string, []byte, error) ([]byte, error) {
	return func(by string, out []byte, err error) ([]byte, error) {
		if by == at {
			return change(out, err)
		}
		return out, err
	}
}

func onCheck(at string) func(string, bool) bool {
	return func(by string, ok bool) bool { return ok != (by == at) }
}

// The refusals of the library, each with one field changed.
func syntaxWith(edit func(*datetime.SyntaxError)) func(answer) answer {
	return func(got answer) answer {
		e := *got.err.(*datetime.SyntaxError)
		edit(&e)
		got.err = &e
		return got
	}
}

func limitWith(edit func(*datetime.LimitError)) func(answer) answer {
	return func(got answer) answer {
		e := *got.err.(*datetime.LimitError)
		edit(&e)
		got.err = &e
		return got
	}
}

func constraintWith(edit func(*datetime.ConstraintError)) func(answer) answer {
	return func(got answer) answer {
		e := *got.err.(*datetime.ConstraintError)
		edit(&e)
		got.err = &e
		return got
	}
}

func writeRefusedWith(edit func(error) error) func([]byte, error) ([]byte, error) {
	return func(out []byte, err error) ([]byte, error) { return out, edit(err) }
}

func constraintOf(err error, edit func(*datetime.ConstraintError)) error {
	e := *err.(*datetime.ConstraintError)
	edit(&e)
	return &e
}

// The entry points, by the names the reader reports them by.
const (
	ofOptions  = "the format of the options: "
	ofStandard = "the standard format: "
	again      = "the value read again: "
)

// A reader that compared nothing would pass every case. Each plant puts a wrong answer of one kind
// in place of the port's, at one entry point, in one case, through judgeHub, the function that runs
// the suite: the verdict, the reason, the index, the constraint, the kind of the refusal, the
// count, the bound, the value read, the text answered, the text written, the check of a write, and
// a refused write that writes to its sink. Each is of a read, a write of a value, a write by parts,
// a write of a text, a write of a value read again and a write past a bound of the case, of the
// format of the options and of the standard format. The reader fails the very case and no other.
func TestAPlantedWrongAnswerOfThePortFailsTheReader(t *testing.T) {
	hub := hubDirectory(t, hubName, hubVariable)
	const (
		syntax      = "date-grammar.date.2"                         // DIGIT at 0.
		limit       = "choice-span-range.duration.1"                // MAGNITUDE at 2.
		length      = "choice-length-limit.duration.default.8"      // max_length, a count of 65.
		bound       = "options.date.39"                             // max, a value read again.
		date        = "rfc-examples.date.1"                         // 1985-04-12.
		value       = "choice-writing.date.1"                       // Written, of no option.
		valueOf     = "writing-options.date.1"                      // Written, under options.
		year        = "choice-writing.date.4"                       // YEAR.
		digit       = "epoch-seconds-writing.options.3"             // DIGIT, of a write.
		writeLength = "epoch-seconds-writing.options.7"             // max_length of a write, a count of 10.
		writeBound  = "writing-options.date.3"                      // min of a write.
		orLength    = "choice-length-limit.duration.first.3"        // max, written again past a min_length set.
		spelled     = "choice-length-limit.duration.set.7"          // PT5S, short of a min_length of 13.
		spelledDef  = "choice-length-limit.duration.upper-bound.10" // Written past a length.
	)
	accept := func(got answer) answer { return answer{v: got.v, ok: true} }
	refuse := func(got answer) answer {
		return answer{v: got.v, err: &datetime.SyntaxError{Reason: datetime.ReasonDigit}}
	}
	writes := func(out []byte, err error) ([]byte, error) { return append(out, "PT5S"...), nil }
	appends := func(out []byte, err error) ([]byte, error) { return append(out, 'z'), err }
	sinkAfter := func(out []byte, err error) ([]byte, error) {
		_ = append(out, 'z') // Into dst's spare room, which out does not reach.
		return out, err
	}
	otherText := func(out []byte, err error) ([]byte, error) { return append(out[:len(out)-1], '9'), err }
	firstByte := func(out []byte, err error) ([]byte, error) {
		b := append([]byte{}, out...)
		b[0] = 'y'
		return b, err
	}
	refuses := func(out []byte, err error) ([]byte, error) {
		return out[:1], &datetime.ConstraintError{Constraint: datetime.ConstraintMax, Count: -1, Bound: -1}
	}
	for _, p := range []portPlantCase{
		// A read refused: its verdict, its kind, its reason or limit, its index, its constraint and
		// its figures.
		{"a refused read that reads", syntax, portPlant{read: onRead(ofOptions+"Parse", accept)}},
		{"a refused Try read that answers true", syntax, portPlant{read: onRead(ofStandard+"TryParseRange", accept)}},
		{"a refused Valid that answers true", syntax, portPlant{read: onRead(ofOptions+"ValidBytes", accept)}},
		{"a refused read with a value beside it", syntax, portPlant{read: onRead(ofOptions+"ParseValue",
			func(got answer) answer { got.v = datetime.Date{}; return got })}},
		{"a reason", syntax, portPlant{read: onRead(ofOptions+"Parse",
			syntaxWith(func(e *datetime.SyntaxError) { e.Reason = datetime.ReasonSeparator }))}},
		{"an index", syntax, portPlant{read: onRead(ofStandard+"ParseBytes",
			syntaxWith(func(e *datetime.SyntaxError) { e.Index++ }))}},
		{"the kind, a syntax refusal for a limit", limit, portPlant{read: onRead(ofOptions+"Parse",
			func(got answer) answer {
				e := got.err.(*datetime.LimitError)
				got.err = &datetime.SyntaxError{Reason: datetime.Reason(e.Limit), Index: e.Index}
				return got
			})}},
		{"the kind, a limit for a syntax refusal", syntax, portPlant{read: onRead(ofOptions+"Parse",
			func(got answer) answer {
				e := got.err.(*datetime.SyntaxError)
				got.err = &datetime.LimitError{Limit: datetime.Limit(e.Reason), Index: e.Index}
				return got
			})}},
		{"a limit", limit, portPlant{read: onRead(ofOptions+"ParseRange",
			limitWith(func(e *datetime.LimitError) { e.Limit = datetime.LimitFractionLength }))}},
		{"a limit's index", limit, portPlant{read: onRead(ofOptions+"Parse",
			limitWith(func(e *datetime.LimitError) { e.Index++ }))}},
		{"a limit's bound", limit, portPlant{read: onRead(ofOptions+"Parse",
			limitWith(func(e *datetime.LimitError) { e.Bound-- }))}},
		{"the kind, a syntax refusal for a constraint", length, portPlant{read: onRead(ofOptions+"Parse",
			func(got answer) answer { got.err = &datetime.SyntaxError{Reason: datetime.ReasonDigit}; return got })}},
		{"a constraint", bound, portPlant{read: onRead(ofOptions+"Parse",
			constraintWith(func(e *datetime.ConstraintError) { e.Constraint = datetime.ConstraintMin }))}},
		{"a count of a read", length, portPlant{read: onRead(ofStandard+"ParseNanosecondsBytes",
			constraintWith(func(e *datetime.ConstraintError) { e.Count++ }))}},
		{"a bound of a read", length, portPlant{read: onRead(ofOptions+"ParseString",
			constraintWith(func(e *datetime.ConstraintError) { e.Bound++ }))}},
		{"a count beside a constraint that holds none", bound, portPlant{read: onRead(ofOptions+"Parse",
			constraintWith(func(e *datetime.ConstraintError) { e.Count = 0 }))}},
		{"a bound beside a constraint that holds none", bound, portPlant{read: onRead(ofOptions+"Parse",
			constraintWith(func(e *datetime.ConstraintError) { e.Bound = 0 }))}},

		// A read accepted: its verdict, its value and its text.
		{"an accepted read that refuses", date, portPlant{read: onRead(ofStandard+"ParseValueRange", refuse)}},
		{"an accepted Try read that answers false", date, portPlant{read: onRead(ofOptions+"TryParseBytes",
			func(got answer) answer { got.ok = false; return got })}},
		{"an accepted Valid that answers false", date, portPlant{read: onRead(ofOptions+"Valid",
			func(got answer) answer { got.ok = false; return got })}},
		{"a value read", date, portPlant{read: onRead(ofOptions+"Parse",
			func(got answer) answer { got.v = mustDate(1985, 4, 13); return got })}},
		{"the text answered", date, portPlant{read: onRead(ofStandard+"TryParseStringBytes",
			func(got answer) answer { got.v = "1985-04-13"; return got })}},

		// A write of a text.
		{"a text written of a text", date, portPlant{write: onWrite(ofOptions+"AppendString", otherText)}},
		{"a text of a text written over dst", date, portPlant{write: onWrite(ofStandard+"AppendString", firstByte)}},
		{"a text refused that is written", syntax, portPlant{write: onWrite(ofOptions+"AppendString", writes)}},
		{"a text refused that appends", syntax, portPlant{write: onWrite(ofOptions+"AppendString", appends)}},
		{"a text refused that writes past dst", syntax, portPlant{write: onWrite(ofStandard+"AppendString", sinkAfter)}},
		{"a text refused for another reason", syntax, portPlant{write: onWrite(ofOptions+"AppendString",
			writeRefusedWith(func(error) error { return &datetime.SyntaxError{Reason: datetime.ReasonEnd} }))}},
		{"a text refused with another count", length, portPlant{write: onWrite(ofOptions+"AppendString",
			writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Count-- })
			}))}},
		{"a check of a text written", date, portPlant{check: onCheck(ofOptions + "WritableString")}},
		{"a check of a text refused", syntax, portPlant{check: onCheck(ofStandard + "WritableString")}},

		// A write of a value read, of a value, and by parts.
		{"a text written of a value read", date, portPlant{write: onWrite(ofOptions+"Append", otherText)}},
		{"a text written of a value read, by parts", date, portPlant{write: onWrite(ofStandard+"AppendFields",
			otherText)}},
		{"a text written of a value", value, portPlant{write: onWrite(ofStandard+"Append", otherText)}},
		{"a text written of a value, over dst", value, portPlant{write: onWrite(ofOptions+"AppendFields", firstByte)}},
		{"a text written of a value under options", valueOf, portPlant{write: onWrite(ofOptions+"AppendFields",
			otherText)}},
		{"a value written that is refused", value, portPlant{write: onWrite(ofOptions+"Append", refuses)}},
		{"a check of a value written", value, portPlant{check: onCheck(ofStandard + "Writable")}},
		{"a check by parts of a value read", date, portPlant{check: onCheck(ofOptions + "WritableFields")}},
		{"a value refused that is written", year, portPlant{write: onWrite(ofOptions+"Append", writes)}},
		{"a value refused that appends", year, portPlant{write: onWrite(ofStandard+"AppendFields", appends)}},
		{"a value refused that writes past dst", writeBound, portPlant{write: onWrite(ofOptions+"Append",
			sinkAfter)}},
		{"a check of a value refused", year, portPlant{check: onCheck(ofOptions + "WritableFields")}},
		{"the kind of a writer's reason", year, portPlant{write: onWrite(ofOptions+"Append",
			writeRefusedWith(func(error) error { return &datetime.SyntaxError{Reason: "YEAR"} }))}},
		{"a writer's reason", year, portPlant{write: onWrite(ofStandard+"Append",
			writeRefusedWith(func(error) error { return &datetime.TextError{Reason: datetime.TextReasonOffsetRange} }))}},
		{"the kind of a reason of a read, written", digit, portPlant{write: onWrite(ofOptions+"AppendSeconds",
			writeRefusedWith(func(error) error { return &datetime.TextError{Reason: "DIGIT"} }))}},
		{"a reason of a read, written", digit, portPlant{write: onWrite(ofOptions+"Append",
			writeRefusedWith(func(error) error { return &datetime.SyntaxError{Reason: datetime.ReasonEnd} }))}},
		{"the kind of a constraint, written", writeBound, portPlant{write: onWrite(ofOptions+"Append",
			writeRefusedWith(func(error) error { return &datetime.SyntaxError{Reason: datetime.ReasonDigit} }))}},
		{"a constraint, written", writeBound, portPlant{write: onWrite(ofOptions+"AppendFields",
			writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Constraint = datetime.ConstraintMax })
			}))}},
		{"a count of a write", writeLength, portPlant{write: onWrite(ofOptions+"AppendSeconds",
			writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Count++ })
			}))}},
		{"a bound of a write", writeLength, portPlant{write: onWrite(ofOptions+"Append",
			writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Bound++ })
			}))}},

		// A value read again and written again.
		{"a value read again that is written", bound, portPlant{write: onWrite(again+"Append", writes)}},
		{"a value read again that is checked true", bound, portPlant{check: onCheck(again + "WritableFields")}},
		{"a value read again refused for another constraint", bound, portPlant{write: onWrite(again+"AppendFields",
			writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Constraint = datetime.ConstraintMin })
			}))}},
		{"a value read again refused for a length the case sets, of another bound", orLength, portPlant{
			write: onWrite(again+"Append", writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Bound++ })
			}))}},
		{"a value read again refused for a length the case sets, by a count that does not break it", orLength,
			portPlant{write: onWrite(again+"AppendNanoseconds", writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Count = e.Bound })
			}))}},

		// A value read whose written a bound of the case breaks.
		{"a spelling out of bounds that is written", spelled, portPlant{write: onWrite(ofOptions+"Append",
			func([]byte, error) ([]byte, error) { b, _ := destination(); return append(b, "PT5S"...), nil })}},
		{"a spelling out of bounds refused with another count", spelled, portPlant{
			write: onWrite(ofOptions+"AppendNanoseconds", writeRefusedWith(func(err error) error {
				return constraintOf(err, func(e *datetime.ConstraintError) { e.Count++ })
			}))}},
		{"a spelling out of bounds, by the format without the bound", spelled, portPlant{
			write: onWrite("the format of the options but min_length: Append", otherText)}},
		{"a spelling out of a default bound that is written", spelledDef, portPlant{
			write: onWrite(ofOptions+"Append", func([]byte, error) ([]byte, error) {
				b, _ := destination()
				return append(b, "x"...), nil
			})}},
	} {
		t.Run(p.name, func(t *testing.T) {
			plant := p.plant
			plant.id = p.id
			planted = &plant
			defer func() { planted = nil }()
			res, err := judgeHub(hub)
			if err != nil {
				t.Fatal(err)
			}
			if len(res.faults) != 0 {
				t.Errorf("the plant is a fault of the suite: %v", res.faults)
			}
			if len(res.failures) != 1 || !strings.HasPrefix(res.failures[0], p.id+": ") {
				t.Errorf("the reader passed a wrong answer, or failed another case: %v", res.failures)
			}
		})
	}
}

// The hub's own plants, by its ltr8cases.py: wrong answers, breaches of the layout, and faults of
// what version 3 adds. Each changes what the notes it prints name, and the reader fails each: the
// case it names fails, or the suite is at fault, or the cases a capability marks are not the
// README's.
func TestTheHubsPlantsFailTheReader(t *testing.T) {
	hub := hubDirectory(t, hubName, hubVariable)
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("python3, which runs the hub's plants, is not here")
	}
	tool := filepath.Join(hub, "conformance", "tools", "ltr8cases.py")
	cases, err := filepath.Abs(filepath.Join(hub, "conformance", "cases"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"answer", "layout", "write"} {
		t.Run(kind, func(t *testing.T) {
			copied := t.TempDir()
			out := filepath.Join(copied, "conformance", "cases")
			command := exec.Command(python, tool, "plant", "--kind", kind, "--cases", cases, "--out", out)
			command.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1")
			printed, err := command.Output()
			if err != nil {
				t.Fatalf("the hub's plant of %s: %v", kind, err)
			}
			notes := strings.Split(strings.TrimSpace(string(printed)), "\n")
			if len(notes) < 4 {
				t.Fatalf("the hub planted %d of %s: %q", len(notes), kind, notes)
			}
			res, err := judgeHub(copied)
			if err != nil {
				t.Fatal(err)
			}
			reported := strings.Join(slices.Concat(res.failures, res.faults, countsFault(res)), "\n")
			for _, note := range notes {
				// A note names a case, a file or the README, and what was planted.
				name, _, _ := strings.Cut(note, ":")
				id := strings.TrimSuffix(name, ".json")
				found := strings.Contains(reported, name) || strings.Contains(reported, id+".")
				if name == "README.md" || strings.Contains(note, "options of a length beside a value") {
					// A README's row dropped, or options put beside a value, change what the cases
					// mark.
					found = found || slices.ContainsFunc(countsFault(res), func(p string) bool {
						return strings.HasPrefix(p, "the cases a capability marks")
					})
				}
				if !found {
					t.Errorf("%s: the reader passed it; it reports %s", note, reported)
				}
			}
		})
	}
}
