package hubsuite_test

// One of the shared files of the reader (reader_test.go names them): the reader's own tests, over
// the made-up library of madeup_test.go, its hub, written here to a directory of the test's, and
// its adapter. Each test plants a fault in the library, the suite or the adapter, and holds that
// the reader fails it by the hold it names; a mutant of the hold then fails the test.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// ── the made-up hub ─────────────────────────────────────────────────────────────────────────

const madePin = "1111111111111111111111111111111111111111"

type madeFamily struct {
	name  string
	cases []map[string]any
}

func n(v int64) int64 { return v }

var madeCases = []madeFamily{
	{"count-reads", []map[string]any{
		{"id": "count-reads.a.1", "format": "count", "input": "12", "accepted": map[string]any{"n": n(12)}, "written": "12"},
		{"id": "count-reads.a.2", "format": "count", "input": "0", "accepted": map[string]any{"n": n(0)}, "written": "0"},
		{"id": "count-reads.r.1", "format": "count", "input": "1x", "refused": map[string]any{"reason": "CHARACTER", "index": n(1)}},
		{"id": "count-reads.r.2", "format": "count", "input": "", "refused": map[string]any{"reason": "EMPTY", "index": n(0)}},
		{"id": "count-reads.r.3", "format": "count", "input": "+1", "refused": map[string]any{"reason": "CHARACTER", "index": n(0)}},
		{"id": "count-reads.r.4", "format": "count", "input": "4\u00e9", "refused": map[string]any{"reason": "CHARACTER", "index": n(1)}},
		{"id": "count-reads.r.5", "format": "count", "input": "2\U0001f600x", "refused": map[string]any{"reason": "CHARACTER", "index": n(1)}},
		{"id": "count-reads.r.6", "format": "count", "input": "12\u00e9", "refused": map[string]any{"reason": "CHARACTER", "index": n(2)}},
		{"id": "count-reads.lone.1", "format": "count", "input": Lone{55, 0xD800, 56}, "refused": map[string]any{"reason": "CHARACTER", "index": n(1)}},
		{"id": "count-reads.octets.1", "format": "count", "octets": "31ff32", "refused": map[string]any{"reason": "CHARACTER", "index": n(1)}},
		{"id": "count-reads.octets.2", "format": "count", "octets": "c3", "refused": map[string]any{"reason": "CHARACTER", "index": n(0)}},
		{"id": "count-reads.limit.1", "format": "count", "input": "2147483648", "options": map[string]any{"max_length": n(10)}, "refused": map[string]any{"reason": "RANGE", "index": n(0)}},
		{"id": "count-reads.differs.1", "format": "count", "input": "007", "refused": map[string]any{"reason": "CHARACTER", "index": n(1)}},
	}},
	{"count-options", []map[string]any{
		{"id": "count-options.plus.1", "format": "count", "input": "+7", "options": map[string]any{"allow_plus": true}, "accepted": map[string]any{"n": n(7)}, "written": "7"},
		{"id": "count-options.long.1", "format": "count", "input": "123456789", "refused": map[string]any{"constraint": "max_length", "count": n(9)}},
		{"id": "count-options.long.2", "format": "count", "input": "12345", "options": map[string]any{"max_length": n(4)}, "refused": map[string]any{"constraint": "max_length", "count": n(5)}},
		{"id": "count-options.short.1", "format": "count", "input": "12", "options": map[string]any{"min_length": n(3)}, "refused": map[string]any{"constraint": "min_length", "count": n(2)}},
		{"id": "count-options.max.1", "format": "count", "input": "42", "options": map[string]any{"max": n(41)}, "refused": map[string]any{"constraint": "max"}},
		{"id": "count-options.max.2", "format": "count", "input": "41", "options": map[string]any{"max": n(41)}, "accepted": map[string]any{"n": n(41)}, "written": "41"},
		{"id": "count-options.digits.1", "format": "count", "input": "123", "options": map[string]any{"max_digits": n(2)}, "refused": map[string]any{"reason": "CHARACTER", "index": n(2)}},
		{"id": "count-options.long.3", "format": "count", "input": "123456789", "options": map[string]any{"max_length": n(9)}, "accepted": map[string]any{"n": n(123456789)}, "written": "123456789"},
		{"id": "count-options.again.1", "format": "count", "input": "+42", "options": map[string]any{"allow_plus": true, "min_length": n(3), "max": n(41)}, "refused": map[string]any{"constraint": "max"}},
		{"id": "count-options.bad.1", "format": "count", "options": map[string]any{"max_length": n(65)}, "refused": map[string]any{"options": true}},
		{"id": "count-options.bad.2", "format": "count", "options": map[string]any{"min_length": n(5), "max_length": n(4)}, "refused": map[string]any{"options": true}},
		{"id": "count-options.spelt.1", "format": "count", "input": "+1234", "options": map[string]any{"allow_plus": true, "max_length": n(5), "min_length": n(5)}, "accepted": map[string]any{"n": n(1234)}, "written": "1234"},
		{"id": "count-options.spelt.2", "format": "count", "input": "+12345678", "options": map[string]any{"allow_plus": true, "max_length": n(9)}, "accepted": map[string]any{"n": n(12345678)}, "written": "12345678"},
	}},
	{"count-writes", []map[string]any{
		{"id": "count-writes.w.1", "format": "count", "value": map[string]any{"n": n(5)}, "written": "5"},
		{"id": "count-writes.w.2", "format": "count", "value": map[string]any{"n": n(-1)}, "refused": map[string]any{"reason": "NEGATIVE"}},
		{"id": "count-writes.w.3", "format": "count", "value": map[string]any{"n": n(123456789)}, "refused": map[string]any{"constraint": "max_length", "count": n(9)}},
		{"id": "count-writes.w.4", "format": "count", "value": map[string]any{"n": n(50)}, "options": map[string]any{"max": n(49)}, "refused": map[string]any{"constraint": "max"}},
		{"id": "count-writes.w.5", "format": "count", "value": map[string]any{"n": n(123)}, "options": map[string]any{"max_digits": n(2)}, "refused": map[string]any{"reason": "CHARACTER"}},
		{"id": "count-writes.w.6", "format": "count", "value": map[string]any{"n": n(2147483648)}, "refused": map[string]any{"reason": "RANGE"}},
	}},
	{"code-points", []map[string]any{
		{"id": "code-points.a.1", "format": "code-points", "input": "", "accepted": n(0)},
		{"id": "code-points.a.2", "format": "code-points", "input": "a\u00e9\U0001f600", "accepted": n(3)},
		{"id": "code-points.octets.1", "format": "code-points", "octets": "31ff32", "accepted": n(3)},
		{"id": "code-points.more.1", "format": "code-points-more-than", "input": "abc", "options": map[string]any{"max": n(2)}, "accepted": true},
		{"id": "code-points.more.2", "format": "code-points-more-than", "input": "abc", "options": map[string]any{"max": n(3)}, "accepted": false},
		{"id": "code-points.more.3", "format": "code-points-more-than", "octets": "c3", "options": map[string]any{"max": n(0)}, "accepted": true},
	}},
	{"words", []map[string]any{
		{"id": "words.a.1", "format": "word", "input": "abc", "accepted": map[string]any{"word": "abc"}, "written": "abc"},
		{"id": "words.r.1", "format": "word", "input": "abC", "refused": map[string]any{"reason": "CHARACTER", "index": n(2)}},
		{"id": "words.r.2", "format": "word", "input": "", "refused": map[string]any{"reason": "EMPTY", "index": n(0)}},
		{"id": "words.r.3", "format": "word", "input": "secret\u00e9", "refused": map[string]any{"reason": "CHARACTER", "index": n(6)}},
		{"id": "words.v.1", "format": "word", "value": map[string]any{"word": "hello"}, "written": "hello"},
		{"id": "words.v.2", "format": "word", "value": map[string]any{"word": "Hidden"}, "refused": map[string]any{"reason": "CHARACTER"}},
	}},
	// The family sorts first, so that the hub's tool plants the reason of a value written on its
	// case of a lone surrogate, which the port skips by two declarations.
	{"choice-pairs", []map[string]any{
		{"id": "choice-pairs.a.1", "format": "pair", "input": "key=val", "accepted": map[string]any{"key": "key", "value": "val"}, "written": "key=val"},
		{"id": "choice-pairs.r.1", "format": "pair", "input": "keyval", "refused": map[string]any{"reason": "SEPARATOR", "index": n(6)}},
		{"id": "choice-pairs.r.2", "format": "pair", "input": "key=vAl", "refused": map[string]any{"reason": "WORD", "index": n(4)}},
		{"id": "choice-pairs.v.1", "format": "pair", "value": map[string]any{"key": "abc", "value": "def"}, "written": "abc=def"},
		{"id": "choice-pairs.v.3", "format": "pair", "value": map[string]any{"key": Lone{0x61, 0x62, 0xD800}, "value": "def"}, "refused": map[string]any{"reason": "SURROGATE"}},
		{"id": "choice-pairs.v.2", "format": "pair", "value": map[string]any{"key": "abcdef", "value": "Cde"}, "refused": map[string]any{"reason": "WORD"}},
	}},
	{"word-texts", []map[string]any{
		{"id": "word-texts.a.1", "format": "word-text", "input": "abc", "accepted": "abc"},
		{"id": "word-texts.r.1", "format": "word-text", "input": "abC", "refused": map[string]any{"reason": "CHARACTER", "index": n(2)}},
		{"id": "word-texts.r.2", "format": "word-text", "input": "", "refused": map[string]any{"reason": "EMPTY", "index": n(0)}},
	}},
	{"digit-names", []map[string]any{
		{"id": "digit-names.n.1", "format": "digit-name", "options": map[string]any{"digit": n(3)}, "input": "", "accepted": "three"},
		{"id": "digit-names.n.2", "format": "digit-name", "options": map[string]any{"digit": n(10)}, "input": "", "refused": map[string]any{"reason": "RANGE"}},
	}},
}

