package datetime_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

// This file reads the conformance suite of an ltr8 hub, by the contract its
// conformance/cases/README.md states, and knows nothing of dates. hub_test.go asks the cases.

const suiteVersion = "3"

// A suiteFormat is what a hub's README lists for one of its formats.
type suiteFormat struct {
	options     []string
	reasons     []string // Those of a read.
	constraints []string // Those of an option or a rule.
	defaults    []string // Of the constraints, those that hold where the case does not set them.
	indexed     bool     // Whether every reason names an index where a text is read.
	writes      bool     // Whether the format writes: an accepted case holds written, and a value is asked.

	// writerReasons are the format's rows of the README's table of the writer's reasons, which
	// readSuite fills from the README.
	writerReasons []string
}

// lengthConstraints are the constraints that bound a length, beside which a refusal holds its
// count, and beside no other.
var lengthConstraints = []string{"min_length", "max_length", "length"}

// A suite is the cases of a hub and the tables of its README that judging them needs, outside the
// contract: the writer's reasons and the writer's options, each by its name and the formats its row
// names.
type suite struct {
	cases         []suiteCase
	writerReasons map[string][]string
	writerOptions map[string][]string
}

// writerReason says whether a reason is one of the writer's reasons of a format.
func (s *suite) writerReason(format, reason string) bool {
	return slices.Contains(s.writerReasons[reason], format)
}

type suiteCase struct {
	id      string
	format  string
	options map[string]json.RawMessage

	// The bytes of the input or of the octets.
	text    string
	hasText bool

	// Whether the case states its text as octets, which is the capability octets.
	ofOctets bool

	// Whether a text of the case holds a lone surrogate, which no bytes do. Those in text are then
	// of another text, and the case is not asked.
	loneSurrogate bool

	value    json.RawMessage
	accepted json.RawMessage
	written  *string

	reason        string
	index         int // In bytes of the text. -1 where the case states none.
	constraint    string
	count         int64 // The count of a refusal for a length. -1 where the case states none.
	refusesOption bool
}

// readSuite reads every case of a hub's suite. What the contract does not describe is a fault, and
// is in the error beside the cases that are well formed.
func readSuite(hub string, formats map[string]suiteFormat) (*suite, error) {
	dir := filepath.Join(hub, "conformance", "cases")
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		return nil, err
	}
	contract, _, _ := strings.Cut(string(readme), "<!-- common: begin -->")
	version := regexp.MustCompile(`(?m)^The cases are written to version (\d+) of the case format\.$`).
		FindStringSubmatch(contract)
	if version == nil {
		return nil, fmt.Errorf("the hub's README does not state the version of its cases; this reads version %s",
			suiteVersion)
	}
	if version[1] != suiteVersion {
		return nil, fmt.Errorf("the suite is of version %s, and this reads version %s", version[1], suiteVersion)
	}
	s, err := readTables(string(readme))
	if err != nil {
		return nil, err
	}
	formats = maps.Clone(formats)
	for name, format := range formats {
		format.writerReasons = nil
		for reason, of := range s.writerReasons {
			if slices.Contains(of, name) {
				format.writerReasons = append(format.writerReasons, reason)
			}
		}
		formats[name] = format
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var cases []suiteCase
	var faults []error
	ids := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		if !entry.Type().IsRegular() {
			faults = append(faults, fmt.Errorf("%s: no regular file", name))
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		family := strings.TrimSuffix(name, ".json")
		lines, err := readFamily(raw, family)
		if err != nil {
			faults = append(faults, fmt.Errorf("%s: %w", name, err))
			continue
		}
		for i, line := range lines {
			c, err := readCase(line, family, formats)
			if err == nil && ids[c.id] {
				err = errors.New("an id that appears twice")
			}
			if err != nil {
				faults = append(faults, fmt.Errorf("%s: case %d, %q: %w", name, i+1, c.id, err))
				continue
			}
			ids[c.id] = true
			cases = append(cases, c)
		}
	}
	if len(cases) == 0 {
		faults = append(faults, errors.New("the suite holds no case"))
	}
	s.cases = cases
	return s, errors.Join(faults...)
}

