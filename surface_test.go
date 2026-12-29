package datetime_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The surface is the formats' and the values', and nothing more: what is public after a release
// cannot be taken away. The hub's docs/surface.md lists the Go's names of 1.0.0, which this list
// replaces in the next minor release (the README, From 1.0.0).
var wantSurface = []string{
	"Constraint", "ConstraintError", "ConstraintError.Bound", "ConstraintError.Constraint", "ConstraintError.Count",
	"ConstraintError.Error", "ConstraintExclusiveMax", "ConstraintExclusiveMin",
	"ConstraintFractionDigits", "ConstraintMax", "ConstraintMaxLength", "ConstraintMin",
	"ConstraintMinLength", "ConstraintMultipleOf", "Date", "Date.Compare", "Date.Day", "Date.In",
	"Date.MarshalText", "Date.Month", "Date.String", "Date.UnmarshalText", "Date.Year",
	"DateFormat", "DateFormat.Append", "DateFormat.AppendFields", "DateFormat.AppendString",
	"DateFormat.ExclusiveMax", "DateFormat.ExclusiveMin", "DateFormat.Max", "DateFormat.Min",
	"DateFormat.Parse", "DateFormat.ParseBytes", "DateFormat.ParseRange", "DateFormat.ParseString",
	"DateFormat.ParseStringBytes", "DateFormat.ParseStringRange", "DateFormat.TryParse",
	"DateFormat.TryParseBytes", "DateFormat.TryParseRange", "DateFormat.TryParseString",
	"DateFormat.TryParseStringBytes", "DateFormat.TryParseStringRange", "DateFormat.Valid",
	"DateFormat.ValidBytes", "DateFormat.ValidRange", "DateFormat.Writable",
	"DateFormat.WritableFields", "DateFormat.WritableString", "DateOf", "DateOptions",
	"DateOptions.ExclusiveMax", "DateOptions.ExclusiveMin", "DateOptions.Max", "DateOptions.Min",
	"DateOptions.ReadRefusal", "DateOptions.WriteRefusal", "DateReadRefusal", "DateTimeFormat",
	"DateTimeFormat.Append", "DateTimeFormat.AppendFields", "DateTimeFormat.AppendString",
	"DateTimeFormat.ExclusiveMax", "DateTimeFormat.ExclusiveMin", "DateTimeFormat.FractionDigits",
	"DateTimeFormat.Max", "DateTimeFormat.Min", "DateTimeFormat.Parse", "DateTimeFormat.ParseBytes",
	"DateTimeFormat.ParseRange", "DateTimeFormat.ParseString", "DateTimeFormat.ParseStringBytes",
	"DateTimeFormat.ParseStringRange", "DateTimeFormat.TryParse", "DateTimeFormat.TryParseBytes",
	"DateTimeFormat.TryParseRange", "DateTimeFormat.TryParseString",
	"DateTimeFormat.TryParseStringBytes", "DateTimeFormat.TryParseStringRange",
	"DateTimeFormat.Valid", "DateTimeFormat.ValidBytes", "DateTimeFormat.ValidRange",
	"DateTimeFormat.Writable", "DateTimeFormat.WritableFields", "DateTimeFormat.WritableString",
	"DateTimeFormat.ZReading", "DateTimeOptions", "DateTimeOptions.ExclusiveMax",
	"DateTimeOptions.ExclusiveMin", "DateTimeOptions.FractionDigits", "DateTimeOptions.Max",
	"DateTimeOptions.Min", "DateTimeOptions.ReadRefusal", "DateTimeOptions.WriteRefusal",
	"DateTimeOptions.ZReading", "DateTimeReadRefusal", "DateTimeWriteRefusal", "DateWriteRefusal",
	"DurationFormat", "DurationFormat.Append", "DurationFormat.AppendNanoseconds",
	"DurationFormat.AppendString", "DurationFormat.ExclusiveMax", "DurationFormat.ExclusiveMin",
	"DurationFormat.FractionDigits", "DurationFormat.Max", "DurationFormat.MaxLength",
	"DurationFormat.Min", "DurationFormat.MinLength", "DurationFormat.MultipleOf",
	"DurationFormat.Parse", "DurationFormat.ParseBytes", "DurationFormat.ParseNanoseconds",
	"DurationFormat.ParseNanosecondsBytes", "DurationFormat.ParseNanosecondsRange",
	"DurationFormat.ParseRange", "DurationFormat.ParseString", "DurationFormat.ParseStringBytes",
	"DurationFormat.ParseStringRange", "DurationFormat.TryParse", "DurationFormat.TryParseBytes",
	"DurationFormat.TryParseNanoseconds", "DurationFormat.TryParseNanosecondsBytes",
	"DurationFormat.TryParseNanosecondsRange", "DurationFormat.TryParseRange",
	"DurationFormat.TryParseString", "DurationFormat.TryParseStringBytes",
	"DurationFormat.TryParseStringRange", "DurationFormat.Valid", "DurationFormat.ValidBytes",
	"DurationFormat.ValidRange", "DurationFormat.Writable", "DurationFormat.WritableNanoseconds",
	"DurationFormat.WritableString", "DurationOptions", "DurationOptions.ExclusiveMax",
	"DurationOptions.ExclusiveMin", "DurationOptions.FractionDigits", "DurationOptions.Max",
	"DurationOptions.MaxLength", "DurationOptions.Min", "DurationOptions.MinLength",
	"DurationOptions.MultipleOf", "DurationOptions.ReadRefusal", "DurationOptions.WriteRefusal",
	"DurationReadRefusal", "DurationWriteRefusal", "EpochSecondsFormat",
	"EpochSecondsFormat.AllowLeadingZeros", "EpochSecondsFormat.Append",
	"EpochSecondsFormat.AppendSeconds", "EpochSecondsFormat.AppendString",
	"EpochSecondsFormat.ExclusiveMax", "EpochSecondsFormat.ExclusiveMin", "EpochSecondsFormat.Max",
	"EpochSecondsFormat.MaxDigits", "EpochSecondsFormat.MaxLength", "EpochSecondsFormat.Min",
	"EpochSecondsFormat.MinLength", "EpochSecondsFormat.Parse", "EpochSecondsFormat.ParseBytes",
	"EpochSecondsFormat.ParseRange", "EpochSecondsFormat.ParseSeconds",
	"EpochSecondsFormat.ParseSecondsBytes", "EpochSecondsFormat.ParseSecondsRange",
	"EpochSecondsFormat.ParseString", "EpochSecondsFormat.ParseStringBytes",
	"EpochSecondsFormat.ParseStringRange", "EpochSecondsFormat.TryParse",
	"EpochSecondsFormat.TryParseBytes", "EpochSecondsFormat.TryParseRange",
	"EpochSecondsFormat.TryParseSeconds", "EpochSecondsFormat.TryParseSecondsBytes",
	"EpochSecondsFormat.TryParseSecondsRange", "EpochSecondsFormat.TryParseString",
	"EpochSecondsFormat.TryParseStringBytes", "EpochSecondsFormat.TryParseStringRange",
	"EpochSecondsFormat.Valid", "EpochSecondsFormat.ValidBytes", "EpochSecondsFormat.ValidRange",
	"EpochSecondsFormat.Writable", "EpochSecondsFormat.WritableSeconds",
	"EpochSecondsFormat.WritableString", "EpochSecondsOptions",
	"EpochSecondsOptions.AllowLeadingZeros", "EpochSecondsOptions.ExclusiveMax",
	"EpochSecondsOptions.ExclusiveMin", "EpochSecondsOptions.Max", "EpochSecondsOptions.MaxDigits",
	"EpochSecondsOptions.MaxLength", "EpochSecondsOptions.Min", "EpochSecondsOptions.MinLength",
	"EpochSecondsOptions.ReadRefusal", "EpochSecondsOptions.WriteRefusal",
	"EpochSecondsReadRefusal", "EpochSecondsWriteRefusal", "Field", "FieldDay", "FieldHour",
	"FieldMinute", "FieldMonth", "FieldNanosecond", "FieldOffsetMinutes", "FieldSecond",
	"FieldUnknownOffset", "FieldYear", "Limit", "LimitError", "LimitError.Bound",
	"LimitError.Error", "LimitError.Index", "LimitError.Limit", "LimitFractionLength",
	"LimitMagnitude", "LimitMonthsRange", "NewDate", "NewDateFormat", "NewDateTimeFormat",
	"NewDurationFormat", "NewEpochSecondsFormat", "NewOffsetTime", "NewTimeFormat",
	"NewPeriod", "NewPeriodFormat", "OffsetTime", "OffsetTime.Compare", "OffsetTime.Hour",
	"OffsetTime.MarshalText", "OffsetTime.Minute", "OffsetTime.Nanosecond",
	"OffsetTime.OffsetMinutes", "OffsetTime.Second", "OffsetTime.String",
	"OffsetTime.UnknownOffset", "OffsetTime.UnmarshalText", "TimeFormat",
	"TimeFormat.Append", "TimeFormat.AppendFields", "TimeFormat.AppendString",
	"TimeFormat.ExclusiveMax", "TimeFormat.ExclusiveMin",
	"TimeFormat.FractionDigits", "TimeFormat.Max", "TimeFormat.Min",
	"TimeFormat.Parse", "TimeFormat.ParseBytes", "TimeFormat.ParseRange",
	"TimeFormat.ParseString", "TimeFormat.ParseStringBytes",
	"TimeFormat.ParseStringRange", "TimeFormat.TryParse",
	"TimeFormat.TryParseBytes", "TimeFormat.TryParseRange",
	"TimeFormat.TryParseString", "TimeFormat.TryParseStringBytes",
	"TimeFormat.TryParseStringRange", "TimeFormat.Valid", "TimeFormat.ValidBytes",
	"TimeFormat.ValidRange", "TimeFormat.Writable", "TimeFormat.WritableFields",
	"TimeFormat.WritableString", "TimeFormat.ZReading", "OffsetTimeOptions",
	"OffsetTimeOptions.ExclusiveMax", "OffsetTimeOptions.ExclusiveMin",
	"OffsetTimeOptions.FractionDigits", "OffsetTimeOptions.Max", "OffsetTimeOptions.Min",
	"OffsetTimeOptions.ReadRefusal", "OffsetTimeOptions.WriteRefusal", "OffsetTimeOptions.ZReading",
	"TimeReadRefusal", "TimeWriteRefusal", "ParseDateTimeValue",
	"ParseDateTimeValueBytes", "ParseDateTimeValueRange", "ParseDateValue", "ParseDateValueBytes",
	"ParseDateValueRange", "ParseDurationValue", "ParseDurationValueBytes",
	"ParseDurationValueRange", "ParseEpochSecondsValue", "ParseEpochSecondsValueBytes",
	"ParseEpochSecondsValueRange", "ParseTimeValue", "ParseTimeValueBytes",
	"ParseTimeValueRange", "ParsePeriodValue", "ParsePeriodValueBytes",
	"ParsePeriodValueRange", "ParserError", "Period", "Period.Compare", "Period.MarshalText",
	"Period.Months", "Period.String", "Period.UnmarshalText", "PeriodFormat", "PeriodFormat.Append",
	"PeriodFormat.AppendMonths", "PeriodFormat.AppendString", "PeriodFormat.ExclusiveMax",
	"PeriodFormat.ExclusiveMin", "PeriodFormat.Max", "PeriodFormat.MaxLength", "PeriodFormat.Min",
	"PeriodFormat.MinLength", "PeriodFormat.MultipleOf", "PeriodFormat.Parse",
	"PeriodFormat.ParseBytes", "PeriodFormat.ParseMonths", "PeriodFormat.ParseMonthsBytes",
	"PeriodFormat.ParseMonthsRange", "PeriodFormat.ParseRange", "PeriodFormat.ParseString",
	"PeriodFormat.ParseStringBytes", "PeriodFormat.ParseStringRange", "PeriodFormat.TryParse",
	"PeriodFormat.TryParseBytes", "PeriodFormat.TryParseMonths", "PeriodFormat.TryParseMonthsBytes",
	"PeriodFormat.TryParseMonthsRange", "PeriodFormat.TryParseRange", "PeriodFormat.TryParseString",
	"PeriodFormat.TryParseStringBytes", "PeriodFormat.TryParseStringRange", "PeriodFormat.Valid",
	"PeriodFormat.ValidBytes", "PeriodFormat.ValidRange", "PeriodFormat.Writable",
	"PeriodFormat.WritableMonths", "PeriodFormat.WritableString", "PeriodOptions",
	"PeriodOptions.ExclusiveMax", "PeriodOptions.ExclusiveMin", "PeriodOptions.Max",
	"PeriodOptions.MaxLength", "PeriodOptions.Min", "PeriodOptions.MinLength",
	"PeriodOptions.MultipleOf", "PeriodOptions.ReadRefusal", "PeriodOptions.WriteRefusal",
	"PeriodReadRefusal", "PeriodWriteRefusal", "RangeError", "RangeError.Error", "RangeError.Field",
	"Reason", "ReasonComponent", "ReasonDay", "ReasonDesignator", "ReasonDigit", "ReasonEmpty",
	"ReasonEnd", "ReasonHour", "ReasonLeapSecond", "ReasonMinute", "ReasonMonth", "ReasonOffset",
	"ReasonOffsetHour", "ReasonOffsetMinute", "ReasonOrder", "ReasonSecond", "ReasonSeparator",
	"ReasonTrailing", "StandardDate", "StandardDateTime", "StandardDuration",
	"StandardEpochSeconds", "StandardTime", "StandardPeriod", "SyntaxError",
	"SyntaxError.Error", "SyntaxError.Index", "SyntaxError.Reason", "TextError", "TextError.Error",
	"TextError.Reason", "TextReason", "TextReasonFraction", "TextReasonMagnitude",
	"TextReasonOffsetRange", "TextReasonOffsetSeconds", "TextReasonYear", "TryParseDateTimeValue",
	"TryParseDateTimeValueBytes", "TryParseDateTimeValueRange", "TryParseDateValue",
	"TryParseDateValueBytes", "TryParseDateValueRange", "TryParseDurationValue",
	"TryParseDurationValueBytes", "TryParseDurationValueRange", "TryParseEpochSecondsValue",
	"TryParseEpochSecondsValueBytes", "TryParseEpochSecondsValueRange", "TryParseTimeValue",
	"TryParseTimeValueBytes", "TryParseTimeValueRange", "TryParsePeriodValue",
	"TryParsePeriodValueBytes", "TryParsePeriodValueRange", "UnknownOffset", "ZReading",
	"ZReading.String", "ZReadingRFC3339", "ZReadingRFC9557",
}