// madeCaps is each capability's figure, counted from the cases as the README states it.
func madeCaps(families []madeFamily) [][2]any {
	count := func(of func(c map[string]any) bool) int {
		total := 0
		for _, f := range families {
			for _, c := range f.cases {
				if of(c) {
					total++
				}
			}
		}
		return total
	}
	refusedFor := func(c map[string]any, reason string) bool {
		r, _ := c["refused"].(map[string]any)
		_, isValue := c["value"]
		return isValue && r["reason"] == reason
	}
	return [][2]any{
		{"octets", count(func(c map[string]any) bool { _, ok := c["octets"]; return ok })},
		{"lone_surrogates", count(func(c map[string]any) bool { _, ok := c["input"].(Lone); return ok || holdsLone(c["value"]) })},
		{"NEGATIVE", count(func(c map[string]any) bool { return refusedFor(c, "NEGATIVE") })},
		{"RANGE", count(func(c map[string]any) bool { return refusedFor(c, "RANGE") })},
		{"SURROGATE", count(func(c map[string]any) bool { return refusedFor(c, "SURROGATE") })},
		{"write_options", count(func(c map[string]any) bool {
			_, v := c["value"]
			o, _ := c["options"].(map[string]any)
			_, plus := o["allow_plus"]
			return v && len(o) > 0 && !(plus && len(o) == 1)
		})},
		{"write_reasons", count(func(c map[string]any) bool { _, v := c["value"]; _, r := c["refused"]; return v && r })},
		{"count", count(func(c map[string]any) bool { r, _ := c["refused"].(map[string]any); _, ok := r["count"]; return ok })},
		{"code_points", count(func(c map[string]any) bool { return strings.HasPrefix(c["format"].(string), "code-points") })},
	}
}

func madeReadme(families []madeFamily) string {
	var caps, rows []string
	for _, c := range madeCaps(families) {
		caps = append(caps, fmt.Sprintf("| `%s` | %d | made up |", c[0], c[1]))
	}
	total := 0
	for _, f := range families {
		rows = append(rows, fmt.Sprintf("| [`%s`](%s.json) | %d | made up |", f.name, f.name, len(f.cases)))
		total += len(f.cases)
	}
	return `# The made-up suite

The cases are written to version 3 of the case format.

` + beginMarker + `
The contract, which this made-up hub does not restate.
` + endMarker + `

## The formats

| Format | Reads | ` + "`accepted`" + ` holds |
|---|---|---|
| ` + "`count`" + ` | ASCII digits | ` + "`n`" + ` |
| ` + "`word`" + ` | ASCII lower-case letters | ` + "`word`" + ` |
| ` + "`code-points`" + ` | a text, and octets | an integer |
| ` + "`code-points-more-than`" + ` | a text, and octets | ` + "`true` or `false`" + ` |
| ` + "`digit-name`" + ` | no text | the name |
| ` + "`pair`" + ` | two words and ` + "`=`" + ` | ` + "`key` and `value`" + ` |
| ` + "`word-text`" + ` | ASCII lower-case letters | the text |

## The writer's reasons

| Reason | Of | What is wrong |
|---|---|---|
| ` + "`NEGATIVE`" + ` | ` + "`count`" + ` | a count below zero |
| ` + "`RANGE`" + ` | ` + "`count`" + ` | a count past 2^31 - 1 |
| ` + "`SURROGATE`" + ` | ` + "`pair`" + ` | a word of a lone surrogate |

## The writer's options

| Option | Of |
|---|---|
| ` + "`allow_plus`" + ` | ` + "`count`" + ` |

## The bounds of a run of digits

| Option | Of | Reason |
|---|---|---|
| ` + "`max_digits`" + ` | ` + "`count`" + ` | ` + "`CHARACTER`" + ` |

## The reasons

| Reason | Format | ` + "`index`" + ` |
|---|---|---|
| ` + "`CHARACTER`" + ` | ` + "`count`, `word`, `word-text`" + ` | that character |
| ` + "`EMPTY`" + ` | ` + "`count`, `word`, `word-text`" + ` | the text's length |
| ` + "`RANGE`" + ` | ` + "`count`, `digit-name`" + ` | the first digit, or none |
| ` + "`SEPARATOR`" + ` | ` + "`pair`" + ` | the text's length |
| ` + "`WORD`" + ` | ` + "`pair`" + ` | the word's start |

## The options

| Option | Of | Admits |
|---|---|---|
| ` + "`min_length`, `max_length`" + ` | ` + "`count`" + ` | a length |
| ` + "`max_digits`" + ` | ` + "`count`" + ` | digits |
| ` + "`max`" + ` | ` + "`count`, `code-points-more-than`" + ` | a count |
| ` + "`allow_plus`" + ` | ` + "`count`" + ` | a ` + "`+`" + ` |
| ` + "`digit`" + ` | ` + "`digit-name`" + ` | a digit |

## The length of a text

| Option | Admits | Where a case does not set it |
|---|---|---|
| ` + "`min_length`" + ` | a text of at least this length, 0 or more | any length |
| ` + "`max_length`" + ` | a text of at most this length, 1 to 64 | 8 |

## The names of digits

A case of ` + "`digit-name`" + ` asks the name of the digit its option ` + "`digit`" + ` sets.

## The capabilities

` + "`code_points`" + ` is the hub's own: a case of a format of code points marks it.

| Capability | Cases | A port lacks it where |
|---|---:|---|
` + strings.Join(caps, "\n") + `

## The families

| Family | Cases | What it aims at |
|---|---:|---|
` + strings.Join(rows, "\n") + `
| Total | ` + strconv.Itoa(total) + ` | |

## The limits

| Refusal | Reads | What it holds | Bound |
|---|---|---|---|
| ` + "`RANGE`" + ` | ` + "`count`" + ` | a count | 2^31 - 1 |

| ` + "`max_length`" + ` of | Default | Ceiling |
|---|---:|---:|
| ` + "`count`" + ` | 8 | 64 |
`
}

