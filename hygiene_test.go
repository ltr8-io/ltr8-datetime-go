package datetime_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// files lists the files that the repository holds and a build makes: not git's, and not the suite
// that is fetched.
func files(t *testing.T) (paths []string) {
	t.Helper()
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (path == ".git" || path == ".references") {
			return fs.SkipDir
		}
		if entry.Type().IsRegular() && !strings.HasSuffix(path, ".DS_Store") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// No file holds a control character but the line feed and, in a source or a Makefile, the tab; nor
// a byte order mark, a next line, a line separator or a paragraph separator: an escape shows one.
func TestNoLiteralControlCharacters(t *testing.T) {
	for _, path := range files(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !utf8.Valid(raw) {
			t.Errorf("%s is no UTF-8", path)
			continue
		}
		for i, r := range string(raw) {
			switch {
			case r == '\n', r == '\t' && (strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".md")):
			case r < 0x20, 0x7f <= r && r <= 0x9f, r == 0xfeff, r == 0x2028, r == 0x2029:
				t.Errorf("%s: %U at byte %d", path, r, i)
			}
		}
	}
}

// Prose wraps at 100 columns, tables and addresses apart, and so does a comment of Go or of a
// script, where nothing else wraps it. A tab counts four.
func TestLinesAreWithin100Columns(t *testing.T) {
	for _, path := range files(t) {
		prose := strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".yml") ||
			filepath.Base(path) == "NOTICE"
		source := strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".sh")
		if !prose && !source {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(raw), "\n") {
			width := utf8.RuneCountInString(strings.ReplaceAll(line, "\t", "    "))
			trimmed := strings.TrimSpace(line)
			switch {
			case width <= 100, strings.HasPrefix(trimmed, "|"), strings.Contains(line, "http"):
			case source && !strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(trimmed, "#"):
			default:
				t.Errorf("%s:%d is %d columns", path, n+1, width)
			}
		}
	}
}

// Each test and benchmark that CLAUDE.md names for an invariant is a function of the tests, so that
// a rename or a removal that leaves an invariant with no test is found.
func TestEveryTestThatClaudeMdNamesExists(t *testing.T) {
	claude, err := os.ReadFile("CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{}
	matches, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	tie, err := filepath.Glob(filepath.Join("tie", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	reader, err := filepath.Glob(filepath.Join("hubsuite", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range slices.Concat(matches, tie, reader) {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`(?m)^func ((?:Test|Benchmark|Fuzz)\w+)\(`).FindAllStringSubmatch(string(raw), -1) {
			declared[m[1]] = true
		}
	}
	named := regexp.MustCompile("`((?:Test|Benchmark|Fuzz)\\w+)`").FindAllStringSubmatch(string(claude), -1)
	if len(named) < 30 {
		t.Errorf("CLAUDE.md names %d tests", len(named))
	}
	for _, m := range named {
		if !declared[m[1]] {
			t.Errorf("CLAUDE.md names %s, which no test file declares", m[1])
		}
	}
	// Every test is named too, but the hygiene of the repository's own.
	for name := range declared {
		if strings.HasPrefix(name, "Test") && !strings.Contains(string(claude), name) && !slices.Contains(unnamed, name) {
			t.Errorf("%s is named by no invariant of CLAUDE.md", name)
		}
	}
}

// unnamed are the tests that hold no invariant of their own: the reader's, and this one.
var unnamed = []string{"TestTextValues", "TestEveryTestThatClaudeMdNamesExists"}

// The README's Origin names what the port is written from: the hub's documents, its suite and the
// standards' texts, and no other port, in any language.
func TestTheOriginNamesTheHubAndNoPort(t *testing.T) {
	raw, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, origin, found := strings.Cut(string(raw), "\n## Origin\n")
	if !found {
		t.Fatal("the README has no Origin")
	}
	origin, _, _ = strings.Cut(origin, "\n## ")
	origin = strings.Join(strings.Fields(origin), " ")
	for _, named := range []string{"docs/surface.md", "docs/differences.md", "conformance/cases",
		"RFC 3339", "RFC 9557", "XML Schema 1.1 Part 2"} {
		if !strings.Contains(origin, named) {
			t.Errorf("the Origin does not name %s", named)
		}
	}
	port := regexp.MustCompile(`(?i)java|typescript|python|rust|ltr8-datetime-|tson`)
	if m := port.FindString(origin); m != "" {
		t.Errorf("the Origin names %q", m)
	}
}