// section is the text of the README under a heading of its own, to the next.
func section(readme, heading string) (string, bool) {
	_, after, ok := strings.Cut(readme, "\n## "+heading+"\n")
	if !ok {
		return "", false
	}
	text, _, _ := strings.Cut(after, "\n## ")
	return text, true
}

var (
	backquoted = regexp.MustCompile("`([^`]+)`")
	// A row of names in backquotes: the first cell a name, the second its formats, and a third.
	writerReasonRow = regexp.MustCompile("(?m)^\\| `([A-Z_]+)` \\| ((?:`[a-z-]+`(?:, )?)+) \\| ([^|]+) \\|$")
	writerOptionRow = regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\| ((?:`[a-z-]+`(?:, )?)+) \\|$")
)

func namesIn(cell string) (names []string) {
	for _, m := range backquoted.FindAllStringSubmatch(cell, -1) {
		names = append(names, m[1])
	}
	return names
}

// readTables reads the README's tables of the writer's reasons and of the writer's options, which
// the contract has a hub state outside it, each a table or the sentence that says there is none. A
// reason whose row says no case marks nothing, and no value is refused for it. The table of the
// bounds of a run of digits is not read: no accepted value of this suite is written past one
// (spelling, in hub_test.go).
func readTables(readme string) (*suite, error) {
	s := &suite{writerReasons: map[string][]string{}, writerOptions: map[string][]string{}}
	reasons, ok := section(readme, "The writer's reasons")
	if !ok {
		return nil, errors.New("the hub's README has no section of the writer's reasons")
	}
	rows := writerReasonRow.FindAllStringSubmatch(reasons, -1)
	if len(rows) == 0 && !strings.Contains(reasons, "No format of this library has a writer's reason.") {
		return nil, errors.New("the hub's README lists no writer's reason, and does not say that none is")
	}
	for _, row := range rows {
		if !strings.HasPrefix(strings.TrimSpace(row[3]), "no case:") {
			s.writerReasons[row[1]] = namesIn(row[2])
		}
	}
	options, ok := section(readme, "The writer's options")
	if !ok {
		return nil, errors.New("the hub's README has no section of the writer's options")
	}
	rows = writerOptionRow.FindAllStringSubmatch(options, -1)
	if len(rows) == 0 && !strings.Contains(options, "No option of this library is a writer's.") {
		return nil, errors.New("the hub's README lists no writer's option, and does not say that none is")
	}
	for _, row := range rows {
		s.writerOptions[row[1]] = namesIn(row[2])
	}
	return s, nil
}

func readFamily(raw []byte, family string) ([]json.RawMessage, error) {
	for i, c := range raw {
		if c != '\n' && (c < 0x20 || c > 0x7e) {
			return nil, fmt.Errorf("byte %d is neither printable ASCII nor a line feed", i)
		}
	}
	if err := refuseNull(raw); err != nil {
		return nil, err
	}
	if err := checkLayout(raw); err != nil {
		return nil, err
	}
	file, err := object(raw, []string{"family", "about", "cases"}, nil)
	if err != nil {
		return nil, err
	}
	var name, about string
	var cases []json.RawMessage
	if err := errors.Join(json.Unmarshal(file["family"], &name), json.Unmarshal(file["about"], &about),
		json.Unmarshal(file["cases"], &cases)); err != nil {
		return nil, err
	}
	if name != family {
		return nil, fmt.Errorf("its family is %q", name)
	}
	return cases, nil
}

func refuseNull(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	for {
		token, err := decoder.Token()
		switch {
		case err != nil:
			return nil // The end, or a breach of JSON that the reading of the object finds.
		case token == nil:
			return errors.New("it holds a null")
		}
	}
}

// An ordered is a JSON value as a file writes it, its keys in the order they stand.
type ordered struct {
	object, array bool
	keys          []string
	members       []ordered
	scalar        string // A scalar as the contract lays it out.
}

// The keys of a case and of a refusal, in the order the contract lists them. The keys of every
// other object are in ascending order of their names.
var (
	caseKeys    = []string{"id", "format", "options", "input", "octets", "value", "refused", "accepted", "written"}
	refusalKeys = []string{"reason", "index", "constraint", "count", "options"}
)