// writeMadeHub is the made-up hub, its README and its files, as a fetch leaves one under root.
func writeMadeHub(t testing.TB, root string, families []madeFamily, pin string) string {
	t.Helper()
	dir := filepath.Join(root, "conformance", "cases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", madeReadme(families))
	for _, f := range families {
		var nodes []node
		for _, c := range f.cases {
			nodes = append(nodes, nodeOf(c))
		}
		write(f.name+".json", fileText(f.name, "The made-up "+f.name+".", nodes))
	}
	if err := os.WriteFile(filepath.Join(root, "PIN"), []byte(pin+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// ── the made-up adapter ─────────────────────────────────────────────────────────────────────

func madeIsInt(v any) bool  { _, ok := v.(int64); return ok }
func madeIsBool(v any) bool { _, ok := v.(bool); return ok }
func madeIsText(v any) bool { _, ok := v.(string); return ok }

func madeIsCount(v any) bool {
	m, ok := v.(map[string]any)
	return ok && len(m) == 1 && madeIsInt(m["n"])
}

type madeAnswered struct{}

func madeValueFunction(calls *Calls) []any {
	return []any{func(n int64) any { calls.Of = append(calls.Of, []any{n}); return madeAnswered{} }}
}

func madeThrough(v any, calls *Calls) (any, error) {
	if _, ok := v.(madeAnswered); !ok || len(calls.Of) != 1 {
		return nil, fmt.Errorf("the value function was called %d times", len(calls.Of))
	}
	return map[string]any{"n": calls.Of[0][0]}, nil
}

func madeString(v any, _ *Calls) (any, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	return nil, fmt.Errorf("a %T", v)
}

func madeCountFields(v any) (any, error) {
	c, ok := v.(Count)
	if !ok {
		return nil, fmt.Errorf("a %T, not a Count", v)
	}
	return map[string]any{"n": c.N}, nil
}

func madeCountOptions(options map[string]any, callers *Callers) (any, error) {
	o := CountOptions{AllowPlus: options["allow_plus"] == true}
	for name, into := range map[string]**int64{"min_length": &o.MinLength, "max_length": &o.MaxLength,
		"max_digits": &o.MaxDigits, "max": &o.Max} {
		if v, ok := options[name].(int64); ok {
			*into = &v
		}
	}
	if callers != nil {
		o.ReadRefusal, _ = callers.Read.(CountReadRefusal)
		o.WriteRefusal, _ = callers.Write.(CountWriteRefusal)
	}
	return o, nil
}

func madeHanded(method string, h map[string]any) PortRefusal {
	p := PortRefusal{Index: -1, Count: -1}
	index, _ := h["index"].(int)
	bound, _ := h["bound"].(int64)
	switch method {
	case "Syntax":
		p.Kind, p.Name, p.Index = KindSyntax, fmt.Sprint(h["reason"]), index
	case "Length":
		count, _ := h["count"].(int64)
		p.Kind, p.Name, p.Count, p.Bound = KindConstraint, fmt.Sprint(h["constraint"]), count, bound
	case "Bound":
		p.Kind, p.Name, p.Bound = KindConstraint, fmt.Sprint(h["constraint"]), bound
	case "Limit":
		p.Kind, p.Name, p.Index, p.Bound = KindLimit, fmt.Sprint(h["limit"]), index, bound
	case "Unwritable":
		p.Kind, p.Name = KindUnwritable, fmt.Sprint(h["reason"])
	}
	return p
}

func madeRefusal(err error) (PortRefusal, bool) {
	switch e := err.(type) {
	case *CountSyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: string(e.Reason), Index: e.Index, Count: -1}, true
	case *OtherSyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: string(e.Reason), Index: e.Index, Count: -1}, true
	case *CountConstraintError:
		p := PortRefusal{Kind: KindConstraint, Name: string(e.Constraint), Index: -1, Count: e.Count}
		if e.Bound != -1 {
			p.Bound = e.Bound
		}
		return p, true
	case *CountLimitError:
		return PortRefusal{Kind: KindLimit, Name: string(e.Limit), Index: e.Index, Count: -1, Bound: e.Bound}, true
	case *CountTextError:
		return PortRefusal{Kind: KindUnwritable, Name: string(e.Reason), Index: -1, Count: -1}, true
	case *WordSyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: string(e.Reason), Index: e.Index, Count: -1}, true
	case *PairSyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: string(e.Reason), Index: e.Index, Count: -1}, true
	case *strconv.NumError:
		index, _ := strconv.Atoi(e.Num)
		return PortRefusal{Kind: KindSyntax, Name: e.Func, Index: index, Count: -1}, true
	}
	return PortRefusal{}, false
}

type madeCallerRead struct{ c *Caller }