func sources(t *testing.T) (*token.FileSet, []*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return fset, files
}

// exported lists the exported names of the package, with the exported methods and fields of its
// types, and says which of them lack a doc comment.
func exported(t *testing.T) (names, undocumented []string) {
	t.Helper()
	_, files := sources(t)
	add := func(name string, documented bool) {
		names = append(names, name)
		if !documented {
			undocumented = append(undocumented, name)
		}
	}
	for _, file := range files {
		if file.Name.Name != "datetime" {
			t.Errorf("the package is %s", file.Name.Name)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				name := d.Name.Name
				if d.Recv != nil {
					typ := d.Recv.List[0].Type
					if star, ok := typ.(*ast.StarExpr); ok {
						typ = star.X
					}
					recv := typ.(*ast.Ident).Name
					if !ast.IsExported(recv) {
						continue
					}
					name = recv + "." + name
				}
				add(name, d.Doc != nil)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						add(s.Name.Name, d.Doc != nil || s.Doc != nil)
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								for _, fn := range field.Names {
									if fn.IsExported() {
										add(s.Name.Name+"."+fn.Name, field.Doc != nil || field.Comment != nil)
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								add(n.Name, d.Doc != nil && !d.Lparen.IsValid() || s.Doc != nil)
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(names)
	return names, undocumented
}

func TestThePublicSurface(t *testing.T) {
	names, undocumented := exported(t)
	if os.Getenv("PRINT_SURFACE") != "" {
		t.Logf("%q", names)
	}
	want := slices.Sorted(slices.Values(wantSurface))
	if !slices.Equal(names, want) {
		t.Errorf("the exported names:\n got %v\nwant %v", names, want)
	}
	if len(undocumented) != 0 {
		t.Errorf("no doc comment: %v", undocumented)
	}
}

// A library's runtime dependencies are of the ltr8 family alone, and this one has one,
// ltr8-unicode-units, so no source imports anything but the standard library and that, and go.mod
// requires it alone.
func TestNoDependency(t *testing.T) {
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range matches {
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			if strings.Contains(first, ".") && path != "ltr8.io/datetime" && path != "ltr8.io/unicode-units" {
				t.Errorf("%s imports %s", name, path)
			}
			if path == "unsafe" && name != "guard_test.go" || path == "reflect" && !strings.HasSuffix(name, "_test.go") {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(mod), "replace") {
		t.Errorf("go.mod replaces a module:\n%s", mod)
	}
	// The one dependency is of the family: ltr8-unicode-units, counted in code points, at 1.0.0 or
	// a later release of it, and it requires nothing outside the family.
	requires := regexp.MustCompile(`(?m)^require\s+(\S+)\s+(\S+)\s*$|^\s+(\S+)\s+(v\S+)\s*$`).FindAllStringSubmatch(string(mod), -1)
	if len(requires) != 1 || requires[0][1] != "ltr8.io/unicode-units" || !strings.HasPrefix(requires[0][2], "v1.") {
		t.Errorf("go.mod requires more than ltr8.io/unicode-units v1:\n%s", mod)
	}
	if !strings.Contains(string(mod), "\ngo 1.26.0\n") {
		t.Errorf("go.mod does not name the oldest Go that the library needs, 1.26.0:\n%s", mod)
	}
	sum, err := os.ReadFile("go.sum")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(sum)), "\n") {
		if !strings.HasPrefix(line, "ltr8.io/unicode-units ") {
			t.Errorf("go.sum holds %q, which is no line of ltr8.io/unicode-units", line)
		}
	}
}