// checkLayout holds a file to the contract's layout: it writes the file again as the contract lays
// one out, from what it reads, and the two are the same octets. The keys of the file, of each case
// and of each refusal are in the contract's order, and those of every other object in ascending
// order.
func checkLayout(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	file, err := readOrdered(decoder)
	if err != nil {
		return err
	}
	if !file.object || !slices.Equal(file.keys, []string{"family", "about", "cases"}) || !file.members[2].array {
		return errors.New("the layout: the file is no object of family, about and cases, in that order")
	}
	var out strings.Builder
	out.WriteString(`{"family": ` + file.members[0].text() + `, "about": ` + file.members[1].text() + `, "cases": [` + "\n")
	for i, c := range file.members[2].members {
		if err := c.inOrder(caseKeys); err != nil {
			return fmt.Errorf("the layout of case %d: %w", i+1, err)
		}
		out.WriteString(c.text())
		if i < len(file.members[2].members)-1 {
			out.WriteByte(',')
		}
		out.WriteByte('\n')
	}
	out.WriteString("]}\n")
	if laid := out.String(); laid != string(raw) {
		got, want := strings.Split(string(raw), "\n"), strings.Split(laid, "\n")
		for i := range min(len(got), len(want)) {
			if got[i] != want[i] {
				return fmt.Errorf("the layout of line %d is not the contract's: %q", i+1, want[i])
			}
		}
		return fmt.Errorf("the layout: %d lines, and the contract's has %d", len(got), len(want))
	}
	return nil
}

func readOrdered(decoder *json.Decoder) (ordered, error) {
	token, err := decoder.Token()
	if err != nil {
		return ordered{}, err
	}
	switch v := token.(type) {
	case json.Delim:
		o := ordered{object: v == '{', array: v == '['}
		for decoder.More() {
			if o.object {
				key, err := decoder.Token()
				if err != nil {
					return o, err
				}
				o.keys = append(o.keys, key.(string))
			}
			member, err := readOrdered(decoder)
			if err != nil {
				return o, err
			}
			o.members = append(o.members, member)
		}
		_, err := decoder.Token()
		return o, err
	case string:
		return ordered{scalar: quote(v)}, nil
	case json.Number:
		return ordered{scalar: string(v)}, nil
	case bool:
		return ordered{scalar: strconv.FormatBool(v)}, nil
	}
	return ordered{scalar: "null"}, nil
}

// inOrder says whether an object's keys are in the order given, a refusal's in the contract's, and
// every other object's within it in ascending order.
func (o ordered) inOrder(order []string) error {
	at := -1
	for i, key := range o.keys {
		place := slices.Index(order, key)
		if place <= at {
			return fmt.Errorf("the key %q out of order", key)
		}
		at = place
		inner := o.members[i].sorted
		if key == "refused" && slices.Equal(order, caseKeys) {
			inner = func() error { return o.members[i].inOrder(refusalKeys) }
		}
		if err := inner(); err != nil {
			return err
		}
	}
	return nil
}

// sorted says whether every object within a value has its keys in ascending order.
func (o ordered) sorted() error {
	if o.object && !slices.IsSorted(o.keys) {
		return fmt.Errorf("the keys %q out of order", o.keys)
	}
	for _, member := range o.members {
		if err := member.sorted(); err != nil {
			return err
		}
	}
	return nil
}