func (r madeCallerRead) Syntax(text string, from, to int, f *CountFormat, reason CountReason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r madeCallerRead) Length(text string, from, to int, f *CountFormat, constraint CountConstraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

func (r madeCallerRead) Bound(text string, from, to int, f *CountFormat, constraint CountConstraint, bound int64) error {
	return r.c.Call("Bound", text, from, to, f, constraint, bound)
}

func (r madeCallerRead) Limit(text string, from, to int, f *CountFormat, limit CountLimit, bound int64, index int) error {
	return r.c.Call("Limit", text, from, to, f, limit, bound, index)
}

type madeCallerWrite struct{ c *Caller }

func (w madeCallerWrite) Syntax(text string, f *CountFormat, reason CountReason, index int) error {
	return w.c.Call("Syntax", text, f, reason, index)
}

func (w madeCallerWrite) Length(f *CountFormat, constraint CountConstraint, count, bound int64) error {
	return w.c.Call("Length", f, constraint, count, bound)
}

func (w madeCallerWrite) Bound(text string, f *CountFormat, constraint CountConstraint, bound int64) error {
	return w.c.Call("Bound", text, f, constraint, bound)
}

func (w madeCallerWrite) Unwritable(f *CountFormat, reason CountTextReason) error {
	return w.c.Call("Unwritable", f, reason)
}

func (w madeCallerWrite) Limit(text string, f *CountFormat, limit CountLimit, bound int64, index int) error {
	return w.c.Call("Limit", text, f, limit, bound, index)
}

var madeAround = struct {
	strings   [2]string
	octets    [2][]byte
	continues [2]string
}{[2]string{"\U0001F40D\xff", "\xfe\U0001F980"}, [2][]byte{[]byte("\xc2\xa7\xff"), []byte("\xfe\xe2\x80\xa0")}, [2]string{"1", "0"}}

func madeCountFormat() *FormatAdapter {
	return &FormatAdapter{
		Listing: Listing{
			Options: map[string]Shape{"min_length": madeIsInt, "max_length": madeIsInt, "max_digits": madeIsInt,
				"max": madeIsInt, "allow_plus": madeIsBool},
			Reasons:         map[string]bool{"CHARACTER": true, "EMPTY": true, "RANGE": true},
			Constraints:     []string{"min_length", "max_length", "max"},
			Value:           madeIsCount,
			Defaults:        []string{"max_length"},
			Writes:          true,
			WritesValue:     true,
			TextConstraints: []string{"min_length", "max_length"},
			WriterReasons:   []string{"NEGATIVE", "RANGE"},
			WriterOptions:   []string{"allow_plus"},
			Limits:          []string{"RANGE"},
			DigitBounds:     map[string]string{"max_digits": "CHARACTER"},
		},
		Factory:      NewCountFormat,
		Options:      madeCountOptions,
		StandardName: "StandardCount",
		Standard:     StandardCount,
		Reads: []Read{
			{Name: "Parse", Kind: Raising},
			{Name: "TryParse", Kind: Quiet},
			{Name: "Valid", Kind: Whether},
			{Name: "ParseString", Kind: Raising, Answer: madeString, Expected: func(_ any, text string) any { return text }},
			{Name: "ParseCountValue", Func: [3]any{ParseCountValue[any], ParseCountValueRange[any], ParseCountValueBytes[any]},
				Kind: Raising, Extra: madeValueFunction, Answer: madeThrough},
		},
		Writes: []Write{
			{"Append", func(_, held any) ([]any, bool) { return []any{held}, true }, "Writable", nil},
			{"AppendInt", func(fields, _ any) ([]any, bool) { return []any{fields.(map[string]any)["n"]}, true }, "WritableInt", nil},
			{Name: "CountOctets", Func: CountOctets, Args: func(fields, _ any) ([]any, bool) { return []any{fields.(map[string]any)["n"]}, true }},
		},
		WriteText: &WriteText{"AppendString", "WritableString"},
		Refusals:  [2]reflect.Type{reflect.TypeFor[CountReadRefusal](), reflect.TypeFor[CountWriteRefusal]()},
		Callers:   func(r, w *Caller) (any, any) { return madeCallerRead{r}, madeCallerWrite{w} },
		Handed:    madeHanded,
		RefusalTypes: map[Kind]reflect.Type{
			KindSyntax:     reflect.TypeFor[*CountSyntaxError](),
			KindConstraint: reflect.TypeFor[*CountConstraintError](),
			KindLimit:      reflect.TypeFor[*CountLimitError](),
			KindUnwritable: reflect.TypeFor[*CountTextError](),
		},
		OptionsRefusal: reflect.TypeOf(errors.New("")),
		Value:          func(fields any) (any, error) { return Count{fields.(map[string]any)["n"].(int64)}, nil },
		Fields:         madeCountFields,
		Around:         madeAround.strings,
		AroundOctets:   madeAround.octets,
		Continues:      madeAround.continues,
		DigitRun: func(option, text string, _ map[string]any) (int64, bool) {
			return int64(len(text)), option == "max_digits"
		},
		Spelling: func(_ *Case, fields any) (string, bool) {
			v := fields.(map[string]any)["n"].(int64)
			return strconv.FormatInt(v, 10), v >= 0
		},
		ValueTexts: func(*Case, any) []string { return nil },
	}
}

func madeWordFormat() *FormatAdapter {
	isWord := func(v any) bool {
		m, ok := v.(map[string]any)
		return ok && len(m) == 1 && madeIsText(m["word"])
	}
	return &FormatAdapter{
		Listing:      Listing{Options: map[string]Shape{}, Reasons: map[string]bool{"CHARACTER": true, "EMPTY": true}, Value: isWord, Writes: true, WritesValue: true},
		Factory:      NewWordFormat,
		Options:      func(map[string]any, *Callers) (any, error) { return WordOptions{}, nil },
		StandardName: "StandardWord",
		Standard:     StandardWord,
		Reads: []Read{{Name: "Parse", Kind: Raising}, {Name: "Valid", Kind: Whether},
			{Name: "TryParse", Kind: Quiet, Forms: []Form{FormString, FormRange}}},
		Writes:         []Write{{"Append", func(_, held any) ([]any, bool) { return []any{held}, true }, "Writable", nil}},
		RefusalTypes:   map[Kind]reflect.Type{KindSyntax: reflect.TypeFor[*WordSyntaxError]()},
		OptionsRefusal: reflect.TypeOf(errors.New("")),
		Value:          func(fields any) (any, error) { return fields.(map[string]any)["word"], nil },
		Fields: func(v any) (any, error) {
			if s, ok := v.(string); ok {
				return map[string]any{"word": s}, nil
			}
			return nil, fmt.Errorf("a %T, not a string", v)
		},
		Around:       madeAround.strings,
		AroundOctets: madeAround.octets,
		Continues:    [2]string{"a", "c"},
		HiddenParts:  madeFirstTwo,
	}
}

// madeFirstTwo is the first two code points of a case's input.
func madeFirstTwo(c *Case) []string { return []string{string(c.Input[:min(2, len(c.Input))])} }

// madeWordTextFormat is the format word whose value is its text as given, written by the write of
// the text alone.
func madeWordTextFormat() *FormatAdapter {
	fa := madeWordFormat()
	fa.Listing = Listing{Options: map[string]Shape{}, Reasons: map[string]bool{"CHARACTER": true, "EMPTY": true},
		Value: madeIsText, Writes: true, WritesByText: true}
	fa.Value, fa.Fields = nil, nil
	return fa
}

func madePairFormat() *FormatAdapter {
	isWord := func(v any) bool {
		_, lone := v.(Lone)
		return madeIsText(v) || lone
	}
	return &FormatAdapter{
		Listing: Listing{Options: map[string]Shape{}, Reasons: map[string]bool{"SEPARATOR": true, "WORD": true},
			Value: func(v any) bool {
				m, ok := v.(map[string]any)
				return ok && len(m) == 2 && isWord(m["key"]) && isWord(m["value"])
			}, Writes: true, WritesValue: true, WriterReasons: []string{"SURROGATE"}},
		Reads: []Read{{Name: "ParsePair", Func: [3]any{ParsePair}, Kind: Raising}},
		Writes: []Write{
			{Name: "PairText", Func: PairText, Args: func(fields, _ any) ([]any, bool) {
				m := fields.(map[string]any)
				key, isKey := m["key"].(string)
				value, isValue := m["value"].(string)
				return []any{key, value}, isKey && isValue
			}},
			{Name: "Text", Func: Pair.Text, Args: func(_, held any) ([]any, bool) { return []any{held}, true }},
		},
		RefusalTypes: map[Kind]reflect.Type{KindSyntax: reflect.TypeFor[*PairSyntaxError]()},
		Value: func(fields any) (any, error) {
			m := fields.(map[string]any)
			key, isKey := m["key"].(string)
			value, isValue := m["value"].(string)
			if !isKey || !isValue {
				return nil, errors.New("a word of a lone surrogate")
			}
			return Pair{key, value}, nil
		},
		Fields: func(v any) (any, error) {
			p, ok := v.(Pair)
			if !ok {
				return nil, fmt.Errorf("a %T, not a Pair", v)
			}
			return map[string]any{"key": p.Key, "value": p.Value}, nil
		},
		Around:       madeAround.strings,
		AroundOctets: madeAround.octets,
		Continues:    [2]string{"a", "z"},
	}
}

func madeFunctionFormat(read Read, options map[string]Shape, value Shape) *FormatAdapter {
	return &FormatAdapter{
		Listing:      Listing{Options: options, Reasons: map[string]bool{}, Value: value},
		Reads:        []Read{read},
		Around:       madeAround.strings,
		AroundOctets: madeAround.octets,
		Continues:    madeAround.continues,
	}
}

func madeDigitName(c *Case, ask *Asker) []string {
	got, err := ask.Call(DigitName, c.Options["digit"])
	if err != nil {
		return []string{"DigitName: " + err.Error()}
	}
	name, named := got[0].(string), got[1].(bool)
	switch {
	case c.Refused != nil && named:
		return []string{fmt.Sprintf("DigitName answered %q, expected none", name)}
	case c.Refused == nil && (!named || name != c.Accepted):
		return []string{fmt.Sprintf("DigitName answered %q, expected %v", name, c.Accepted)}
	}
	return nil
}

func madeAdapter() *Adapter {
	return &Adapter{
		Hub: "ltr8-made-up", Pin: madePin, Source: "madeup_test.go",
		Formats: map[string]*FormatAdapter{
			"count":     madeCountFormat(),
			"word":      madeWordFormat(),
			"word-text": madeWordTextFormat(),
			"pair":      madePairFormat(),
			"code-points": madeFunctionFormat(Read{Name: "CodePoints", Func: [3]any{CodePoints, nil, CodePointsBytes},
				BytesAlone: true, Kind: Plain, Answer: func(v any, _ *Calls) (any, error) { return v, nil }},
				map[string]Shape{}, madeIsInt),
			"code-points-more-than": madeFunctionFormat(Read{Name: "CodePointsMoreThan",
				Func: [3]any{CodePointsMoreThan, nil, CodePointsMoreThanBytes}, BytesAlone: true, Kind: Plain,
				Options: func(o map[string]any) []any { return []any{o["max"]} },
				Answer:  func(v any, _ *Calls) (any, error) { return v, nil }},
				map[string]Shape{"max": madeIsInt}, madeIsBool),
			"digit-name": {
				Listing:      Listing{Options: map[string]Shape{"digit": madeIsInt}, Reasons: map[string]bool{"RANGE": false}, Value: madeIsText, NoText: true},
				More:         madeDigitName,
				MoreRequired: func(*Case) []string { return []string{"DigitName"} },
			},
		},
		Counts:   madeCounts,
		SetAside: map[string]string{},
		Refusal:  madeRefusal,
		Declared: map[string]string{capLone: "a Go string is of bytes, and holds no lone surrogate",
			"SURROGATE": "a Go string holds no lone surrogate, which a word of the reason holds"},
		Wraps: map[reflect.Type][]reflect.Type{reflect.TypeFor[*PairSyntaxError](): {reflect.TypeFor[*WordSyntaxError]()}},
		Own: map[string]func(*Case) bool{
			"code_points": func(c *Case) bool { return strings.HasPrefix(c.Format, "code-points") },
		},
		Differences: map[string]Difference{
			"count-reads.differs.1": {Why: "the made-up library reads a leading zero",
				Gives: map[string]any{"accepted": map[string]any{"n": int64(7)}, "written": "7"}},
		},
		Sections: map[string]Section{
			"The names of digits": {Asks: map[string]int{"DigitName": 2}},
		},
	}
}

var madeCounts = Counts{Run: 53, Skipped: map[string]int{capLone: 2, "SURROGATE": 1}, Asked: map[string]int{
	"Append(into a full slice)":                               64,
	"Append(into a full slice) again":                         6,
	"Append(into room)":                                       64,
	"Append(into room) again":                                 6,
	"AppendInt(into a full slice)":                            52,
	"AppendInt(into a full slice) again":                      6,
	"AppendInt(into room)":                                    52,
	"AppendInt(into room) again":                              6,
	"AppendString(into a full slice)":                         77,
	"AppendString(into room)":                                 77,
	"CodePoints(a string)":                                    3,
	"CodePointsBytes(whole)":                                  3,
	"CodePointsMoreThan(a string)":                            3,
	"CodePointsMoreThanBytes(whole)":                          3,
	"DigitName":                                               2,
	"NewCountFormat":                                          2,
	"NewCountFormat with the reader's refusals":               2,
	"Parse(a string)":                                         99,
	"ParseBytes(among octets of no UTF-8)":                    99,
	"ParseBytes(among what it reads)":                         99,
	"ParseBytes(cut at its end)":                              99,
	"ParseBytes(whole)":                                       99,
	"ParseBytes(with room past it)":                           99,
	"ParseCountValue(a string)":                               85,
	"ParseCountValueBytes(among octets of no UTF-8)":          85,
	"ParseCountValueBytes(among what it reads)":               85,
	"ParseCountValueBytes(cut at its end)":                    85,
	"ParseCountValueBytes(whole)":                             85,
	"ParseCountValueBytes(with room past it)":                 85,
	"ParseCountValueRange(among no UTF-8)":                    85,
	"ParseCountValueRange(among what it reads)":               85,
	"ParseRange(among no UTF-8)":                              99,
	"ParseRange(among what it reads)":                         99,
	"ParseString(a string)":                                   85,
	"ParseStringBytes(among octets of no UTF-8)":              85,
	"ParseStringBytes(among what it reads)":                   85,
	"ParseStringBytes(cut at its end)":                        85,
	"ParseStringBytes(whole)":                                 85,
	"ParseStringBytes(with room past it)":                     85,
	"ParseStringRange(among no UTF-8)":                        85,
	"ParseStringRange(among what it reads)":                   85,
	"TryParse(a string)":                                      99,
	"TryParseBytes(among octets of no UTF-8)":                 85,
	"TryParseBytes(among what it reads)":                      85,
	"TryParseBytes(cut at its end)":                           85,
	"TryParseBytes(whole)":                                    85,
	"TryParseBytes(with room past it)":                        85,
	"TryParseRange(among no UTF-8)":                           99,
	"TryParseRange(among what it reads)":                      99,
	"Valid(a string)":                                         99,
	"ValidBytes(among octets of no UTF-8)":                    99,
	"ValidBytes(among what it reads)":                         99,
	"ValidBytes(cut at its end)":                              99,
	"ValidBytes(whole)":                                       99,
	"ValidBytes(with room past it)":                           99,
	"ValidRange(among no UTF-8)":                              99,
	"ValidRange(among what it reads)":                         99,
	"Writable":                                                64,
	"Writable again":                                          6,
	"WritableInt":                                             52,
	"WritableInt again":                                       6,
	"WritableString":                                          77,
	"by NewCountFormat":                                       1145,
	"by NewCountFormat with the reader's refusals":            1145,
	"by StandardCount":                                        602,
	"by the package":                                          21,
	"read again":                                              2,
	"read back":                                               10,
	"by NewWordFormat":                                        151,
	"by StandardWord":                                         151,
	"NewCountFormat with the reader's read refusal alone":     2,
	"NewCountFormat with the reader's write refusal alone":    2,
	"by NewCountFormat with the reader's read refusal alone":  185,
	"by NewCountFormat with the reader's write refusal alone": 960,
	"CountOctets":                                             52,
	"CountOctets again":                                       6,
	"PairText":                                                3,
	"ParsePair(a string)":                                     3,
	"Text":                                                    3,
}}

// madeHub is the made-up hub written under a directory of the test's, opened by the adapter.
func madeHub(t testing.TB, change ...func(a *Adapter)) *Hub {
	t.Helper()
	a := madeAdapter()
	for _, c := range change {
		c(a)
	}
	return openHub(a, writeMadeHub(t, t.TempDir(), madeCases, madePin))
}

// planted is the made-up library with the faults names planted, until the test ends.
func planted(t testing.TB, names ...string) {
	t.Helper()
	for _, name := range names {
		madeBugs[name] = true
	}
	t.Cleanup(func() {
		for _, name := range names {
			delete(madeBugs, name)
		}
		clear(madeHidden)
	})
}

// ── the tests ───────────────────────────────────────────────────────────────────────────────

func TestTheMadeUpSuitePasses(t *testing.T) {
	l := madeHub(t).run(true, true, nil)
	if !l.ok() {
		t.Fatal(l.text())
	}
	t.Log(l.text())
}

// madeFaults is what a run of the made-up suite gives: each case failed, by its first line, and
// each fault.
func madeFaults(l *Line) []string {
	var out []string
	for _, id := range sortedKeys(l.failed) {
		for _, line := range l.failed[id] {
			out = append(out, id+": "+line)
		}
	}
	return append(out, l.faults...)
}

// The faults planted in the made-up library, each with the words of the hold that fails it,
// grouped by the holds of the reader's brief.
var madePlants = []struct{ hold, bug, words string }{
	{"an answer compared", "value", `Parse(a string) read {"n": 13}, expected {"n": 12}`},
	{"an answer compared", "code-points", "CodePoints(a string) read 1, expected 0"},
	{"an answer compared", "more-than", "CodePointsMoreThan(a string) read true, expected false"},
	{"an answer compared", "name", `DigitName answered "threes", expected three`},
	{"an answer compared", "value-fn-twice", "the value function was called 2 times"},
	{"an answer compared", "value-fn-refused", "called the value function of a text it refused"},
	{"a refusal held whole", "index", "the index 2, expected syntax CHARACTER at 1"},
	{"a refusal held whole", "reason", "refused with syntax EMPTY: another kind or name, expected syntax CHARACTER at 1"},
	{"a refusal held whole", "count-wrong", "the count 10, expected constraint max_length at no index of the count 9"},
	{"a refusal held whole", "count-missing", "the count -1, expected constraint max_length"},
	{"a refusal held whole", "bound-missing", "no bound, where the bound is 8"},
	{"a refusal held whole", "limit-bound", "the bound 2147483648, expected limit RANGE at 0"},
	{"a refusal held whole", "subclass", "refused with a *hubsuite_test.OtherSyntaxError, no refusal the adapter states"},
	{"a refusal held whole", "foreign", "refused with a *errors.errorString, no refusal the adapter states"},
	{"a refusal held whole", "options-type", "NewCountFormat refused with a *fmt.wrapError, expected a *errors.errorString"},
	{"a refusal held whole", "write-range-as-limit", "refused with limit RANGE: another kind or name, expected unwritable RANGE"},
	{"nothing of the input", "leak-message", "Parse(a string)'s refusal Error() holds the whole text"},
	{"nothing of the input", "leak-char", "Error() holds a character of the input outside printable ASCII"},
	{"nothing of the input", "message-varies", "refusal message changes with the text where the refusal does not"},
	{"nothing of the input", "leak-gostring", "refusal %#v holds the whole text"},
	{"nothing of the input", "leak-field", "the error.held is the text read itself, the caller's own memory"},
	{"nothing of the input", "leak-copy", "the error.held holds the whole text"},
	{"nothing of the input", "leak-runes", "the error.held holds a run of the input's code points as integers"},
	{"nothing of the input", "leak-interface", "the error.held[1] is the text read itself"},
	{"nothing of the input", "leak-map-key", "the error.held[key] is the text read itself"},
	{"nothing of the input", "leak-deep", "the error.held.in.in.in.in.in is the text read itself"},
	{"nothing of the input", "leak-slice", "ParseBytes(among octets of no UTF-8)'s refusal the error.held is the octets read itself, the caller's own memory"},
	{"nothing of the input", "leak-octets-copy", "ParseBytes(whole)'s refusal the error.held holds octets of the input"},
	{"nothing of the input", "write-leak", "Append(into room)'s refusal Error() holds the text the write would write"},
	{"nothing of the input", "leak-value", "Append(into room)'s refusal Error() holds a string of the value"},
	{"nothing of the input", "write-str-leak", "AppendString(into room)'s refusal Error() holds the whole text"},
	{"a caller's refusal", "caller-ignored", "the library's refusal, and not the reader's caller refusal"},
	{"a caller's refusal", "handed-copy", `the caller refusal was handed another text, "123"`},
	{"a caller's refusal", "handed-range", "the caller refusal was handed another from, 0"},
	{"a caller's refusal", "handed-fmt", "the caller refusal was handed another f, "},
	{"a caller's refusal", "handed-octets-whole", `ParseBytes(among octets of no UTF-8) refused with syntax CHARACTER: the caller refusal was handed another text, "\u00a7\xff123\xfe\u2020"`},
	{"a caller's refusal", "handed-fmt-write", "Append(into room) refused with unwritable NEGATIVE: the caller refusal was handed another f, "},
	{"a caller's refusal", "quiet-calls-refusal", "TryParse(a string) called the caller's refusal read Syntax, and it calls none"},
	{"a spelling out of bounds", "write-no-length", `Append(into room) wrote "1234", expected constraint min_length of the count 4`},
	{"a spelling out of bounds", "read-back", `the text written was read back as {"n": 1235}, and not {"n": 1234}`},
	{"ranges and octets", "ignores-from", "an index at no place: the port's index 0 is outside 5 to 8"},
	{"ranges and octets", "past-end", "the caller refusal was handed another to, 13"},
	{"ranges and octets", "octet-index", "an index at no place: the port's index 3 is outside 5 to 7"},
	{"ranges and octets", "aliases", "ParseStringBytes(whole) answered what changes when the octets read are overwritten"},
	{"ranges and octets", "write-wrong", `Append(into room) wrote "410", expected "41"`},
	{"ranges and octets", "write-drops-dst", "Append(into room) did not keep the octets below dst's length"},
	{"ranges and octets", "write-refused-dst", "AppendString(into room) refused, and answered a slice of length 0 and capacity 98, not dst's 2 and 98"},
	{"ranges and octets", "write-spare", "AppendString(into room) refused, and wrote past dst's length"},
	{"checks agree", "valid-lies", "Valid(a string) answered true, expected false"},
	{"checks agree", "try-answers", "TryParse(a string) refused, and answered hubsuite_test.Count{N:1} beside false, not the zero value"},
	{"checks agree", "writable-lies", "Writable answered true, expected false"},
	{"checks agree", "check-calls-refusal", "WritableInt called the caller's refusal"},
	{"an allowed difference", "no-difference", "count-reads.differs.1: listed as a difference, and the port answers as the hub does"},
	{"a run of three code points", "pair-message-three", "choice-pairs.r.2: the package.ParsePair(a string)'s refusal Error() holds a run of three code points of the whole text"},
	{"a part the adapter names", "word-leak-one", "words.r.1: NewWordFormat.Parse(a string)'s refusal changes with a part of the input the adapter names"},
	{"a bound handed", "count-handed-bound", "count-options.again.1: NewCountFormat with the reader's refusals.Parse(a string) refused with constraint MAX: the caller refusal was handed the bound 42"},
	{"the octets of a value", "pair-write-octets", "choice-pairs.v.2: the package.PairText's refusal the error.held holds octets of the input"},
	{"a write that is a function", "pair-write-wrong", `the package.PairText wrote "abc:def", expected "abc=def"`},
	{"a write that is a function", "pair-method-wrong", `the package.Text wrote "def=abc", expected "abc=def"`},
	{"a write that is a function", "pair-write-beside", `the package.PairText refused, and answered "abcdef=" beside its refusal`},
	{"a write that is a function", "pair-write-leak", "the package.PairText's refusal Error() holds a string of the value"},
	{"a write that is a function", "count-octets-wrong", `NewCountFormat.CountOctets wrote "+5", expected "5"`},
	{"a refusal that wraps", "unwrap-foreign", "the refusal *hubsuite_test.PairSyntaxError holds an error inside it, a *errors.errorString, which the adapter does not state it may"},
	{"a refusal that wraps", "pair-inner-leak", "ParsePair(a string)'s refusal the error.word.held"},
	{"one caller refusal alone", "write-asks-read", "NewCountFormat with the reader's read refusal alone.AppendString(into room) refused with syntax CHARACTER: the reader's caller refusal, and not the library's"},
	{"one caller refusal alone", "read-asks-write", "NewCountFormat with the reader's write refusal alone.Parse(a string) refused with syntax CHARACTER: the reader's caller refusal, and not the library's"},
	{"the forms a read has", "word-try-range", "NewWordFormat.TryParseRange(among no UTF-8) refused, expected accepted"},
	{"a value of its text", "word-append-wrong", `word-texts.a.1: NewWordFormat.Append(into room) wrote "abcs", expected "abc"`},
	{"a value of its text", "word-append-accepts", `word-texts.r.1: NewWordFormat.Append(into room) wrote "abC", expected syntax CHARACTER`},
}

// Each fault planted in the made-up library fails the made-up suite by the hold that names it.
func TestEachFaultOfTheLibraryFailsByItsHold(t *testing.T) {
	root := writeMadeHub(t, t.TempDir(), madeCases, madePin)
	for _, p := range madePlants {
		t.Run(p.bug, func(t *testing.T) {
			planted(t, p.bug)
			l := openHub(madeAdapter(), root).run(true, true, nil)
			faults := madeFaults(l)
			if l.ok() || !slices.ContainsFunc(faults, func(f string) bool { return strings.Contains(f, p.words) }) {
				t.Fatalf("%s: no fault of %q in %d:\n%s", p.hold, p.words, len(faults), strings.Join(faults[:min(len(faults), 6)], "\n"))
			}
		})
	}
}

// The made-up library passes with none planted, and each plant above is of the library's own
// code: a name planted that the library reads not would pass.
func TestEveryPlantIsOfTheLibrary(t *testing.T) {
	source, err := os.ReadFile("madeup_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range madePlants {
		if !strings.Contains(string(source), `madeBug("`+p.bug+`")`) {
			t.Errorf("the library plants no %s", p.bug)
		}
	}
}

// A writer's reason the port gives by a limit is held by the limit's name the adapter states,
// and is a fault where the adapter states none, or the port gives it as the reason.
func TestAWritersReasonGivenAsALimitIsHeldByName(t *testing.T) {
	root := writeMadeHub(t, t.TempDir(), madeCases, madePin)
	limits := func(a *Adapter) { a.Formats["count"].WriterLimits = map[string]string{"RANGE": "RANGE"} }
	a := madeAdapter()
	limits(a)
	if faults := madeFaults(openHub(a, root).run(false, true, nil)); !slices.ContainsFunc(faults, func(f string) bool {
		return strings.Contains(f, "refused with unwritable RANGE: another kind or name, expected limit RANGE")
	}) {
		t.Fatal(faults)
	}
	planted(t, "write-range-as-limit")
	if faults := madeFaults(openHub(a, root).run(false, true, nil)); len(faults) > 0 {
		t.Fatal(faults)
	}
}

// The reader's holds of the entry points, over the made-up suite: each entry planted wrong fails
// its case, each entry left out fails by the shape, and the library's refusal answered by a format
// made with the reader's caller refusals fails each case of the sample.
func TestTheEntriesOfTheMadeUpLibraryAreHeld(t *testing.T) {
	h := madeHub(t)
	if survivors := plantedWrongSurvivors(h); len(survivors) > 0 {
		t.Fatal(survivors)
	}
	if survivors := leftOutSurvivors(h); len(survivors) > 0 {
		t.Fatal(survivors)
	}
	if passed := callerAsLibraryPassed(h); len(passed) > 0 {
		t.Fatal(passed)
	}
	if len(askedFirst(h)) < 40 {
		t.Fatalf("%d entries asked", len(askedFirst(h)))
	}
}

// The made-up adapter's figures are those a count of its case files makes.
func TestTheMadeUpFiguresAreCountedFromTheCases(t *testing.T) {
	if departs := countedDeparts(t, madeHub(t)); len(departs) > 0 {
		t.Fatal(departs)
	}
}

// Each table of the made-up README, planted, is a fault of the hold that reads it; its tables of
// one row are planted by a name renamed.
func TestEachTableOfTheMadeUpReadmeIsHeldBothWays(t *testing.T) {
	h := madeHub(t)
	plants := readmePlants(t, h)
	renamed := 0
	for _, p := range plants {
		if slices.Contains(p.words, plantedName) {
			renamed++
		}
	}
	if len(plants) < 8 || renamed < 2 {
		t.Fatalf("%d plants of the README, %d of a table of one row", len(plants), renamed)
	}
	if departs := readmeDeparts(t, h, plants, madeAdapter); len(departs) > 0 {
		t.Fatal(departs)
	}
}

// The README is read, and not restated: a listing of a reason, an option or a constraint no
// table holds is a fault, and a row the listing does not give is one.
func TestTheListingIsHeldToTheReadmeBothWays(t *testing.T) {
	for what, change := range map[string]func(a *Adapter){
		"OTHER":      func(a *Adapter) { a.Formats["count"].Listing.Reasons["OTHER"] = true },
		"EMPTY":      func(a *Adapter) { delete(a.Formats["count"].Listing.Reasons, "EMPTY") },
		"min_digits": func(a *Adapter) { a.Formats["count"].Listing.Options["min_digits"] = madeIsInt },
		"allow_plus": func(a *Adapter) { a.Formats["count"].Listing.WriterOptions = nil },
		"NEGATIVE":   func(a *Adapter) { a.Formats["count"].Listing.WriterReasons = []string{"RANGE"} },
		"max_digits": func(a *Adapter) { a.Formats["count"].Listing.DigitBounds = nil },
	} {
		faults := madeHub(t, change).faults
		if !slices.ContainsFunc(faults, func(f string) bool { return strings.Contains(f, what) }) {
			t.Errorf("%s: %v", what, faults)
		}
	}
}

// A checkout at another commit than the adapter's, or of none, is a fault, and never a skip.
func TestAMadeUpCheckoutAtAnotherCommitIsAFault(t *testing.T) {
	other := writeMadeHub(t, t.TempDir(), madeCases, strings.Repeat("2", 40))
	if l := openHub(madeAdapter(), other).run(true, true, nil); l.ok() || !slices.ContainsFunc(l.faults, func(f string) bool {
		return strings.Contains(f, "the checkout is at 2222")
	}) {
		t.Fatal(l.text())
	}
	os.Remove(filepath.Join(other, "PIN"))
	if l := openHub(madeAdapter(), other).run(true, true, nil); l.ok() {
		t.Fatal(l.text())
	}
}

// Each difference the adapter states is held both ways: the port's answer as the adapter states
// it passes, the hub's fails, and a difference of a case the port answers as the hub does fails.
func TestAMadeUpDifferenceIsHeldBothWays(t *testing.T) {
	stated := func(a *Adapter) {
		a.Differences["count-reads.r.1"] = Difference{Why: "made up", Gives: map[string]any{"accepted": map[string]any{"n": int64(1)}, "written": "1"}}
	}
	if faults := madeFaults(madeHub(t, stated).run(false, true, nil)); !slices.ContainsFunc(faults, func(f string) bool {
		return strings.HasPrefix(f, "count-reads.r.1: ")
	}) {
		t.Fatal(faults)
	}
	none := func(a *Adapter) { a.Differences = map[string]Difference{} }
	if faults := madeFaults(madeHub(t, none).run(false, true, nil)); !slices.ContainsFunc(faults, func(f string) bool {
		return strings.HasPrefix(f, "count-reads.differs.1: ")
	}) {
		t.Fatal(faults)
	}
}

// Every export of the library is asked or set aside with why, both ways.
func TestEachExportIsAskedOrSetAside(t *testing.T) {
	unasked := func(a *Adapter) { a.Formats["code-points-more-than"].Reads[0].Func[2] = nil }
	l := madeHub(t, unasked).run(false, true, nil)
	if !slices.ContainsFunc(l.faults, func(f string) bool {
		return strings.Contains(f, "the export CodePointsMoreThanBytes is neither asked nor set aside")
	}) {
		t.Fatal(l.faults)
	}
	asked := func(a *Adapter) { a.SetAside["CodePoints"] = "made up" }
	l = madeHub(t, asked).run(false, true, nil)
	if !slices.ContainsFunc(l.faults, func(f string) bool { return strings.Contains(f, "sets aside CodePoints, which the run asks") }) {
		t.Fatal(l.faults)
	}
}

// What the reader cannot hold is listed under NOT HELD in the run's notes: each section the
// adapter says asks nothing, with why.
func TestWhatIsNotHeldIsListed(t *testing.T) {
	l := madeHub(t).run(true, true, nil)
	for _, want := range []string{
		"HELD: the section The formats: its tables of each format are read and held to the adapter's listing both ways",
		"NOT HELD: the checkout is no git checkout, and its PIN alone is held to the pin",
		"NOT HELD: pair: the read ParsePair has no form of a range of a string, and no case is asked in it",
		"NOT HELD: pair: the write PairText is a function, which takes no destination",
		"NOT HELD: pair: the adapter names no part of the input a refusal must not hold whatever its length",
		"NOT HELD: word: the parts of the input a refusal must not hold whatever their length are the adapter's, madeFirstTwo",
		"the section The names of digits is asked through DigitName 2 times",
	} {
		if !holding(l.notes, want) {
			t.Errorf("no note %q in %v", want, l.notes)
		}
	}
	// A section whose tables the reader reads, which the adapter says why it asks no more of, is
	// listed apart from the tables it holds.
	l = madeHub(t, func(a *Adapter) { a.Sections["The formats"] = Section{Why: "its prose"} }).run(true, true, nil)
	for _, want := range []string{"NOT HELD: the section The formats, beside its tables: its prose",
		"HELD: the section The formats: its tables"} {
		if !holding(l.notes, want) {
			t.Errorf("no note %q in %v", want, l.notes)
		}
	}
}

// A refusal of a type the adapter states, of a package other than the library's, is a fault.
func TestARefusalOfAnotherPackageIsAFault(t *testing.T) {
	planted(t, "numerror")
	foreign := func(a *Adapter) {
		a.Formats["count"].RefusalTypes[KindSyntax] = reflect.TypeFor[*strconv.NumError]()
	}
	faults := madeFaults(madeHub(t, foreign).run(false, true, nil))
	if !slices.ContainsFunc(faults, func(f string) bool {
		return strings.Contains(f, "the refusal *strconv.NumError is of strconv, no package of the library")
	}) {
		t.Fatal(faults[:min(len(faults), 6)])
	}
}

// The surroundings of a range are of the kinds the forms name: a string's of no UTF-8 and past
// U+FFFF on each side, and octets' never found in UTF-8 at the range's edges.
func TestTheSurroundingsOfARangeAreHeld(t *testing.T) {
	for want, change := range map[string]func(a *Adapter){
		"holds no character past U+FFFF": func(a *Adapter) { a.Formats["count"].Around = [2]string{"\xff", "\xfe"} },
		"is UTF-8 on a side":             func(a *Adapter) { a.Formats["count"].Around = [2]string{"\U0001F40D", "\xfe\U0001F980"} },
		"holds an octet of ASCII":        func(a *Adapter) { a.Formats["count"].AroundOctets = [2][]byte{[]byte("a\xff"), []byte("\xfe")} },
		"may be UTF-8 at an edge":        func(a *Adapter) { a.Formats["count"].AroundOctets = [2][]byte{[]byte("\xff\xc2"), []byte("\xfe")} },
	} {
		if faults := madeHub(t, change).faults; !slices.ContainsFunc(faults, func(f string) bool { return strings.Contains(f, want) }) {
			t.Errorf("%s: %v", want, faults)
		}
	}
}

// A question the reader asks that the case's shape does not ask is a fault of the case, as one it
// leaves out is: the shape is held both ways.
func TestAQuestionTheShapeDoesNotAskIsAFault(t *testing.T) {
	more := func(a *Adapter) {
		a.Formats["digit-name"].More = func(c *Case, ask *Asker) []string {
			if _, err := ask.Call(CodePoints, ""); err != nil {
				return []string{err.Error()}
			}
			return madeDigitName(c, ask)
		}
	}
	faults := madeFaults(madeHub(t, more).run(false, true, nil))
	if !slices.ContainsFunc(faults, func(f string) bool {
		return strings.Contains(f, "the reader asked CodePoints, which the shape does not ask")
	}) {
		t.Fatal(faults)
	}
}

// A caller refusal is handed each argument the shape names, by the names of the interface's
// parameters: an interface whose parameter is named otherwise hands no text, and fails.
func TestEachArgumentTheShapeNamesIsHanded(t *testing.T) {
	h := madeHub(t)
	read := reflect.TypeFor[CountReadRefusal]()
	params := h.params[read]["Syntax"]
	if len(params) == 0 || params[0] != "text" {
		t.Fatalf("the parameters of Syntax are %v", params)
	}
	renamed := slices.Clone(params)
	renamed[0] = "s"
	h.params[read]["Syntax"] = renamed
	faults := madeFaults(h.run(false, true, nil))
	if !slices.ContainsFunc(faults, func(f string) bool { return strings.Contains(f, "the caller refusal Syntax was handed no text") }) {
		t.Fatal(faults[:min(len(faults), 6)])
	}
}

// ── the holds of a format's shape, proved ───────────────────────────────────────────────────

// madeLineFaults is every fault and failure of a run of the made-up hub with the adapter changed
// and the library planted.
func madeLineFaults(t *testing.T, change func(a *Adapter), bugs ...string) (*Line, []string) {
	t.Helper()
	planted(t, bugs...)
	h := madeHub(t, change)
	l := h.run(true, true, nil)
	return l, append(slices.Clone(h.faults), madeFaults(l)...)
}

func holding(faults []string, words string) bool {
	return slices.ContainsFunc(faults, func(f string) bool { return strings.Contains(f, words) })
}

// A write that is a function is named for it and takes no Check.
func TestAWriteThatIsAFunctionIsNamedForIt(t *testing.T) {
	for words, change := range map[string]func(a *Adapter){
		`the adapter's write PairWrong of pair is the function "PairText"`: func(a *Adapter) { a.Formats["pair"].Writes[0].Name = "PairWrong" },
		"is a function, and states the check Writable":                     func(a *Adapter) { a.Formats["pair"].Writes[0].Check = "Writable" },
	} {
		if faults := madeHub(t, change).faults; !holding(faults, words) {
			t.Errorf("%s: %v", words, faults)
		}
	}
}

type madeWithIs struct{}

func (*madeWithIs) Error() string { return "is" }
func (*madeWithIs) Is(error) bool { return true }

type madeWithAs struct{}

func (*madeWithAs) Error() string { return "as" }
func (*madeWithAs) As(any) bool   { return true }

type madeWithUnwraps struct{}

func (*madeWithUnwraps) Error() string   { return "unwraps" }
func (*madeWithUnwraps) Unwrap() []error { return nil }

// A refusal holds inside it only what the adapter states it may, and has no method by which
// errors.Is and errors.As see into it but the Unwrap of what it may hold; and each statement of
// what it may hold is of a refusal the format raises, and is seen in a whole run.
func TestARefusalThatWrapsIsHeldToWhatTheAdapterStates(t *testing.T) {
	_, faults := madeLineFaults(t, func(a *Adapter) { a.Wraps = nil })
	for _, words := range []string{"holds an error inside it, a *hubsuite_test.WordSyntaxError, which the adapter does not state it may",
		"the refusal *hubsuite_test.PairSyntaxError has a method Unwrap"} {
		if !holding(faults, words) {
			t.Errorf("no fault of %q", words)
		}
	}
	_, faults = madeLineFaults(t, func(a *Adapter) {
		pair := reflect.TypeFor[*PairSyntaxError]()
		a.Wraps[pair] = append(a.Wraps[pair], reflect.TypeFor[*CountSyntaxError]())
	})
	if !holding(faults, "may hold a *hubsuite_test.CountSyntaxError inside it, and no refusal of the run does") {
		t.Error("a wrap stated and unseen, and no fault")
	}
	for words, change := range map[string]func(a *Adapter){
		"holds inside it, and it is no refusal of a format": func(a *Adapter) {
			a.Wraps[reflect.TypeFor[*madeWithIs]()] = []reflect.Type{reflect.TypeFor[*WordSyntaxError]()}
		},
		"PairSyntaxError holds nothing inside it": func(a *Adapter) { a.Wraps[reflect.TypeFor[*PairSyntaxError]()] = nil },
	} {
		if faults := madeHub(t, change).faults; !holding(faults, words) {
			t.Errorf("%s: %v", words, faults)
		}
	}
	h := madeHub(t)
	for _, each := range []struct {
		t     reflect.Type
		fault bool
	}{{reflect.TypeFor[*madeWithIs](), true}, {reflect.TypeFor[*madeWithAs](), true},
		{reflect.TypeFor[*madeWithUnwraps](), true}, {reflect.TypeFor[*PairSyntaxError](), false},
		{reflect.TypeFor[*WordSyntaxError](), false}} {
		if faults := h.methodFaults(each.t); (len(faults) > 0) != each.fault {
			t.Errorf("%s: %v", each.t, faults)
		}
	}
}

// A case two declarations skip is counted once, and the line's figures sum to its cases.
func TestACaseSkippedByTwoDeclarationsIsCountedOnce(t *testing.T) {
	l := madeHub(t).run(true, true, nil)
	sum := 0
	for _, n := range l.skipped {
		sum += n
	}
	if l.skippedCases != 2 || sum != 3 || len(lineDeparts(l)) > 0 {
		t.Fatalf("%d skipped of %d by declaration: %v", l.skippedCases, sum, lineDeparts(l))
	}
	twice := *l
	twice.skippedCases = sum
	if len(lineDeparts(&twice)) == 0 {
		t.Fatal("a case counted twice, and the line departs from nothing")
	}
}

// An answer the hub's tool plants on a case the port skips is planted again on the cases the
// port runs, and each plant then fails by its hold.
func TestAnAnswerPlantedOnASkippedCaseIsPlantedAgain(t *testing.T) {
	departs, skipped, again := hubPlantDeparts(t, madeHub(t), "answer", portHub().root, madeAdapter)
	if !slices.Contains(skipped, "choice-pairs.v.3") || len(again) == 0 || len(departs) > 0 {
		t.Fatalf("skipped %v, planted again %v: %v", skipped, again, departs)
	}
}

// The forms a read states are each a form, once, of a read of the format's methods.
func TestTheFormsOfAReadAreHeld(t *testing.T) {
	read := func(a *Adapter) *Read { return &a.Formats["word"].Reads[2] }
	for words, change := range map[string]func(a *Adapter){
		"states no form":                  func(a *Adapter) { read(a).Forms = []Form{} },
		"states the form a string twice":  func(a *Adapter) { read(a).Forms = []Form{FormString, FormString} },
		"states a form 7, which is none":  func(a *Adapter) { read(a).Forms = []Form{Form(7)} },
		"is a function, and states Forms": func(a *Adapter) { a.Formats["pair"].Reads[0].Forms = []Form{FormString} },
	} {
		if faults := madeHub(t, change).faults; !holding(faults, words) {
			t.Errorf("%s: %v", words, faults)
		}
	}
}

// A bound a caller's refusal is handed is held though the adapter reads it not.
func TestABoundHandedIsHeldThoughTheAdapterReadsItNot(t *testing.T) {
	_, faults := madeLineFaults(t, func(a *Adapter) {
		handed := a.Formats["count"].Handed
		a.Formats["count"].Handed = func(method string, h map[string]any) PortRefusal {
			p := handed(method, h)
			p.Bound = nil
			return p
		}
	}, "count-handed-bound")
	if !holding(faults, "the caller refusal was handed the bound 42") {
		t.Fatal(faults[:min(len(faults), 4)])
	}
}

// An option's figure is held as the adapter states it: a float beside an integer option as its
// value, a wrong figure as a fault, and one stated of no figure listed under NOT HELD.
func TestTheFigureOfAnOptionIsHeld(t *testing.T) {
	figure := func(by func(int64) any) func(a *Adapter) {
		return func(a *Adapter) {
			a.Formats["count"].Figure = func(option string, c *Case) (any, bool) {
				n, ok := c.Options[option].(int64)
				return by(n), ok && option == "max"
			}
		}
	}
	if l, faults := madeLineFaults(t, figure(func(n int64) any { return float64(n) })); !l.ok() {
		t.Errorf("a float figure of an integer: %v", faults[:min(len(faults), 4)])
	}
	if _, faults := madeLineFaults(t, figure(func(n int64) any { return n + 1 })); !holding(faults, "refused with constraint MAX: the bound 41") {
		t.Errorf("a wrong figure: %v", faults[:min(len(faults), 4)])
	}
	h := madeHub(t)
	for _, c := range []*Case{{Format: "count", Options: map[string]any{"max": "41"}}, {Format: "count"}} {
		if _, ok := h.figureOf(c, "max"); ok {
			t.Errorf("a figure of %v", c.Options)
		}
	}
	notes := h.notes(&Line{})
	for _, words := range []string{"NOT HELD: count: 1 refusals for max, as a case sets it, whose figure the adapter states no value of",
		"NOT HELD: count: 1 refusals for max, which the case does not set, whose default the adapter states no figure of"} {
		if !holding(notes, words) {
			t.Errorf("no note %q", words)
		}
	}
}

// Continues are characters the format reads: each is in a text of it a case accepts, and an
// accepted text read again whole with them beside it gives another answer, on each side.
func TestContinuesAreHeldToCharactersTheFormatReads(t *testing.T) {
	_, faults := madeLineFaults(t, func(a *Adapter) { a.Formats["count"].Continues = [2]string{"x", "1"} })
	if !holding(faults, `the adapter's Continues of count, "x", is in no text of it a case accepts`) || holding(faults, `count, "1"`) {
		t.Errorf("one side: %v", faults)
	}
	h := madeHub(t)
	h.run(true, true, nil)
	if seen := h.tally.continued["count"]; seen == nil || seen[1] == 0 || seen[2] == 0 {
		t.Fatalf("the texts read with Continues: %v", seen)
	}
	h.tally.continued = map[string]*[3]int{"count": {4, 0, 1}}
	if faults := h.continuesUnseen(); len(faults) != 1 || !strings.Contains(faults[0], `"1" before a text, changes the answer of none of the 4`) {
		t.Fatal(faults)
	}
}

// A caller's refusal of a write handed a text, where the adapter states no Spelling, is listed.
func TestAWriteWithNoSpellingIsListed(t *testing.T) {
	l := madeHub(t, func(a *Adapter) { a.Formats["count"].Spelling = nil }).run(true, true, nil)
	if !holding(l.notes, "count: ") || !holding(l.notes, "caller refusals of a write of a value were handed a text, which the adapter states no Spelling of") {
		t.Fatal(l.notes)
	}
}

// A figure of the adapter's that the run never asks, stated as 0, is a fault.
func TestAFigureOfNoNameAskedIsAFault(t *testing.T) {
	counts := Counts{Run: 1, Asked: map[string]int{"Nothing": 0}, Skipped: map[string]int{"none": 0}}
	faults := figureFaults(counts, &Line{run: 1})
	for _, name := range []string{"Nothing", "none"} {
		if !holding(faults, "the adapter states "+name+" 0 times") {
			t.Errorf("%s: %v", name, faults)
		}
	}
}

// Octets are counted as the contract counts them, each maximal subpart of an ill-formed
// sequence one (Unicode section 3.9).
func TestOctetsAreCountedByMaximalSubparts(t *testing.T) {
	for octets, n := range map[string]int64{"": 0, "a": 1, "\xe2\x82": 1, "\xe2\x82a": 2, "\xf0\x90\x80": 1,
		"\xed\xa0\x80": 3, "\xc0\x80": 2, "\xff": 1, "\xe2\x82\xac": 1, "\xf4\x90\x80\x80": 4, "\xe0\x80": 2,
		"\xf1\x80\x80\xe2\x82": 2, "\U0001F40D\xff": 2} {
		if got := codePointsOfOctets([]byte(octets)); got != n {
			t.Errorf("% x: %d, and the contract counts %d", octets, got, n)
		}
	}
}
