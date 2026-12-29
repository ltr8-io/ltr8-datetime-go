// Package tie_test is a caller that binds a field's type to one read and one write of a format by
// their signatures alone, as a schema-backed serializer does, with no table of names. It uses the
// public surface and nothing else.
package tie_test

import (
	"reflect"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

var (
	errorType = reflect.TypeFor[error]()
	bytesType = reflect.TypeFor[[]byte]()
)

// binding is the read of a whole text, the read of a range and the write of one type.
type binding struct {
	read, readRange, write reflect.Value
}

// bind finds, among the format's methods, the one of each shape for the type: (string) (T, error),
// (string, int, int) (T, error) and ([]byte, T) ([]byte, error). Two of one shape are a fault, and
// so is none.
func bind(t *testing.T, format any, typ reflect.Type) binding {
	t.Helper()
	value := reflect.ValueOf(format)
	shapes := map[string]reflect.Type{
		"read": reflect.FuncOf([]reflect.Type{reflect.TypeFor[string]()}, []reflect.Type{typ, errorType}, false),
		"range": reflect.FuncOf([]reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[int](),
			reflect.TypeFor[int]()}, []reflect.Type{typ, errorType}, false),
		"write": reflect.FuncOf([]reflect.Type{bytesType, typ}, []reflect.Type{bytesType, errorType}, false),
	}
	found := map[string][]reflect.Value{}
	for i := range value.NumMethod() {
		method := value.Method(i)
		for shape, want := range shapes {
			if method.Type() == want {
				found[shape] = append(found[shape], method)
			}
		}
	}
	for shape := range shapes {
		if len(found[shape]) != 1 {
			t.Fatalf("%T, %v: %d methods of the shape %s", format, typ, len(found[shape]), shape)
		}
	}
	return binding{found["read"][0], found["range"][0], found["write"][0]}
}

func call(f reflect.Value, args ...any) (any, error) {
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	out := f.Call(in)
	err, _ := out[1].Interface().(error)
	return out[0].Interface(), err
}

// Each host type of each format binds by shape, and its read, its read of a range and its write
// agree: the text read is written again as the format writes it.
func TestAFieldBindsByShape(t *testing.T) {
	minutes := 90 * time.Minute
	dt, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339})
	if err != nil {
		t.Fatal(err)
	}
	leading, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{AllowLeadingZeros: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		format  any
		typ     reflect.Type
		text    string
		value   any
		written string
	}{
		{datetime.StandardDate, reflect.TypeFor[datetime.Date](), "2026-05-17", nil, "2026-05-17"},
		{datetime.StandardTime, reflect.TypeFor[datetime.OffsetTime](), "10:30:00.50z", nil, "10:30:00.5Z"},
		{datetime.StandardDateTime, reflect.TypeFor[time.Time](), "2026-05-17t10:30:00-00:00", nil, "2026-05-17T10:30:00Z"},
		{dt, reflect.TypeFor[time.Time](), "2026-05-17T10:30:00Z", nil, "2026-05-17T10:30:00Z"},
		{datetime.StandardDuration, reflect.TypeFor[time.Duration](), "PT1H30M", minutes, "PT1H30M"},
		{datetime.StandardDuration, reflect.TypeFor[int64](), "P1DT1S", int64(86401e9), "PT24H1S"},
		{datetime.StandardPeriod, reflect.TypeFor[datetime.Period](), "P18M", datetime.NewPeriod(18), "P1Y6M"},
		{datetime.StandardPeriod, reflect.TypeFor[int32](), "-P1Y", int32(-12), "-P1Y"},
		{datetime.StandardEpochSeconds, reflect.TypeFor[time.Time](), "1779013800", nil, "1779013800"},
		{leading, reflect.TypeFor[int64](), "-007", int64(-7), "-7"},
	} {
		b := bind(t, tc.format, tc.typ)
		got, err := call(b.read, tc.text)
		if err != nil || tc.value != nil && got != tc.value {
			t.Fatalf("%v: read %v, %v", tc.typ, got, err)
		}
		ranged, err := call(b.readRange, "\u00e9"+tc.text+"9", 2, 2+len(tc.text))
		if err != nil || !reflect.DeepEqual(ranged, got) && !sameInstant(ranged, got) {
			t.Fatalf("%v: read of a range %v, %v", tc.typ, ranged, err)
		}
		out, err := call(b.write, []byte(nil), got)
		if err != nil || string(out.([]byte)) != tc.written {
			t.Fatalf("%v: written %q, %v", tc.typ, out, err)
		}
		texts := bind(t, tc.format, reflect.TypeFor[string]())
		same, err := call(texts.read, tc.text)
		if err != nil || same != tc.text {
			t.Fatalf("%v: the text read %q, %v", tc.typ, same, err)
		}
		if _, err := call(texts.read, "x"); err == nil {
			t.Fatalf("%v: the text read takes what the format refuses", tc.typ)
		}
		if out, err := call(texts.write, []byte(nil), tc.text); err != nil || string(out.([]byte)) != tc.text {
			t.Fatalf("%v: the text written %q, %v", tc.typ, out, err)
		}
	}
}

func sameInstant(a, b any) bool {
	x, ok := a.(time.Time)
	y, ok2 := b.(time.Time)
	return ok && ok2 && x.Equal(y) && x.Location() == y.Location()
}

// day is a caller's own type of a date.
type day struct {
	year         int64
	month, dayOf int
}

// A caller's own type binds through the value function, closed over when the binding is made, and
// the write by parts.
func TestACallersTypeBindsThroughTheValueFunction(t *testing.T) {
	format := datetime.StandardDate
	read := func(text string) (day, error) {
		return datetime.ParseDateValue(format, text, func(year int64, month, d int) day { return day{year, month, d} })
	}
	write := func(dst []byte, d day) ([]byte, error) { return format.AppendFields(dst, d.year, d.month, d.dayOf) }
	got, err := read("2024-02-29")
	if err != nil || got != (day{2024, 2, 29}) {
		t.Fatalf("%v, %v", got, err)
	}
	out, err := write(nil, got)
	if err != nil || string(out) != "2024-02-29" {
		t.Fatalf("%q, %v", out, err)
	}
	if _, err := write(nil, day{2023, 2, 29}); err == nil {
		t.Fatal("fields of no date are written")
	}
}