// text is the value as the contract lays it out: ", " between members, ": " after a key.
func (o ordered) text() string {
	if !o.object && !o.array {
		return o.scalar
	}
	parts := make([]string, len(o.members))
	for i, member := range o.members {
		parts[i] = member.text()
		if o.object {
			parts[i] = quote(o.keys[i]) + ": " + parts[i]
		}
	}
	if o.object {
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// quote writes a string as the contract does, which is what Python's json.dumps writes with
// ensure_ascii: printable ASCII as itself but " and \, five escapes of a letter, and \u and four
// lower-case digits for every other character, a supplementary one as its surrogate pair.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			switch {
			case 0x20 <= r && r <= 0x7e:
				b.WriteRune(r)
			case r > 0xffff:
				high, low := utf16.EncodeRune(r)
				fmt.Fprintf(&b, `\u%04x\u%04x`, high, low)
			default:
				fmt.Fprintf(&b, `\u%04x`, r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// object reads a JSON object that holds every key required, and no key but those and the optional.
// encoding/json would take a key of another case for a field of a struct.
func object(raw json.RawMessage, required, optional []string) (map[string]json.RawMessage, error) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(raw, &members); err != nil {
		return nil, err
	}
	for _, key := range required {
		if _, ok := members[key]; !ok {
			return nil, fmt.Errorf("no key %q", key)
		}
	}
	for key := range members {
		if !slices.Contains(required, key) && !slices.Contains(optional, key) {
			return nil, fmt.Errorf("a key %q, which the contract does not name", key)
		}
	}
	return members, nil
}

var caseName = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)*$`)

func readCase(raw json.RawMessage, family string, formats map[string]suiteFormat) (suiteCase, error) {
	c := suiteCase{index: -1, count: -1}
	members, err := object(raw, []string{"id", "format"},
		[]string{"options", "input", "octets", "value", "refused", "accepted", "written"})
	if err != nil {
		return c, err
	}
	content, err := decodeNumbers(raw)
	if err == nil {
		err = errors.Join(json.Unmarshal(members["id"], &c.id), json.Unmarshal(members["format"], &c.format),
			checkNumbers(content))
	}
	if err != nil {
		return c, err
	}
	c.loneSurrogate = holdsLoneSurrogate(content)
	if name, ok := strings.CutPrefix(c.id, family+"."); !ok || !caseName.MatchString(name) {
		return c, errors.New("an id that is not of its family")
	}
	format, ok := formats[c.format]
	if !ok {
		return c, fmt.Errorf("a format %q, which the hub does not list", c.format)
	}
	if options, ok := members["options"]; ok {
		if c.options, err = object(options, nil, format.options); err != nil {
			return c, fmt.Errorf("options: %w", err)
		}
	}

	has := func(key string) bool { _, ok := members[key]; return ok }
	count := func(keys ...string) (n int) {
		for _, key := range keys {
			if has(key) {
				n++
			}
		}
		return n
	}
	subjects := count("input", "octets", "value")
	if subjects > 1 || count("refused", "accepted") > 1 || has("refused") && has("written") {
		return c, errors.New("two keys of which one is allowed")
	}
	if has("value") && (has("accepted") || !has("refused") && !has("written")) ||
		!has("value") && count("refused", "accepted") != 1 {
		return c, errors.New("the keys of no case")
	}

	var points []rune
	switch {
	case has("input"):
		if points, err = readText(members["input"]); err != nil {
			return c, fmt.Errorf("input: %w", err)
		}
		c.text, c.hasText = string(points), true
	case has("octets"):
		var digits string
		if err := json.Unmarshal(members["octets"], &digits); err != nil {
			return c, err
		}
		octets, err := hex.DecodeString(digits)
		if err != nil || strings.ToLower(digits) != digits {
			return c, errors.New("octets that are not lower-case base16")
		}
		c.text, c.hasText, c.ofOctets = string(octets), true, true
	}
	c.value, c.accepted = members["value"], members["accepted"]
	if has("written") {
		points, err := readText(members["written"])
		if err != nil {
			return c, fmt.Errorf("written: %w", err)
		}
		written := string(points)
		c.written = &written
	}
	if has("refused") {
		if err := c.readRefusal(members["refused"], format, points, has("input")); err != nil {
			return c, fmt.Errorf("refused: %w", err)
		}
	}
	if has("written") && !format.writes || has("value") && !format.writes ||
		has("accepted") && (has("input") || has("octets")) && format.writes && !has("written") {
		return c, errors.New("a written, or a value, where the format does not write, or no written where it does")
	}
	if subjects == 0 && !c.refusesOption {
		return c, errors.New("nothing is asked")
	}
	return c, nil
}

func (c *suiteCase) readRefusal(raw json.RawMessage, format suiteFormat, points []rune, ofPoints bool) error {
	members, err := object(raw, nil, []string{"reason", "index", "constraint", "count", "options"})
	if err != nil {
		return err
	}
	count, hasCount := members["count"]
	if options, ok := members["options"]; ok {
		if string(options) != "true" || len(members) != 1 || c.hasText || c.value != nil {
			return errors.New("options refused beside something else")
		}
		c.refusesOption = true
		return nil
	}
	if constraint, ok := members["constraint"]; ok {
		if err := json.Unmarshal(constraint, &c.constraint); err != nil {
			return err
		}
		_, set := c.options[c.constraint]
		if !slices.Contains(format.constraints, c.constraint) || !set && !slices.Contains(format.defaults, c.constraint) {
			return fmt.Errorf("a constraint %q that does not hold here", c.constraint)
		}
		// A refusal for a length holds its count, and no other refusal holds one.
		length := slices.Contains(lengthConstraints, c.constraint)
		switch {
		case length && !hasCount:
			return fmt.Errorf("a refusal for %s without a count", c.constraint)
		case !length && hasCount:
			return fmt.Errorf("a count beside %s, which bounds no length", c.constraint)
		case hasCount:
			if err := json.Unmarshal(count, &c.count); err != nil || c.count < 0 {
				return fmt.Errorf("a count, %s, that is no integer of zero or more", count)
			}
		}
		keys := 1
		if hasCount {
			keys = 2
		}
		if len(members) != keys {
			return errors.New("a constraint beside a reason or options")
		}
		return nil
	}
	if hasCount {
		return errors.New("a count beside a reason")
	}
	if err := json.Unmarshal(members["reason"], &c.reason); err != nil {
		return err
	}
	// A value may be refused for a reason of a read or for a writer's reason of its format; a text
	// only for a reason of a read.
	switch {
	case slices.Contains(format.reasons, c.reason):
	case c.value != nil && slices.Contains(format.writerReasons, c.reason):
	case slices.Contains(format.writerReasons, c.reason):
		return fmt.Errorf("a writer's reason %q, which is no reason of a read, beside a text", c.reason)
	default:
		return fmt.Errorf("a reason %q, which the hub does not list for the format", c.reason)
	}
	raw, ok := members["index"]
	if !ok {
		if format.indexed && c.hasText {
			return errors.New("a reason of a text that names no index")
		}
		return nil
	}
	if err := json.Unmarshal(raw, &c.index); err != nil {
		return err
	}
	// An index counts code points where the case states the text by them, and Go counts bytes.
	length := len(c.text)
	if ofPoints {
		length = len(points)
	}
	if !c.hasText || c.index < 0 || c.index > length {
		return fmt.Errorf("an index, %d, outside the text", c.index)
	}
	if ofPoints {
		c.index = len(string(points[:c.index]))
	}
	// An index stands before a character or at the end, never inside one. An input of octets is
	// no UTF-8, and each of its octets is a place.
	if !c.ofOctets && c.index < len(c.text) && !utf8.RuneStart(c.text[c.index]) {
		return fmt.Errorf("an index, %d, inside a character", c.index)
	}
	return nil
}

// decodeNumbers reads a value with its numbers as the text that writes them.
func decodeNumbers(raw json.RawMessage) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var content any
	err := decoder.Decode(&content)
	return content, err
}

var integer = regexp.MustCompile(`^-?(0|[1-9][0-9]*)$`)

// checkNumbers refuses a number that is no integer in decimal digits, or whose magnitude is more
// than 2^53 - 1: the contract's layout of a number.
func checkNumbers(content any) error {
	switch v := content.(type) {
	case json.Number:
		n, err := strconv.ParseInt(string(v), 10, 64)
		if !integer.MatchString(string(v)) || err != nil || n > 1<<53-1 || n < -(1<<53-1) {
			return fmt.Errorf("the number %s is no integer of at most 2^53 - 1", v)
		}
	case []any:
		for _, member := range v {
			if err := checkNumbers(member); err != nil {
				return err
			}
		}
	case map[string]any:
		for _, member := range v {
			if err := checkNumbers(member); err != nil {
				return err
			}
		}
	}
	return nil
}

func isSurrogate(r rune) bool { return 0xd800 <= r && r <= 0xdfff }

// The contract lets nothing but such a text be an array that holds an integer of that range.
func holdsLoneSurrogate(content any) bool {
	switch v := content.(type) {
	case []any:
		return slices.ContainsFunc(v, func(member any) bool {
			number, ok := member.(json.Number)
			point, err := strconv.ParseInt(string(number), 10, 64)
			return ok && err == nil && 0xd800 <= point && point <= 0xdfff || holdsLoneSurrogate(member)
		})
	case map[string]any:
		return slices.ContainsFunc(slices.Collect(maps.Values(v)), holdsLoneSurrogate)
	}
	return false
}

// readText reads a text value: a string, or an array of code points one of which is a lone
// surrogate.
func readText(raw json.RawMessage) ([]rune, error) {
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, err
		}
		// encoding/json reads the escape of a lone surrogate as U+FFFD.
		escapes := strings.Count(strings.ReplaceAll(string(raw), `\\`, ""), `\ufffd`)
		if strings.Count(s, "\ufffd") != escapes {
			return nil, errors.New("a string that holds a lone surrogate")
		}
		return []rune(s), nil
	}
	var points []rune
	if err := json.Unmarshal(raw, &points); err != nil {
		return nil, err
	}
	for i, r := range points {
		if r < 0 || r > utf8.MaxRune {
			return nil, fmt.Errorf("%d is no code point", r)
		}
		if i > 0 && 0xd800 <= points[i-1] && points[i-1] <= 0xdbff && 0xdc00 <= r && r <= 0xdfff {
			return nil, errors.New("an array that holds a surrogate pair")
		}
	}
	if !slices.ContainsFunc(points, isSurrogate) {
		return nil, errors.New("an array that holds no lone surrogate")
	}
	return points, nil
}

// hubDirectory is the hub's checkout that scripts/fetch-references.sh makes, or the one that an
// environment variable names, so that a change to a suite can be tried before its commit is pinned.
func hubDirectory(t failer, name, variable string) string {
	t.Helper()
	dir, err := findHub(name, variable)
	if err != nil {
		t.Fatal(err) // Never a skip: a suite that is not fetched is a failure.
		return ""
	}
	return dir
}

// A failer is what hubDirectory is given: a test. It names Skip, so that a test of it passes one
// that records both, and sees that a suite which is not fetched fails and is not skipped.
type failer interface {
	Helper()
	Fatal(args ...any)
	Skip(args ...any)
}

// findHub answers the directory of the hub's checkout, or the error that a suite which is not
// fetched is.
func findHub(name, variable string) (string, error) {
	if dir := os.Getenv(variable); dir != "" {
		return dir, nil
	}
	dir := filepath.Join(".references", "hubs", name)
	if _, err := os.Stat(dir); err != nil {
		return "", fmt.Errorf("the hub's suite is not here; ./scripts/fetch-references.sh fetches it: %w", err)
	}
	return dir, nil
}

// A reader that took a breach of the contract for a case would hold the library to nothing there.
func TestTextValues(t *testing.T) {
	const backslash = "\x5c"
	for raw, want := range map[string][]rune{
		`"1"`:                      {'1'},
		`"` + backslash + `ufffd"`: {0xfffd},
		`[49, 55296]`:              {'1', 0xd800},
		`[56320, 55296]`:           {0xdc00, 0xd800},
		`"` + backslash + `ud83d` + backslash + `ude00"`: {0x1f600},
	} {
		if points, err := readText(json.RawMessage(raw)); err != nil || !slices.Equal(points, want) {
			t.Errorf("%s: got %U, %v, want %U", raw, points, err, want)
		}
	}
	for _, raw := range []string{`"` + backslash + `ud800"`, `[49]`, `[]`, `[55296, 56320]`, `[1114112, 55296]`, `[-1, 55296]`, `1`} {
		if points, err := readText(json.RawMessage(raw)); err == nil {
			t.Errorf("%s: got %U, want a fault", raw, points)
		}
	}
}
