package datetime_test

import (
	"encoding"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// The surface is what the hub's docs/surface.md lists for the Go and nothing more: what is public
// after 1.0.0 cannot be taken away. A name added here is added to the hub's docs/surface.md too.
var wantSurface = []string{
	"Constraint", "ConstraintError", "ConstraintError.Bound", "ConstraintError.Constraint", "ConstraintError.Error",
	"ConstraintExclusiveMax", "ConstraintExclusiveMin", "ConstraintFractionDigits", "ConstraintMax",
	"ConstraintMaxLength", "ConstraintMin", "ConstraintMinLength", "ConstraintMultipleOf", "Date",
	"Date.Compare", "Date.Day", "Date.In", "Date.MarshalText", "Date.Month", "Date.String",
	"Date.Text", "Date.UnmarshalText", "Date.Year", "DateOf", "DateOptions",
	"DateOptions.ExclusiveMax", "DateOptions.ExclusiveMin", "DateOptions.Max", "DateOptions.Min",
	"DateParser", "DateParser.Parse", "DateParser.Valid", "DateParser.Violation", "DateTimeOptions",
	"DateTimeOptions.ExclusiveMax", "DateTimeOptions.ExclusiveMin",
	"DateTimeOptions.FractionDigits", "DateTimeOptions.Max", "DateTimeOptions.Min",
	"DateTimeParser", "DateTimeParser.Parse", "DateTimeParser.Valid", "DateTimeParser.Violation",
	"DateTimeOptions.ZReading", "DateTimeText", "DateTimeTextAs", "DurationOptions", "DurationOptions.ExclusiveMax",
	"DurationOptions.ExclusiveMin", "DurationOptions.FractionDigits", "DurationOptions.Max",
	"DurationOptions.MaxLength", "DurationOptions.Min", "DurationOptions.MinLength",
	"DurationOptions.MultipleOf", "DurationParser", "DurationParser.Parse", "DurationParser.Valid",
	"DurationParser.Violation", "DurationText", "Field", "FieldDay", "FieldHour", "FieldMinute", "FieldMonth", "FieldNanosecond",
	"FieldOffsetMinutes", "FieldSecond", "FieldUnknownOffset", "FieldYear", "NewDate", "NewDateParser", "NewDateTimeParser",
	"NewDurationParser", "NewOffsetTime", "NewOffsetTimeParser", "NewPeriod", "NewPeriodParser",
	"OffsetTime", "OffsetTime.Compare", "OffsetTime.Hour", "OffsetTime.MarshalText",
	"OffsetTime.Minute", "OffsetTime.Nanosecond", "OffsetTime.OffsetMinutes", "OffsetTime.Second",
	"OffsetTime.String", "OffsetTime.TextAs", "OffsetTime.UnknownOffset", "OffsetTime.UnmarshalText",
	"OffsetTimeOptions", "OffsetTimeOptions.ExclusiveMax", "OffsetTimeOptions.ExclusiveMin",
	"OffsetTimeOptions.FractionDigits", "OffsetTimeOptions.Max", "OffsetTimeOptions.Min",
	"OffsetTimeOptions.ZReading",
	"OffsetTimeParser", "OffsetTimeParser.Parse", "OffsetTimeParser.Valid",
	"OffsetTimeParser.Violation", "ParseDate", "ParseDateTime", "ParseDuration", "SyntaxError",
	"SyntaxError.Error", "SyntaxError.Index", "SyntaxError.Reason", "ParseOffsetTime", "ParsePeriod",
	"Period", "Period.Compare", "Period.MarshalText", "Period.Months", "Period.String",
	"Period.UnmarshalText", "PeriodOptions", "PeriodOptions.ExclusiveMax",
	"PeriodOptions.ExclusiveMin", "PeriodOptions.Max", "PeriodOptions.MaxLength",
	"PeriodOptions.Min", "PeriodOptions.MinLength", "PeriodOptions.MultipleOf", "PeriodParser",
	"PeriodParser.Parse", "PeriodParser.Valid", "PeriodParser.Violation", "RangeError",
	"RangeError.Error", "RangeError.Field", "Limit", "LimitError", "LimitError.Bound", "LimitError.Error", "LimitError.Index",
	"LimitError.Limit", "LimitFractionLength", "LimitMagnitude", "LimitMonthsRange", "ParserError",
	"Reason", "ReasonComponent", "ReasonDay",
	"ReasonDesignator", "ReasonDigit", "ReasonEmpty", "ReasonEnd", "ReasonHour",
	"ReasonLeapSecond", "ReasonMinute", "ReasonMonth", "ReasonOffset", "ReasonOffsetHour", "ReasonOffsetMinute", "ReasonOrder",
	"ReasonSecond", "ReasonSeparator", "ReasonTrailing", "TextError", "TextError.Error",
	"TextError.Reason", "TextReason", "TextReasonMagnitude", "TextReasonOffsetRange",
	"TextReasonOffsetSeconds", "TextReasonYear", "UnknownOffset", "ZReading", "ZReading.String", "ZReadingRFC3339", "ZReadingRFC9557", "ValidDate", "ValidDateTime",
	"ValidDuration", "ValidOffsetTime", "ValidPeriod",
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

// What the signatures are, which compile or do not.
var (
	_ func(string) (datetime.Date, error)                                              = datetime.ParseDate
	_ func(string) bool                                                                = datetime.ValidDate
	_ func(string) (datetime.OffsetTime, error)                                        = datetime.ParseOffsetTime
	_ func(string) bool                                                                = datetime.ValidOffsetTime
	_ func(string) (time.Time, error)                                                  = datetime.ParseDateTime
	_ func(string) bool                                                                = datetime.ValidDateTime
	_ func(string) (time.Duration, error)                                              = datetime.ParseDuration
	_ func(string) bool                                                                = datetime.ValidDuration
	_ func(string) (datetime.Period, error)                                            = datetime.ParsePeriod
	_ func(string) bool                                                                = datetime.ValidPeriod
	_ func(time.Time) (string, error)                                                  = datetime.DateTimeText
	_ func(time.Duration) (string, error)                                              = datetime.DurationText
	_ func(time.Time) datetime.Date                                                    = datetime.DateOf
	_ func(int64, int, int) (datetime.Date, error)                                     = datetime.NewDate
	_ func(int, int, int, int, int, bool) (datetime.OffsetTime, error)                 = datetime.NewOffsetTime
	_ func(int32) datetime.Period                                                      = datetime.NewPeriod
	_ func() *time.Location                                                            = datetime.UnknownOffset
	_ func(datetime.DateOptions) (datetime.DateParser, error)                          = datetime.NewDateParser
	_ func(datetime.OffsetTimeOptions) (datetime.OffsetTimeParser, error)              = datetime.NewOffsetTimeParser
	_ func(datetime.DateTimeOptions) (datetime.DateTimeParser, error)                  = datetime.NewDateTimeParser
	_ func(datetime.DurationOptions) (datetime.DurationParser, error)                  = datetime.NewDurationParser
	_ func(datetime.PeriodOptions) (datetime.PeriodParser, error)                      = datetime.NewPeriodParser
	_ func(datetime.Date) int64                                                        = datetime.Date.Year
	_ func(datetime.Date) int                                                          = datetime.Date.Month
	_ func(datetime.Date) int                                                          = datetime.Date.Day
	_ func(datetime.Date, datetime.Date) int                                           = datetime.Date.Compare
	_ func(datetime.Date, *time.Location) time.Time                                    = datetime.Date.In
	_ func(datetime.Date) (string, error)                                              = datetime.Date.Text
	_ func(datetime.Date) string                                                       = datetime.Date.String
	_ func(datetime.OffsetTime, datetime.OffsetTime) int                               = datetime.OffsetTime.Compare
	_ func(datetime.OffsetTime) int                                                    = datetime.OffsetTime.OffsetMinutes
	_ func(datetime.OffsetTime) bool                                                   = datetime.OffsetTime.UnknownOffset
	_ func(datetime.Period) int32                                                      = datetime.Period.Months
	_ func(datetime.Period, datetime.Period) int                                       = datetime.Period.Compare
	_ func(datetime.DateParser, string) (datetime.Date, error)                         = datetime.DateParser.Parse
	_ func(datetime.DateParser, datetime.Date) (datetime.Constraint, bool)             = datetime.DateParser.Violation
	_ func(datetime.DateTimeParser, time.Time) (datetime.Constraint, bool)             = datetime.DateTimeParser.Violation
	_ func(datetime.DurationParser, time.Duration) (datetime.Constraint, bool)         = datetime.DurationParser.Violation
	_ func(datetime.PeriodParser, datetime.Period) (datetime.Constraint, bool)         = datetime.PeriodParser.Violation
	_ func(datetime.OffsetTimeParser, datetime.OffsetTime) (datetime.Constraint, bool) = datetime.OffsetTimeParser.Violation
	_ encoding.TextMarshaler                                                           = datetime.Date{}
	_ encoding.TextMarshaler                                                           = datetime.OffsetTime{}
	_ encoding.TextMarshaler                                                           = datetime.Period{}
	_ encoding.TextUnmarshaler                                                         = (*datetime.Date)(nil)
	_ encoding.TextUnmarshaler                                                         = (*datetime.OffsetTime)(nil)
	_ encoding.TextUnmarshaler                                                         = (*datetime.Period)(nil)
)

// The surface is held by kind as well as by name: types that are their own and no alias, errors
// that are a pointer's, the fields of each struct exactly, none embedded, UnknownOffset a function
// and no variable that a caller can assign to, and a read that answers its own error unwrapped.
func TestTheKindOfEachName(t *testing.T) {
	const path = "ltr8.io/datetime"
	for _, tc := range []struct {
		typ  reflect.Type
		kind reflect.Kind
		name string
	}{
		{reflect.TypeFor[datetime.Reason](), reflect.String, "Reason"},
		{reflect.TypeFor[datetime.Constraint](), reflect.String, "Constraint"},
		{reflect.TypeFor[datetime.TextReason](), reflect.String, "TextReason"},
		{reflect.TypeFor[datetime.Date](), reflect.Struct, "Date"},
		{reflect.TypeFor[datetime.OffsetTime](), reflect.Struct, "OffsetTime"},
		{reflect.TypeFor[datetime.Period](), reflect.Struct, "Period"},
		{reflect.TypeFor[datetime.DateParser](), reflect.Struct, "DateParser"},
		{reflect.TypeFor[datetime.OffsetTimeParser](), reflect.Struct, "OffsetTimeParser"},
		{reflect.TypeFor[datetime.DateTimeParser](), reflect.Struct, "DateTimeParser"},
		{reflect.TypeFor[datetime.DurationParser](), reflect.Struct, "DurationParser"},
		{reflect.TypeFor[datetime.PeriodParser](), reflect.Struct, "PeriodParser"},
		{reflect.TypeFor[datetime.SyntaxError](), reflect.Struct, "SyntaxError"},
		{reflect.TypeFor[datetime.ConstraintError](), reflect.Struct, "ConstraintError"},
		{reflect.TypeFor[datetime.LimitError](), reflect.Struct, "LimitError"},
		{reflect.TypeFor[datetime.TextError](), reflect.Struct, "TextError"},
		{reflect.TypeFor[datetime.RangeError](), reflect.Struct, "RangeError"},
	} {
		if tc.typ.Kind() != tc.kind || tc.typ.PkgPath() != path || tc.typ.Name() != tc.name {
			t.Errorf("%v is %v, named %q of %q", tc.typ, tc.typ.Kind(), tc.typ.Name(), tc.typ.PkgPath())
		}
	}
	for _, c := range []any{datetime.ReasonDigit, datetime.ReasonSeparator, datetime.ReasonOffset, datetime.ReasonEnd,
		datetime.ReasonTrailing, datetime.ReasonMonth, datetime.ReasonDay, datetime.ReasonHour,
		datetime.ReasonMinute, datetime.ReasonSecond, datetime.ReasonLeapSecond, datetime.ReasonOffsetHour,
		datetime.ReasonOffsetMinute, datetime.ReasonDesignator, datetime.ReasonComponent, datetime.ReasonOrder,
		datetime.ReasonEmpty} {
		if reflect.TypeOf(c) != reflect.TypeFor[datetime.Reason]() {
			t.Errorf("%v is a %T", c, c)
		}
	}
	for _, c := range []any{datetime.ConstraintMinLength, datetime.ConstraintMaxLength, datetime.ConstraintFractionDigits,
		datetime.ConstraintMin, datetime.ConstraintExclusiveMin, datetime.ConstraintMax, datetime.ConstraintExclusiveMax,
		datetime.ConstraintMultipleOf} {
		if reflect.TypeOf(c) != reflect.TypeFor[datetime.Constraint]() {
			t.Errorf("%v is a %T", c, c)
		}
	}
	for _, c := range []any{datetime.TextReasonYear, datetime.TextReasonOffsetSeconds, datetime.TextReasonOffsetRange,
		datetime.TextReasonMagnitude} {
		if reflect.TypeOf(c) != reflect.TypeFor[datetime.TextReason]() {
			t.Errorf("%v is a %T", c, c)
		}
	}
	errorType := reflect.TypeFor[error]()
	for _, value := range []any{datetime.SyntaxError{}, datetime.ConstraintError{}, datetime.LimitError{}, datetime.TextError{}, datetime.RangeError{}} {
		if reflect.TypeOf(value).Implements(errorType) {
			t.Errorf("a %T as a value is an error: only its pointer is", value)
		}
	}
	for _, value := range []any{&datetime.SyntaxError{}, &datetime.ConstraintError{}, &datetime.LimitError{}, &datetime.TextError{}, &datetime.RangeError{}} {
		if !reflect.TypeOf(value).Implements(errorType) {
			t.Errorf("a %T is no error", value)
		}
		if reflect.TypeOf(value).Elem().NumMethod() != 0 {
			t.Errorf("a %T as a value has methods", value)
		}
	}
	type field struct {
		name string
		typ  reflect.Type
	}
	for _, tc := range []struct {
		typ    reflect.Type
		fields []field
	}{
		{reflect.TypeFor[datetime.SyntaxError](), []field{{"Reason", reflect.TypeFor[datetime.Reason]()}, {"Index", reflect.TypeFor[int]()}}},
		{reflect.TypeFor[datetime.ConstraintError](), []field{{"Constraint", reflect.TypeFor[datetime.Constraint]()},
			{"Bound", reflect.TypeFor[int]()}}},
		{reflect.TypeFor[datetime.LimitError](), []field{{"Limit", reflect.TypeFor[datetime.Limit]()},
			{"Bound", reflect.TypeFor[int64]()}, {"Index", reflect.TypeFor[int]()}}},
		{reflect.TypeFor[datetime.TextError](), []field{{"Reason", reflect.TypeFor[datetime.TextReason]()}}},
		{reflect.TypeFor[datetime.RangeError](), []field{{"Field", reflect.TypeFor[datetime.Field]()}}},
		{reflect.TypeFor[datetime.DateOptions](), []field{{"Min", reflect.TypeFor[*datetime.Date]()},
			{"ExclusiveMin", reflect.TypeFor[*datetime.Date]()}, {"Max", reflect.TypeFor[*datetime.Date]()},
			{"ExclusiveMax", reflect.TypeFor[*datetime.Date]()}}},
		{reflect.TypeFor[datetime.OffsetTimeOptions](), []field{{"ZReading", reflect.TypeFor[datetime.ZReading]()},
			{"FractionDigits", reflect.TypeFor[*int]()},
			{"Min", reflect.TypeFor[*datetime.OffsetTime]()}, {"ExclusiveMin", reflect.TypeFor[*datetime.OffsetTime]()},
			{"Max", reflect.TypeFor[*datetime.OffsetTime]()}, {"ExclusiveMax", reflect.TypeFor[*datetime.OffsetTime]()}}},
		{reflect.TypeFor[datetime.DateTimeOptions](), []field{{"ZReading", reflect.TypeFor[datetime.ZReading]()},
			{"FractionDigits", reflect.TypeFor[*int]()},
			{"Min", reflect.TypeFor[*time.Time]()}, {"ExclusiveMin", reflect.TypeFor[*time.Time]()},
			{"Max", reflect.TypeFor[*time.Time]()}, {"ExclusiveMax", reflect.TypeFor[*time.Time]()}}},
		{reflect.TypeFor[datetime.DurationOptions](), []field{{"MinLength", reflect.TypeFor[*int]()},
			{"MaxLength", reflect.TypeFor[*int]()}, {"FractionDigits", reflect.TypeFor[*int]()},
			{"Min", reflect.TypeFor[*time.Duration]()}, {"ExclusiveMin", reflect.TypeFor[*time.Duration]()},
			{"Max", reflect.TypeFor[*time.Duration]()}, {"ExclusiveMax", reflect.TypeFor[*time.Duration]()},
			{"MultipleOf", reflect.TypeFor[*time.Duration]()}}},
		{reflect.TypeFor[datetime.PeriodOptions](), []field{{"MinLength", reflect.TypeFor[*int]()},
			{"MaxLength", reflect.TypeFor[*int]()}, {"Min", reflect.TypeFor[*datetime.Period]()},
			{"ExclusiveMin", reflect.TypeFor[*datetime.Period]()}, {"Max", reflect.TypeFor[*datetime.Period]()},
			{"ExclusiveMax", reflect.TypeFor[*datetime.Period]()}, {"MultipleOf", reflect.TypeFor[*datetime.Period]()}}},
	} {
		// The fields that a caller sees are the ones listed. A private field after them holds a
		// fixed word of the message, which TestErrorsHoldNoText holds to be none of the text.
		var shown []reflect.StructField
		for f := range tc.typ.Fields() {
			if f.IsExported() {
				shown = append(shown, f)
			}
		}
		if len(shown) != len(tc.fields) {
			t.Errorf("%v shows %d fields, want %d", tc.typ, len(shown), len(tc.fields))
			continue
		}
		for i, want := range tc.fields {
			got := shown[i]
			if got.Name != want.name || got.Type != want.typ || got.Anonymous || !got.IsExported() {
				t.Errorf("%v field %d is %s %v, embedded %v", tc.typ, i, got.Name, got.Type, got.Anonymous)
			}
		}
	}
	// A Date, an OffsetTime, a Period and a parser show no field: each is made by a read or by a
	// function, and a field that a caller could set would let it make a value that no read gives.
	for _, typ := range []reflect.Type{reflect.TypeFor[datetime.Date](), reflect.TypeFor[datetime.OffsetTime](),
		reflect.TypeFor[datetime.Period](), reflect.TypeFor[datetime.DateParser](), reflect.TypeFor[datetime.OffsetTimeParser](),
		reflect.TypeFor[datetime.DateTimeParser](), reflect.TypeFor[datetime.DurationParser](),
		reflect.TypeFor[datetime.PeriodParser]()} {
		for field := range typ.Fields() {
			if field.IsExported() || field.Anonymous {
				t.Errorf("%v field %s is exported or embedded", typ, field.Name)
			}
		}
	}
	// A Date, an OffsetTime and a Period hold no pointer, slice or map, so == compares what they
	// say
	// and one is a key of a map. A parser holds none either.
	for _, typ := range []reflect.Type{reflect.TypeFor[datetime.Date](), reflect.TypeFor[datetime.OffsetTime](),
		reflect.TypeFor[datetime.Period](), reflect.TypeFor[datetime.DateParser](), reflect.TypeFor[datetime.OffsetTimeParser](),
		reflect.TypeFor[datetime.DateTimeParser](), reflect.TypeFor[datetime.DurationParser](),
		reflect.TypeFor[datetime.PeriodParser]()} {
		if !typ.Comparable() {
			t.Errorf("%v is not comparable", typ)
		}
	}
	// Each method is on the receiver that the surface says: the value for a value and a parser, and
	// the pointer for an error and for UnmarshalText.
	for _, tc := range []struct {
		typ     reflect.Type
		methods []string
	}{
		{reflect.TypeFor[datetime.Date](), []string{"Compare", "Day", "In", "MarshalText", "Month", "String", "Text", "Year"}},
		{reflect.TypeFor[*datetime.Date](), []string{"Compare", "Day", "In", "MarshalText", "Month", "String", "Text", "UnmarshalText", "Year"}},
		{reflect.TypeFor[datetime.OffsetTime](), []string{"Compare", "Hour", "MarshalText", "Minute", "Nanosecond",
			"OffsetMinutes", "Second", "String", "TextAs", "UnknownOffset"}},
		{reflect.TypeFor[datetime.Period](), []string{"Compare", "MarshalText", "Months", "String"}},
		{reflect.TypeFor[datetime.ZReading](), []string{"String"}},
		{reflect.TypeFor[*datetime.Period](), []string{"Compare", "MarshalText", "Months", "String", "UnmarshalText"}},
		{reflect.TypeFor[datetime.DateParser](), []string{"Parse", "Valid", "Violation"}},
		{reflect.TypeFor[datetime.OffsetTimeParser](), []string{"Parse", "Valid", "Violation"}},
		{reflect.TypeFor[datetime.DateTimeParser](), []string{"Parse", "Valid", "Violation"}},
		{reflect.TypeFor[datetime.DurationParser](), []string{"Parse", "Valid", "Violation"}},
		{reflect.TypeFor[datetime.PeriodParser](), []string{"Parse", "Valid", "Violation"}},
		{reflect.TypeFor[*datetime.SyntaxError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.ConstraintError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.LimitError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.TextError](), []string{"Error"}},
		{reflect.TypeFor[*datetime.RangeError](), []string{"Error"}},
	} {
		var got []string
		for i := range tc.typ.NumMethod() {
			got = append(got, tc.typ.Method(i).Name)
		}
		if !slices.Equal(got, tc.methods) {
			t.Errorf("%v has the methods %v, want %v", tc.typ, got, tc.methods)
		}
	}
	// A read answers its own error and not one that wraps it, as the type of the value itself.
	for name, tc := range map[string]struct {
		err  func() error
		want reflect.Type
	}{
		"ParseDate, a fault":    {func() error { _, err := datetime.ParseDate("a"); return err }, reflect.TypeFor[*datetime.SyntaxError]()},
		"ParseDuration, length": {func() error { _, err := datetime.ParseDuration(strings.Repeat("P", 65)); return err }, reflect.TypeFor[*datetime.ConstraintError]()},
		"NewDate, a range":      {func() error { _, err := datetime.NewDate(1, 13, 1); return err }, reflect.TypeFor[*datetime.RangeError]()},
		"DateTimeText, a year": {func() error {
			_, err := datetime.DateTimeText(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
			return err
		}, reflect.TypeFor[*datetime.TextError]()},
		"a date that reads": {func() error { _, err := datetime.ParseDate("2026-01-01"); return err }, nil},
	} {
		if err := tc.err(); reflect.TypeOf(err) != tc.want {
			t.Errorf("%s answers a %T, want %v", name, err, tc.want)
		}
	}
	// UnknownOffset is a function, so that no caller can assign to it, and it answers one Location
	// every time, which a caller knows by its pointer.
	if datetime.UnknownOffset() != datetime.UnknownOffset() || datetime.UnknownOffset() == nil || datetime.UnknownOffset() == time.UTC {
		t.Error("UnknownOffset is not one Location of its own")
	}
	// The declaration is a function, since a variable of a function type is one that a caller
	// assigns to.
	_, files := sources(t)
	declared := false
	for _, file := range files {
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == "UnknownOffset" {
				declared = true
			}
		}
	}
	if !declared {
		t.Error("UnknownOffset is not declared as a function")
	}
	// A parser is made by a function, and its error is no error of a text.
	if _, err := datetime.NewDurationParser(datetime.DurationOptions{MinLength: new(-1)}); err == nil ||
		reflect.TypeOf(err) == reflect.TypeFor[*datetime.SyntaxError]() ||
		reflect.TypeOf(err) == reflect.TypeFor[*datetime.ConstraintError]() ||
		reflect.TypeOf(err) == reflect.TypeFor[*datetime.LimitError]() {
		t.Errorf("NewDurationParser answers a %T for options of no parser", err)
	}
}
