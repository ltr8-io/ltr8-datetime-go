package hubsuite_test

// The adapter of ltr8-datetime: the one file of the reader that names the library, stating it as
// the shared files ask it (adapter.md of the reader's notes lists what an adapter states).

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"time"

	"ltr8.io/datetime"
)

// The commit of the hub the figures are of, which scripts/fetch-references.sh fetches.
const hubPin = "0f21483cdab1b4b8ec4ce4b2259fd11254526e36"

func isInt(v any) bool  { _, ok := v.(int64); return ok }
func isBool(v any) bool { _, ok := v.(bool); return ok }
func isText(v any) bool { _, ok := v.(string); return ok }

// isCount is a whole number of nanoseconds as a case writes it, in decimal.
func isCount(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	_, ok = new(big.Int).SetString(s, 10)
	return ok
}

func fieldsShape(kinds map[string]Shape) Shape {
	return func(v any) bool {
		m, ok := v.(map[string]any)
		if !ok || len(m) != len(kinds) {
			return false
		}
		for k, shape := range kinds {
			if x, ok := m[k]; !ok || !shape(x) {
				return false
			}
		}
		return true
	}
}

var (
	dateFields  = map[string]Shape{"year": isInt, "month": isInt, "day": isInt}
	clockFields = map[string]Shape{"hour": isInt, "minute": isInt, "second": isInt,
		"nanosecond": isInt, "offset_minutes": isInt, "unknown_offset": isBool}
	boundNames = []string{"min", "exclusive_min", "max", "exclusive_max"}
)

func joined(maps ...map[string]Shape) map[string]Shape {
	out := map[string]Shape{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func reasons(names ...string) map[string]bool {
	out := map[string]bool{}
	for _, n := range names {
		out[n] = true
	}
	return out
}

func joinedReasons(maps ...map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// epochShape is a count read, its text and at times its date-time; or an instant to write.
func epochShape(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	if len(m) == 2 && isInt(m["seconds"]) && isInt(m["nanosecond"]) {
		return true
	}
	dt, has := m["date_time"]
	return (len(m) == 2 || (len(m) == 3 && has && isText(dt))) && isInt(m["seconds"]) && isText(m["text"])
}

func shapes(names []string, shape Shape) map[string]Shape {
	out := map[string]Shape{}
	for _, n := range names {
		out[n] = shape
	}
	return out
}

var (
	dateReasons = reasons("DIGIT", "SEPARATOR", "END", "TRAILING", "MONTH", "DAY")
	timeReasons = reasons("DIGIT", "SEPARATOR", "OFFSET", "END", "TRAILING", "FRACTION_LENGTH",
		"HOUR", "MINUTE", "SECOND", "LEAP_SECOND", "OFFSET_HOUR", "OFFSET_MINUTE")
	spanReasons = reasons("DIGIT", "DESIGNATOR", "COMPONENT", "ORDER", "END", "TRAILING", "EMPTY")
	zShape      = map[string]Shape{"z_reading": func(v any) bool { return v == "rfc9557" || v == "rfc3339" }}
	lengthShape = map[string]Shape{"min_length": isInt, "max_length": isInt}
)

// listing is a format's listing, its constraints its options but those that judge no value.
func listing(value Shape, options map[string]Shape, rs map[string]bool, more func(*Listing)) Listing {
	l := Listing{Options: options, Reasons: rs, Value: value, Writes: true, WritesValue: true}
	for _, n := range sortedKeys(options) {
		if n != "z_reading" && n != "allow_leading_zeros" && n != "max_digits" {
			l.Constraints = append(l.Constraints, n)
		}
	}
	if more != nil {
		more(&l)
	}
	return l
}

var listings = map[string]Listing{
	"date": listing(fieldsShape(dateFields), shapes(boundNames, isText), dateReasons, func(l *Listing) {
		l.WriterReasons = []string{"YEAR"}
	}),
	"time": listing(fieldsShape(clockFields), joined(shapes(boundNames, isText), map[string]Shape{"fraction_digits": isInt}, zShape),
		timeReasons, func(l *Listing) {
			l.Defaults, l.WriterOptions, l.Limits = []string{"z_reading"}, []string{"z_reading"}, []string{"FRACTION_LENGTH"}
		}),
	"date-time": listing(fieldsShape(joined(dateFields, clockFields)), joined(shapes(boundNames, isText), map[string]Shape{"fraction_digits": isInt}, zShape),
		joinedReasons(dateReasons, timeReasons), func(l *Listing) {
			l.Defaults, l.WriterReasons, l.WriterOptions, l.Limits = []string{"z_reading"}, []string{"YEAR"}, []string{"z_reading"}, []string{"FRACTION_LENGTH"}
		}),
	"duration": listing(fieldsShape(map[string]Shape{"nanoseconds": isCount}),
		joined(shapes(boundNames, isText), lengthShape, map[string]Shape{"fraction_digits": isInt, "multiple_of": isText}),
		joinedReasons(spanReasons, reasons("FRACTION_LENGTH", "MAGNITUDE")), func(l *Listing) {
			l.Defaults, l.TextConstraints = []string{"max_length"}, []string{"min_length", "max_length"}
			l.WriterReasons, l.Limits = []string{"MAGNITUDE"}, []string{"FRACTION_LENGTH", "MAGNITUDE"}
		}),
	"period": listing(fieldsShape(map[string]Shape{"months": isInt}),
		joined(shapes(boundNames, isText), lengthShape, map[string]Shape{"multiple_of": isText}),
		joinedReasons(spanReasons, reasons("MONTHS_RANGE")), func(l *Listing) {
			l.Defaults, l.TextConstraints = []string{"max_length"}, []string{"min_length", "max_length"}
			l.WriterReasons, l.Limits = []string{"MONTHS_RANGE"}, []string{"MONTHS_RANGE"}
		}),
	"epoch-seconds": listing(epochShape,
		joined(shapes(boundNames, isInt), lengthShape, map[string]Shape{"allow_leading_zeros": isBool, "max_digits": isInt}),
		reasons("DIGIT"), func(l *Listing) {
			l.Defaults, l.TextConstraints = []string{"min", "max", "max_length"}, []string{"min_length", "max_length"}
			l.WriterReasons, l.DigitBounds = []string{"FRACTION"}, map[string]string{"max_digits": "DIGIT"}
		}),
}

// ── the values ──────────────────────────────────────────────────────────────────────────────

func num(m map[string]any, k string) int64 { n, _ := m[k].(int64); return n }

func location(offset int, unknown bool) *time.Location {
	switch {
	case unknown:
		return datetime.UnknownOffset()
	case offset == 0:
		return time.UTC
	}
	return time.FixedZone("", offset*60)
}

// fitsInt says whether each figure fits a Go int of 32 bits, which a field is on 386.
func fitsInt(ns ...int64) bool {
	for _, n := range ns {
		if n < math.MinInt32 || n > math.MaxInt32 {
			return false
		}
	}
	return true
}

func clockOf(t interface {
	Hour() int
	Minute() int
	Second() int
	Nanosecond() int
}, offset int, unknown bool) map[string]any {
	return map[string]any{"hour": int64(t.Hour()), "minute": int64(t.Minute()), "second": int64(t.Second()),
		"nanosecond": int64(t.Nanosecond()), "offset_minutes": int64(offset), "unknown_offset": unknown}
}

// widest is the writer of every count's canonical text: the text a case states is what it writes.
var widest = must(datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{
	Min: ptr(int64(-999999999999999)), Max: ptr(int64(999999999999999)), MaxLength: ptr(int64(512))}))

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func ptr[T any](v T) *T { return &v }

// askInt and askBool are the answer of an accessor of the library asked through the Asker, which
// counts it: an integer as an int64, and false or 0 where the call fails, which the fields then
// show.
func askInt(ask *Asker, fn any, v any) int64 {
	out, err := ask.Call(fn, v)
	if err != nil || len(out) == 0 {
		return 0
	}
	return reflect.ValueOf(out[0]).Int()
}

func askBool(ask *Asker, fn any, v any) bool {
	out, err := ask.Call(fn, v)
	if err != nil || len(out) == 0 {
		return false
	}
	b, _ := out[0].(bool)
	return b
}

// fieldsOfKind is the fields of the library's value as a case states them.
func fieldsOfKind(kind string) func(v any, ask *Asker) (any, error) {
	return func(v any, ask *Asker) (any, error) {
		switch kind {
		case "date":
			d, ok := v.(datetime.Date)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a Date", v)
			}
			return map[string]any{"year": askInt(ask, datetime.Date.Year, d), "month": askInt(ask, datetime.Date.Month, d),
				"day": askInt(ask, datetime.Date.Day, d)}, nil
		case "time":
			t, ok := v.(datetime.OffsetTime)
			if !ok {
				return nil, fmt.Errorf("a %T, and not an OffsetTime", v)
			}
			return map[string]any{"hour": askInt(ask, datetime.OffsetTime.Hour, t), "minute": askInt(ask, datetime.OffsetTime.Minute, t),
				"second": askInt(ask, datetime.OffsetTime.Second, t), "nanosecond": askInt(ask, datetime.OffsetTime.Nanosecond, t),
				"offset_minutes": askInt(ask, datetime.OffsetTime.OffsetMinutes, t),
				"unknown_offset": askBool(ask, datetime.OffsetTime.UnknownOffset, t)}, nil
		case "date-time":
			t, ok := v.(time.Time)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a time.Time", v)
			}
			_, offset := t.Zone()
			out := clockOf(t, offset/60, t.Location() == datetime.UnknownOffset())
			out["year"], out["month"], out["day"] = int64(t.Year()), int64(t.Month()), int64(t.Day())
			return out, nil
		case "duration":
			d, ok := v.(time.Duration)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a time.Duration", v)
			}
			return map[string]any{"nanoseconds": strconv.FormatInt(int64(d), 10)}, nil
		case "period":
			p, ok := v.(datetime.Period)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a Period", v)
			}
			return map[string]any{"months": askInt(ask, datetime.Period.Months, p)}, nil
		}
		t, ok := v.(time.Time)
		if !ok {
			return nil, fmt.Errorf("a %T, and not a time.Time", v)
		}
		if t.Nanosecond() != 0 || t.Location() != datetime.UnknownOffset() {
			return nil, errors.New("a count read holds a fraction of a second, or an offset known")
		}
		return countFields(t.Unix()), nil
	}
}

func countFields(seconds int64) map[string]any {
	return map[string]any{"seconds": seconds, "text": string(must(widest.AppendSeconds(nil, seconds)))}
}

// valueOfKind is the library's value of a case's value: nil where its type cannot hold it, which
// each write of it then declines and the write of its fields asks.
func valueOfKind(kind string) func(fields any) (any, error) {
	return func(fields any) (any, error) {
		m, _ := fields.(map[string]any)
		switch kind {
		case "date":
			if !fitsInt(num(m, "month"), num(m, "day")) {
				return nil, nil
			}
			d, err := datetime.NewDate(num(m, "year"), int(num(m, "month")), int(num(m, "day")))
			if err != nil {
				return nil, nil
			}
			return d, nil
		case "time":
			parts, ok := clockParts(m)
			if !ok {
				return nil, nil
			}
			t, err := datetime.NewOffsetTime(parts[0], parts[1], parts[2], parts[3], parts[4], m["unknown_offset"] == true)
			if err != nil {
				return nil, nil
			}
			return t, nil
		case "date-time":
			return dateTimeOf(m), nil
		case "duration":
			n, err := strconv.ParseInt(fmt.Sprint(m["nanoseconds"]), 10, 64)
			if err != nil {
				return nil, nil
			}
			return time.Duration(n), nil
		case "period":
			if n := num(m, "months"); n >= math.MinInt32 && n <= math.MaxInt32 {
				return datetime.NewPeriod(int32(n)), nil
			}
			return nil, nil
		}
		if _, ok := m["nanosecond"]; !ok {
			return time.Unix(num(m, "seconds"), 0).In(datetime.UnknownOffset()), nil
		}
		return time.Unix(num(m, "seconds"), num(m, "nanosecond")).In(datetime.UnknownOffset()), nil
	}
}

func clockParts(m map[string]any) ([]int, bool) {
	names := []string{"hour", "minute", "second", "nanosecond", "offset_minutes"}
	out := make([]int, len(names))
	for i, n := range names {
		if !fitsInt(num(m, n)) {
			return nil, false
		}
		out[i] = int(num(m, n))
	}
	return out, true
}

// dateTimeOf is the time.Time of a case's fields, or nil where it holds them not exactly: a field
// out of its range, which time.Date carries into the next, as it carries second 60.
func dateTimeOf(m map[string]any) any {
	parts, ok := clockParts(m)
	if !ok || !fitsInt(num(m, "month"), num(m, "day"), num(m, "year")) || parts[4] <= -1440 || parts[4] >= 1440 {
		return nil
	}
	unknown := m["unknown_offset"] == true
	if unknown && parts[4] != 0 {
		return nil
	}
	t := time.Date(int(num(m, "year")), time.Month(num(m, "month")), int(num(m, "day")), parts[0], parts[1], parts[2], parts[3], location(parts[4], unknown))
	back, err := fieldsOfKind("date-time")(t, nil)
	if err != nil || !sameJSON(back, m) {
		return nil
	}
	return t
}

// ── the reads ───────────────────────────────────────────────────────────────────────────────

// answered marks a value function's answer, which a read through it answers.
type answered struct{}

func valueFunction(kind string) func(calls *Calls) []any {
	return func(calls *Calls) []any {
		record := func(parts ...any) answered { calls.Of = append(calls.Of, parts); return answered{} }
		switch kind {
		case "date":
			return []any{func(year int64, month, day int) any { return record(year, month, day) }}
		case "time":
			return []any{func(hour, minute, second, nanosecond, offset int, unknown bool) any {
				return record(hour, minute, second, nanosecond, offset, unknown)
			}}
		case "date-time":
			return []any{func(year int64, month, day, hour, minute, second, nanosecond, offset int, unknown bool) any {
				return record(year, month, day, hour, minute, second, nanosecond, offset, unknown)
			}}
		case "duration":
			return []any{func(n int64) any { return record(n) }}
		case "period":
			return []any{func(n int32) any { return record(n) }}
		}
		return []any{func(n int64) any { return record(n) }}
	}
}

func asInt(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case int64:
		return x
	}
	return 0
}

// fieldsFromParts is a case's fields of what a value function was handed.
func fieldsFromParts(kind string, parts []any) map[string]any {
	clock := func(p []any) map[string]any {
		return map[string]any{"hour": asInt(p[0]), "minute": asInt(p[1]), "second": asInt(p[2]),
			"nanosecond": asInt(p[3]), "offset_minutes": asInt(p[4]), "unknown_offset": p[5]}
	}
	switch kind {
	case "date":
		return map[string]any{"year": asInt(parts[0]), "month": asInt(parts[1]), "day": asInt(parts[2])}
	case "time":
		return clock(parts)
	case "date-time":
		out := clock(parts[3:])
		out["year"], out["month"], out["day"] = asInt(parts[0]), asInt(parts[1]), asInt(parts[2])
		return out
	case "duration":
		return map[string]any{"nanoseconds": strconv.FormatInt(asInt(parts[0]), 10)}
	case "period":
		return map[string]any{"months": asInt(parts[0])}
	}
	return countFields(asInt(parts[0]))
}

func throughCalls(kind string) func(v any, calls *Calls) (any, error) {
	return func(v any, calls *Calls) (any, error) {
		if _, ok := v.(answered); !ok || len(calls.Of) != 1 {
			return nil, fmt.Errorf("the value function was called %d times", len(calls.Of))
		}
		return fieldsFromParts(kind, calls.Of[0]), nil
	}
}

func throughString(v any, _ *Calls) (any, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	return nil, fmt.Errorf("ParseString answered a %T", v)
}

func asGiven(_ any, text string) any { return text }

// throughCount is a count's answer: an int64 of nanoseconds, an int32 of months, or seconds.
func throughCount(kind string) func(v any, _ *Calls) (any, error) {
	return func(v any, _ *Calls) (any, error) {
		switch n := v.(type) {
		case int64:
			if kind != "period" {
				return fieldsFromParts(kind, []any{n}), nil
			}
		case int32:
			if kind == "period" {
				return fieldsFromParts(kind, []any{n}), nil
			}
		}
		return nil, fmt.Errorf("the count's read answered a %T", v)
	}
}

// noDateTime is a count's answer but its date-time, which More asks of the conversion alone.
func noDateTime(accepted any, _ string) any {
	out := map[string]any{}
	for k, v := range accepted.(map[string]any) {
		if k != "date_time" {
			out[k] = v
		}
	}
	return out
}

var valueFuncs = map[string][2][3]any{
	"date": {{datetime.ParseDateValue[any], datetime.ParseDateValueRange[any], datetime.ParseDateValueBytes[any]},
		{datetime.TryParseDateValue[any], datetime.TryParseDateValueRange[any], datetime.TryParseDateValueBytes[any]}},
	"time": {{datetime.ParseTimeValue[any], datetime.ParseTimeValueRange[any], datetime.ParseTimeValueBytes[any]},
		{datetime.TryParseTimeValue[any], datetime.TryParseTimeValueRange[any], datetime.TryParseTimeValueBytes[any]}},
	"date-time": {{datetime.ParseDateTimeValue[any], datetime.ParseDateTimeValueRange[any], datetime.ParseDateTimeValueBytes[any]},
		{datetime.TryParseDateTimeValue[any], datetime.TryParseDateTimeValueRange[any], datetime.TryParseDateTimeValueBytes[any]}},
	"duration": {{datetime.ParseDurationValue[any], datetime.ParseDurationValueRange[any], datetime.ParseDurationValueBytes[any]},
		{datetime.TryParseDurationValue[any], datetime.TryParseDurationValueRange[any], datetime.TryParseDurationValueBytes[any]}},
	"period": {{datetime.ParsePeriodValue[any], datetime.ParsePeriodValueRange[any], datetime.ParsePeriodValueBytes[any]},
		{datetime.TryParsePeriodValue[any], datetime.TryParsePeriodValueRange[any], datetime.TryParsePeriodValueBytes[any]}},
	"epoch-seconds": {{datetime.ParseEpochSecondsValue[any], datetime.ParseEpochSecondsValueRange[any], datetime.ParseEpochSecondsValueBytes[any]},
		{datetime.TryParseEpochSecondsValue[any], datetime.TryParseEpochSecondsValueRange[any], datetime.TryParseEpochSecondsValueBytes[any]}},
}

var valueFuncNames = map[string]string{"date": "ParseDateValue", "time": "ParseTimeValue",
	"date-time": "ParseDateTimeValue", "duration": "ParseDurationValue", "period": "ParsePeriodValue",
	"epoch-seconds": "ParseEpochSecondsValue"}

func readsOf(kind string) []Read {
	var expected func(any, string) any
	if kind == "epoch-seconds" {
		expected = noDateTime
	}
	value := valueFuncNames[kind]
	funcs := valueFuncs[kind]
	reads := []Read{
		{Name: "Parse", Kind: Raising, Expected: expected},
		{Name: "TryParse", Kind: Quiet, Expected: expected},
		{Name: "Valid", Kind: Whether},
		{Name: "ParseString", Kind: Raising, Answer: throughString, Expected: asGiven},
		{Name: "TryParseString", Kind: Quiet, Answer: throughString, Expected: asGiven},
		{Name: value, Func: funcs[0], Kind: Raising, Extra: valueFunction(kind), Answer: throughCalls(kind), Expected: expected},
		{Name: "Try" + value, Func: funcs[1], Kind: Quiet, Extra: valueFunction(kind), Answer: throughCalls(kind), Expected: expected},
	}
	count := map[string]string{"duration": "Nanoseconds", "period": "Months", "epoch-seconds": "Seconds"}[kind]
	if count != "" {
		reads = append(reads,
			Read{Name: "Parse" + count, Kind: Raising, Answer: throughCount(kind), Expected: expected},
			Read{Name: "TryParse" + count, Kind: Quiet, Answer: throughCount(kind), Expected: expected})
	}
	return reads
}

// ── the writes ──────────────────────────────────────────────────────────────────────────────

func writesOf(kind string) []Write {
	held := func(_ any, v any) ([]any, bool) { return []any{v}, v != nil }
	switch kind {
	case "date":
		return []Write{{"Append", held, "Writable", nil}, {"AppendFields", func(f, _ any) ([]any, bool) {
			m := f.(map[string]any)
			return []any{num(m, "year"), int(num(m, "month")), int(num(m, "day"))}, fitsInt(num(m, "month"), num(m, "day"))
		}, "WritableFields", nil}}
	case "time":
		return []Write{{"Append", held, "Writable", nil}, {"AppendFields", func(f, _ any) ([]any, bool) {
			m := f.(map[string]any)
			p, ok := clockParts(m)
			if !ok {
				return nil, false
			}
			return []any{p[0], p[1], p[2], p[3], p[4], m["unknown_offset"] == true}, true
		}, "WritableFields", nil}}
	case "date-time":
		return []Write{{"Append", held, "Writable", nil}, {"AppendFields", func(f, _ any) ([]any, bool) {
			m := f.(map[string]any)
			p, ok := clockParts(m)
			if !ok || !fitsInt(num(m, "month"), num(m, "day")) {
				return nil, false
			}
			return []any{num(m, "year"), int(num(m, "month")), int(num(m, "day")), p[0], p[1], p[2], p[3], p[4], m["unknown_offset"] == true}, true
		}, "WritableFields", nil}}
	case "duration":
		return []Write{{"Append", held, "Writable", nil}, {"AppendNanoseconds", func(f, v any) ([]any, bool) {
			if v == nil {
				return nil, false
			}
			return []any{int64(v.(time.Duration))}, true
		}, "WritableNanoseconds", nil}}
	case "period":
		return []Write{{"Append", held, "Writable", nil}, {"AppendMonths", func(f, v any) ([]any, bool) {
			if v == nil {
				return nil, false
			}
			return []any{v.(datetime.Period).Months()}, true
		}, "WritableMonths", nil}}
	}
	return []Write{{"Append", held, "Writable", nil}, {"AppendSeconds", func(f, v any) ([]any, bool) {
		t, ok := v.(time.Time)
		if !ok || t.Nanosecond() != 0 {
			return nil, false
		}
		return []any{t.Unix()}, true
	}, "WritableSeconds", nil}}
}

// secondsDecline is the cause AppendSeconds declines a value for: a fraction of a second, which a
// count of whole seconds cannot hold.
var secondsDecline = Decline{Why: "a fraction of a second, which a count of whole seconds cannot hold",
	Of: func(fields, _ any) bool { return num(fields.(map[string]any), "nanosecond") != 0 }}

// ── the formats ─────────────────────────────────────────────────────────────────────────────

var spans = map[string]any{
	"duration": must(datetime.NewDurationFormat(datetime.DurationOptions{MaxLength: ptr(int64(512))})),
	"period":   must(datetime.NewPeriodFormat(datetime.PeriodOptions{MaxLength: ptr(int64(512))})),
}

// boundOf is a bound as the library takes it: the value the text is, read with no option.
func boundOf[T any](kind, text string) (*T, error) {
	var v any
	var err error
	switch kind {
	case "date":
		v, err = datetime.StandardDate.Parse(text)
	case "time":
		v, err = datetime.StandardTime.Parse(text)
	case "date-time":
		v, err = datetime.StandardDateTime.Parse(text)
	case "duration":
		v, err = spans[kind].(*datetime.DurationFormat).Parse(text)
	case "period":
		v, err = spans[kind].(*datetime.PeriodFormat).Parse(text)
	}
	if err != nil {
		return nil, fmt.Errorf("the bound %q is no %s", text, kind)
	}
	t := v.(T)
	return &t, nil
}

// figuresOf is the port's value of an option's figure, as the library holds it and hands it to a
// caller's refusal: a bound or a multiple of a date, a time, a date-time, a duration or a period
// read as the library takes it; an integer option as an int64; and a count's bounds by default.
func figuresOf(kind string) func(string, *Case) (any, bool) {
	return func(option string, c *Case) (any, bool) {
		set, ok := c.Options[option]
		if !ok {
			n, isDefault := epochDefaults[option]
			return n, isDefault && kind == "epoch-seconds"
		}
		if n, isInt := set.(int64); isInt {
			return n, true
		}
		text, isText := set.(string)
		if !isText {
			return nil, false
		}
		switch kind {
		case "date":
			return figureText[datetime.Date](kind, text)
		case "time":
			return figureText[datetime.OffsetTime](kind, text)
		case "date-time":
			return figureText[time.Time](kind, text)
		case "duration":
			return figureText[time.Duration](kind, text)
		case "period":
			return figureText[datetime.Period](kind, text)
		}
		return nil, false
	}
}

func figureText[T any](kind, text string) (any, bool) {
	b, err := boundOf[T](kind, text)
	if err != nil {
		return nil, false
	}
	return *b, true
}

// The bounds a count of seconds holds where no option sets them.
var epochDefaults = map[string]int64{"min": -62167219200, "max": 253402300799}

func zReadingOf(options map[string]any) datetime.ZReading {
	if options["z_reading"] == "rfc3339" {
		return datetime.ZReadingRFC3339
	}
	return datetime.ZReadingRFC9557
}

func intOption(options map[string]any, name string) *int64 {
	if n, ok := options[name].(int64); ok {
		return &n
	}
	return nil
}

// bounds sets each bound the options state, read as the library takes it.
func bounds[T any](kind string, options map[string]any, into ...**T) error {
	for i, name := range boundNames {
		text, ok := options[name].(string)
		if !ok {
			continue
		}
		b, err := boundOf[T](kind, text)
		if err != nil {
			return err
		}
		*into[i] = b
	}
	return nil
}

func optionsOf(kind string) func(map[string]any, *Callers) (any, error) {
	return func(options map[string]any, callers *Callers) (any, error) {
		var read, write any
		if callers != nil {
			read, write = callers.Read, callers.Write
		}
		switch kind {
		case "date":
			o := datetime.DateOptions{}
			o.ReadRefusal, _ = read.(datetime.DateReadRefusal)
			o.WriteRefusal, _ = write.(datetime.DateWriteRefusal)
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		case "time":
			o := datetime.OffsetTimeOptions{ZReading: zReadingOf(options), FractionDigits: intOption(options, "fraction_digits")}
			o.ReadRefusal, _ = read.(datetime.TimeReadRefusal)
			o.WriteRefusal, _ = write.(datetime.TimeWriteRefusal)
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		case "date-time":
			o := datetime.DateTimeOptions{ZReading: zReadingOf(options), FractionDigits: intOption(options, "fraction_digits")}
			o.ReadRefusal, _ = read.(datetime.DateTimeReadRefusal)
			o.WriteRefusal, _ = write.(datetime.DateTimeWriteRefusal)
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		case "duration":
			o := datetime.DurationOptions{MinLength: intOption(options, "min_length"), MaxLength: intOption(options, "max_length"),
				FractionDigits: intOption(options, "fraction_digits")}
			o.ReadRefusal, _ = read.(datetime.DurationReadRefusal)
			o.WriteRefusal, _ = write.(datetime.DurationWriteRefusal)
			if text, ok := options["multiple_of"].(string); ok {
				b, err := boundOf[time.Duration](kind, text)
				if err != nil {
					return nil, err
				}
				o.MultipleOf = b
			}
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		case "period":
			o := datetime.PeriodOptions{MinLength: intOption(options, "min_length"), MaxLength: intOption(options, "max_length")}
			o.ReadRefusal, _ = read.(datetime.PeriodReadRefusal)
			o.WriteRefusal, _ = write.(datetime.PeriodWriteRefusal)
			if text, ok := options["multiple_of"].(string); ok {
				b, err := boundOf[datetime.Period](kind, text)
				if err != nil {
					return nil, err
				}
				o.MultipleOf = b
			}
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		}
		o := datetime.EpochSecondsOptions{AllowLeadingZeros: options["allow_leading_zeros"] == true,
			MinLength: intOption(options, "min_length"), MaxLength: intOption(options, "max_length"),
			MaxDigits: intOption(options, "max_digits"), Min: intOption(options, "min"),
			ExclusiveMin: intOption(options, "exclusive_min"), Max: intOption(options, "max"),
			ExclusiveMax: intOption(options, "exclusive_max")}
		o.ReadRefusal, _ = read.(datetime.EpochSecondsReadRefusal)
		o.WriteRefusal, _ = write.(datetime.EpochSecondsWriteRefusal)
		return o, nil
	}
}

func handed(method string, h map[string]any) PortRefusal {
	p := PortRefusal{Index: -1, Count: -1}
	at := func(k string) int { n, _ := h[k].(int); return n }
	figure := func(k string) any { return h[k] }
	switch method {
	case "Syntax":
		p.Kind, p.Name, p.Index = KindSyntax, fmt.Sprint(h["reason"]), at("index")
	case "MaxDigits":
		p.Kind, p.Name, p.Index, p.Bound = KindSyntax, "DIGIT", at("index"), figure("bound")
	case "Length":
		count, _ := h["count"].(int64)
		p.Kind, p.Name, p.Count, p.Bound = KindConstraint, fmt.Sprint(h["constraint"]), count, figure("bound")
	case "Bound":
		p.Kind, p.Name, p.Bound = KindConstraint, fmt.Sprint(h["constraint"]), figure("bound")
	case "FractionDigits":
		p.Kind, p.Name, p.Bound = KindConstraint, "FractionDigits", figure("bound")
	case "Limit":
		p.Kind, p.Name, p.Index, p.Bound = KindLimit, fmt.Sprint(h["limit"]), at("index"), figure("bound")
	case "Unwritable":
		p.Kind, p.Name = KindUnwritable, fmt.Sprint(h["reason"])
	default:
		p.Kind, p.Name = "no refusal of the library", method
	}
	return p
}

// refusal is the library's refusal as the reader holds it.
func refusal(err error) (PortRefusal, bool) {
	switch e := err.(type) {
	case *datetime.SyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: string(e.Reason), Index: e.Index, Count: -1}, true
	case *datetime.ConstraintError:
		p := PortRefusal{Kind: KindConstraint, Name: string(e.Constraint), Index: -1, Count: e.Count}
		if e.Bound != -1 {
			p.Bound = e.Bound
		}
		return p, true
	case *datetime.LimitError:
		return PortRefusal{Kind: KindLimit, Name: string(e.Limit), Index: e.Index, Count: -1, Bound: e.Bound}, true
	case *datetime.TextError:
		return PortRefusal{Kind: KindUnwritable, Name: string(e.Reason), Index: -1, Count: -1}, true
	}
	return PortRefusal{}, false
}

var refusalTypes = map[Kind]reflect.Type{
	KindSyntax:     reflect.TypeFor[*datetime.SyntaxError](),
	KindConstraint: reflect.TypeFor[*datetime.ConstraintError](),
	KindLimit:      reflect.TypeFor[*datetime.LimitError](),
	KindUnwritable: reflect.TypeFor[*datetime.TextError](),
}

// spellingOf is the text a write would write, as the library spells it with no option on the
// value but z_reading.
func spellingOf(kind string) func(c *Case, fields any) (string, bool) {
	return func(c *Case, fields any) (string, bool) {
		m, _ := fields.(map[string]any)
		if kind == "epoch-seconds" {
			if text, ok := m["text"].(string); ok {
				return text, true
			}
			if num(m, "nanosecond") != 0 {
				return "", false
			}
			return strconv.FormatInt(num(m, "seconds"), 10), true
		}
		v, _ := valueOfKind(kind)(fields)
		if v == nil {
			return "", false
		}
		var out []byte
		var err error
		switch kind {
		case "date":
			out, err = datetime.StandardDate.Append(nil, v.(datetime.Date))
		case "time":
			f := must(datetime.NewTimeFormat(datetime.OffsetTimeOptions{ZReading: zReadingOf(c.Options)}))
			out, err = f.Append(nil, v.(datetime.OffsetTime))
		case "date-time":
			f := must(datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: zReadingOf(c.Options)}))
			out, err = f.Append(nil, v.(time.Time))
		case "duration":
			out, err = spans[kind].(*datetime.DurationFormat).Append(nil, v.(time.Duration))
		case "period":
			out, err = spans[kind].(*datetime.PeriodFormat).Append(nil, v.(datetime.Period))
		}
		return string(out), err == nil
	}
}

// readAgain is a count read again: its bounds left out and the widest put in (The value judged).
func readAgain(options map[string]any) map[string]any {
	out := without(options, boundNames)
	out["min"], out["max"] = int64(-999999999999999), int64(999999999999999)
	return out
}

// dateTimeOfCount is the conversion of a count to a date-time of the unknown offset, where a case
// states it, written by the date-time writer of no option.
func dateTimeOfCount(c *Case, ask *Asker) []string {
	m, _ := c.Accepted.(map[string]any)
	want, ok := m["date_time"]
	if !ok {
		return nil
	}
	got, err := ask.Call(datetime.UnknownOffset)
	if err != nil {
		return []string{"UnknownOffset " + err.Error()}
	}
	t := time.Unix(num(m, "seconds"), 0).In(got[0].(*time.Location))
	got, err = ask.Call((*datetime.DateTimeFormat).Append, datetime.StandardDateTime, []byte(nil), t)
	if err != nil {
		return []string{"the count's date-time: " + err.Error()}
	}
	if e, _ := got[1].(error); e != nil {
		return []string{fmt.Sprintf("the count has no date-time: %T", e)}
	}
	if text := string(got[0].([]byte)); text != want {
		return []string{fmt.Sprintf("the count's date-time is %q, and not %q", text, want)}
	}
	return nil
}

func dateTimeAsked(c *Case) []string {
	if m, ok := c.Accepted.(map[string]any); ok {
		if _, ok := m["date_time"]; ok {
			return []string{"UnknownOffset", "DateTimeFormat.Append"}
		}
	}
	return nil
}

var factories = map[string]any{"date": datetime.NewDateFormat, "time": datetime.NewTimeFormat,
	"date-time": datetime.NewDateTimeFormat, "duration": datetime.NewDurationFormat,
	"period": datetime.NewPeriodFormat, "epoch-seconds": datetime.NewEpochSecondsFormat}

var standards = map[string][2]any{"date": {"StandardDate", datetime.StandardDate},
	"time": {"StandardTime", datetime.StandardTime}, "date-time": {"StandardDateTime", datetime.StandardDateTime},
	"duration": {"StandardDuration", datetime.StandardDuration}, "period": {"StandardPeriod", datetime.StandardPeriod},
	"epoch-seconds": {"StandardEpochSeconds", datetime.StandardEpochSeconds}}

var refusalInterfaces = map[string][2]reflect.Type{
	"date":          {reflect.TypeFor[datetime.DateReadRefusal](), reflect.TypeFor[datetime.DateWriteRefusal]()},
	"time":          {reflect.TypeFor[datetime.TimeReadRefusal](), reflect.TypeFor[datetime.TimeWriteRefusal]()},
	"date-time":     {reflect.TypeFor[datetime.DateTimeReadRefusal](), reflect.TypeFor[datetime.DateTimeWriteRefusal]()},
	"duration":      {reflect.TypeFor[datetime.DurationReadRefusal](), reflect.TypeFor[datetime.DurationWriteRefusal]()},
	"period":        {reflect.TypeFor[datetime.PeriodReadRefusal](), reflect.TypeFor[datetime.PeriodWriteRefusal]()},
	"epoch-seconds": {reflect.TypeFor[datetime.EpochSecondsReadRefusal](), reflect.TypeFor[datetime.EpochSecondsWriteRefusal]()},
}

func callersOf(kind string) func(read, write *Caller) (any, any) {
	return func(r, w *Caller) (any, any) {
		switch kind {
		case "date":
			return callerDateReadRefusal{r}, callerDateWriteRefusal{w}
		case "time":
			return callerTimeReadRefusal{r}, callerTimeWriteRefusal{w}
		case "date-time":
			return callerDateTimeReadRefusal{r}, callerDateTimeWriteRefusal{w}
		case "duration":
			return callerDurationReadRefusal{r}, callerDurationWriteRefusal{w}
		case "period":
			return callerPeriodReadRefusal{r}, callerPeriodWriteRefusal{w}
		}
		return callerEpochSecondsReadRefusal{r}, callerEpochSecondsWriteRefusal{w}
	}
}

// unasked is the methods of a format no question asks: each accessor of an option, which a case
// asks through the format its options make.
func unasked(kind string) map[string]string {
	out := map[string]string{}
	t := reflect.TypeOf(factories[kind]).Out(0)
	for i := range t.NumMethod() {
		name := t.Method(i).Name
		switch name {
		case "Min", "ExclusiveMin", "Max", "ExclusiveMax", "FractionDigits", "ZReading", "MaxLength",
			"MinLength", "MultipleOf", "AllowLeadingZeros", "MaxDigits":
			out[name] = "an accessor of an option, which the format the case's options make holds"
		}
	}
	return out
}

func formatAdapter(kind string) *FormatAdapter {
	epoch := kind == "epoch-seconds"
	fa := &FormatAdapter{
		Listing:        listings[kind],
		Factory:        factories[kind],
		Options:        optionsOf(kind),
		StandardName:   standards[kind][0].(string),
		Standard:       standards[kind][1],
		Reads:          readsOf(kind),
		Writes:         writesOf(kind),
		WriteText:      &WriteText{"AppendString", "WritableString"},
		Refusals:       refusalInterfaces[kind],
		Callers:        callersOf(kind),
		Handed:         handed,
		RefusalTypes:   refusalTypes,
		OptionsRefusal: reflect.TypeOf(errors.New("")),
		Value:          valueOfKind(kind),
		FieldsAsk:      fieldsOfKind(kind),
		Around:         [2]string{"\U0001F40D\xff", "\xfe\U0001F980"},
		AroundOctets:   [2][]byte{[]byte("\xc2\xa7\xff"), []byte("\xfe\xe2\x80\xa0")},
		Continues:      [2]string{"1", "0"},
		Spelling:       spellingOf(kind),
		Figure:         figuresOf(kind),
		HiddenParts:    firstTwo,
		Unasked:        unasked(kind),
	}
	if epoch {
		fa.AcceptedValue = func(a any) (any, error) {
			return time.Unix(num(a.(map[string]any), "seconds"), 0).In(datetime.UnknownOffset()), nil
		}
		fa.ReadAgain = readAgain
		fa.Declines = map[string]Decline{"AppendSeconds": secondsDecline}
		fa.DigitRun = func(option, text string, _ map[string]any) (int64, bool) {
			if option != "max_digits" {
				return 0, false
			}
			if text != "" && text[0] == '-' {
				text = text[1:]
			}
			return int64(len(text)), true
		}
		fa.OptionDefault = func(option string) (int64, bool) {
			n, ok := epochDefaults[option]
			return n, ok
		}
		fa.More, fa.MoreRequired = dateTimeOfCount, dateTimeAsked
		fa.ValueTexts = countTexts
		fa.Aside = &Aside{What: "a count's text that is the figure of an exclusive bound the case sets", Of: isCountText}
	}
	return fa
}

// countTexts is the text of a count's value, where it has one, which the library spells of the
// count, as a text a caller gave, but where it is the figure of an exclusive bound the case sets.
// A count refused at an exclusive bound is that bound, and its refusal holds the option's figure
// as its Bound, so the text and the figure are the same digits by the case's own making. The
// shared reader takes a text of an even count of at least six digits and no "-" as base16 octets,
// holds those octets as a whole, and finds their %x form, which is the decimal text, in the
// refusal's %#v; its exemption of a figure is of the octets and not of their %x form. Four texts
// of the suite collide so: 1659578233, 253402300799, 253402300800 and 300000000000. The same
// condition sets aside the others at an exclusive bound, whose digits are the case's own option
// and lose nothing. The set-aside goes when the shared reader exempts a whole's %x form that is a
// figure.
func countTexts(c *Case, fields any) []string {
	text, has := fields.(map[string]any)["text"].(string)
	if !has {
		return nil
	}
	for _, option := range []string{"exclusive_min", "exclusive_max"} {
		if n, ok := c.Options[option].(int64); ok && strconv.FormatInt(n, 10) == text {
			return nil
		}
	}
	return []string{text}
}

// isCountText is whether a string is the text of a count, an optional "-" and digits.
func isCountText(s string) bool {
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil && s[0] != '+'
}

func isEpoch(c *Case) bool { return c.Format == "epoch-seconds" }

// The reasons of the host's protocols set aside, each with the port's test that holds it.
const (
	orderOf   = "an order of the host's protocol, which no case states; TestOrder"
	stringOf  = "fmt.Stringer, which no case states; TestString"
	marshalOf = "encoding.TextMarshaler, which no case states; TestJSONOfAField"
	readOf    = "encoding.TextUnmarshaler, which no case states; TestUnmarshalTextReadsToTheDefault"
)

// firstTwo is the first two code points of a case's input, which a refusal holds nothing of.
func firstTwo(c *Case) []string { return []string{string(c.Input[:min(2, len(c.Input))])} }

func portAdapter() *Adapter {
	formats := map[string]*FormatAdapter{}
	for kind := range listings {
		formats[kind] = formatAdapter(kind)
	}
	return &Adapter{
		Hub: "ltr8-datetime", Pin: hubPin, Root: "..", Fetched: ".references/hubs/ltr8-datetime",
		Script: "../scripts/fetch-references.sh", Source: "..",
		Formats: formats,
		Counts:  datetimeCounts,
		FieldsAsks: []string{"Date.Year", "Date.Month", "Date.Day", "OffsetTime.Hour", "OffsetTime.Minute",
			"OffsetTime.Second", "OffsetTime.Nanosecond", "OffsetTime.OffsetMinutes", "OffsetTime.UnknownOffset",
			"Period.Months"},
		SetAside: map[string]string{
			"NewDate":       "a maker of a value, which the adapter's Value calls of a case's fields; TestNewDate",
			"NewOffsetTime": "the same; TestNewOffsetTime",
			"NewPeriod":     "the same; TestValuesAreImmutableAndHashAlike",
			"DateOf":        "a conversion of a time.Time to its date, which no case states; TestDateOf",
			// The methods of the values the reads answer that no case asks: each accessor is asked
			// by the adapter's FieldsAsk, and the rest are the host's protocols.
			"Date.In":      "a conversion of a date to a time.Time in a location, which no case states; TestDateIn",
			"Date.Compare": orderOf, "OffsetTime.Compare": orderOf, "Period.Compare": orderOf,
			"Date.String": stringOf, "OffsetTime.String": stringOf, "Period.String": stringOf,
			"Date.MarshalText": marshalOf, "OffsetTime.MarshalText": marshalOf, "Period.MarshalText": marshalOf,
			"Date.UnmarshalText": readOf, "OffsetTime.UnmarshalText": readOf, "Period.UnmarshalText": readOf,
		},
		Refusal: refusal,
		Declared: map[string]string{
			capLone: "a Go string is of bytes, and holds no lone surrogate; the port reads octets",
			"MAGNITUDE": "a time.Duration is a signed 64-bit count of nanoseconds, past which three of " +
				"the values the capability marks are; the port's own test asks that the write refuses -2^63",
			"MONTHS_RANGE": "a Period is a signed 32-bit count of months, which is the range",
		},
		Own: map[string]func(*Case) bool{
			"epoch_seconds": isEpoch,
			"max_digits": func(c *Case) bool {
				_, ok := c.Options["max_digits"]
				return isEpoch(c) && ok
			},
		},
		LimitBounds: func(format, limit string, c *Case) []int64 {
			if limit == "MONTHS_RANGE" && len(c.Input) > 0 && c.Input[0] == '-' {
				return []int64{-(1 << 31)}
			}
			return nil
		},
		Sections: map[string]Section{
			"A count of seconds":    {Asks: map[string]int{"UnknownOffset": 31, "DateTimeFormat.Append": 31}},
			"The reading of `Z`":    {Why: "the option z_reading, asked through each case that sets it"},
			"The length of a text":  {Why: "the options of a length, asked through each case that sets them"},
			"The library's choices": {Why: "the families of the choices, asked as any family"},
			"The choices":           {Why: "the choices within families, asked through their cases"},
			"Disputed cases":        {Why: "no case is disputed, and the reader reads none"},
			"The tools":             {Why: "the hub's tools, of which the shared tests run the plants"},
		},
	}
}

// The figures at the pin: the cases judged, those each declaration skips, and each entry point's
// questions over them.
var datetimeCounts = Counts{
	Run:     6897,
	Skipped: map[string]int{"MAGNITUDE": 5, "MONTHS_RANGE": 3, capLone: 27},
	Asked: map[string]int{
		"Append(into a full slice)":                                      7828,
		"Append(into a full slice) again":                                1914,
		"Append(into room)":                                              7828,
		"Append(into room) again":                                        1914,
		"AppendFields(into a full slice)":                                4795,
		"AppendFields(into a full slice) again":                          1128,
		"AppendFields(into room)":                                        4795,
		"AppendFields(into room) again":                                  1128,
		"AppendMonths(into a full slice)":                                488,
		"AppendMonths(into a full slice) again":                          108,
		"AppendMonths(into room)":                                        488,
		"AppendMonths(into room) again":                                  108,
		"AppendNanoseconds(into a full slice)":                           934,
		"AppendNanoseconds(into a full slice) again":                     210,
		"AppendNanoseconds(into room)":                                   934,
		"AppendNanoseconds(into room) again":                             210,
		"AppendSeconds(into a full slice)":                               1545,
		"AppendSeconds(into a full slice) again":                         468,
		"AppendSeconds(into room)":                                       1545,
		"AppendSeconds(into room) again":                                 468,
		"AppendString(into a full slice)":                                21528,
		"AppendString(into room)":                                        21528,
		"DateTimeFormat.Append":                                          31,
		"NewDateFormat":                                                  6,
		"NewDateFormat with the reader's refusals":                       6,
		"NewDateTimeFormat":                                              9,
		"NewDateTimeFormat with the reader's refusals":                   9,
		"NewDurationFormat":                                              20,
		"NewDurationFormat with the reader's refusals":                   20,
		"NewEpochSecondsFormat":                                          36,
		"NewEpochSecondsFormat with the reader's refusals":               36,
		"NewPeriodFormat":                                                17,
		"NewPeriodFormat with the reader's refusals":                     17,
		"NewTimeFormat":                                                  10,
		"NewTimeFormat with the reader's refusals":                       10,
		"Parse(a string)":                                                23538,
		"ParseBytes(among octets of no UTF-8)":                           23538,
		"ParseBytes(among what it reads)":                                23538,
		"ParseBytes(cut at its end)":                                     23538,
		"ParseBytes(whole)":                                              23538,
		"ParseBytes(with room past it)":                                  23538,
		"ParseDateTimeValue(a string)":                                   4214,
		"ParseDateTimeValueBytes(among octets of no UTF-8)":              4214,
		"ParseDateTimeValueBytes(among what it reads)":                   4214,
		"ParseDateTimeValueBytes(cut at its end)":                        4214,
		"ParseDateTimeValueBytes(whole)":                                 4214,
		"ParseDateTimeValueBytes(with room past it)":                     4214,
		"ParseDateTimeValueRange(among no UTF-8)":                        4214,
		"ParseDateTimeValueRange(among what it reads)":                   4214,
		"ParseDateValue(a string)":                                       3354,
		"ParseDateValueBytes(among octets of no UTF-8)":                  3354,
		"ParseDateValueBytes(among what it reads)":                       3354,
		"ParseDateValueBytes(cut at its end)":                            3354,
		"ParseDateValueBytes(whole)":                                     3354,
		"ParseDateValueBytes(with room past it)":                         3354,
		"ParseDateValueRange(among no UTF-8)":                            3354,
		"ParseDateValueRange(among what it reads)":                       3354,
		"ParseDurationValue(a string)":                                   3786,
		"ParseDurationValueBytes(among octets of no UTF-8)":              3786,
		"ParseDurationValueBytes(among what it reads)":                   3786,
		"ParseDurationValueBytes(cut at its end)":                        3786,
		"ParseDurationValueBytes(whole)":                                 3786,
		"ParseDurationValueBytes(with room past it)":                     3786,
		"ParseDurationValueRange(among no UTF-8)":                        3786,
		"ParseDurationValueRange(among what it reads)":                   3786,
		"ParseEpochSecondsValue(a string)":                               4647,
		"ParseEpochSecondsValueBytes(among octets of no UTF-8)":          4647,
		"ParseEpochSecondsValueBytes(among what it reads)":               4647,
		"ParseEpochSecondsValueBytes(cut at its end)":                    4647,
		"ParseEpochSecondsValueBytes(whole)":                             4647,
		"ParseEpochSecondsValueBytes(with room past it)":                 4647,
		"ParseEpochSecondsValueRange(among no UTF-8)":                    4647,
		"ParseEpochSecondsValueRange(among what it reads)":               4647,
		"ParseMonths(a string)":                                          2083,
		"ParseMonthsBytes(among octets of no UTF-8)":                     2083,
		"ParseMonthsBytes(among what it reads)":                          2083,
		"ParseMonthsBytes(cut at its end)":                               2083,
		"ParseMonthsBytes(whole)":                                        2083,
		"ParseMonthsBytes(with room past it)":                            2083,
		"ParseMonthsRange(among no UTF-8)":                               2083,
		"ParseMonthsRange(among what it reads)":                          2083,
		"ParseNanoseconds(a string)":                                     3786,
		"ParseNanosecondsBytes(among octets of no UTF-8)":                3786,
		"ParseNanosecondsBytes(among what it reads)":                     3786,
		"ParseNanosecondsBytes(cut at its end)":                          3786,
		"ParseNanosecondsBytes(whole)":                                   3786,
		"ParseNanosecondsBytes(with room past it)":                       3786,
		"ParseNanosecondsRange(among no UTF-8)":                          3786,
		"ParseNanosecondsRange(among what it reads)":                     3786,
		"ParsePeriodValue(a string)":                                     2083,
		"ParsePeriodValueBytes(among octets of no UTF-8)":                2083,
		"ParsePeriodValueBytes(among what it reads)":                     2083,
		"ParsePeriodValueBytes(cut at its end)":                          2083,
		"ParsePeriodValueBytes(whole)":                                   2083,
		"ParsePeriodValueBytes(with room past it)":                       2083,
		"ParsePeriodValueRange(among no UTF-8)":                          2083,
		"ParsePeriodValueRange(among what it reads)":                     2083,
		"ParseRange(among no UTF-8)":                                     23538,
		"ParseRange(among what it reads)":                                23538,
		"ParseSeconds(a string)":                                         4647,
		"ParseSecondsBytes(among octets of no UTF-8)":                    4647,
		"ParseSecondsBytes(among what it reads)":                         4647,
		"ParseSecondsBytes(cut at its end)":                              4647,
		"ParseSecondsBytes(whole)":                                       4647,
		"ParseSecondsBytes(with room past it)":                           4647,
		"ParseSecondsRange(among no UTF-8)":                              4647,
		"ParseSecondsRange(among what it reads)":                         4647,
		"ParseString(a string)":                                          23538,
		"ParseStringBytes(among octets of no UTF-8)":                     23538,
		"ParseStringBytes(among what it reads)":                          23538,
		"ParseStringBytes(cut at its end)":                               23538,
		"ParseStringBytes(whole)":                                        23538,
		"ParseStringBytes(with room past it)":                            23538,
		"ParseStringRange(among no UTF-8)":                               23538,
		"ParseStringRange(among what it reads)":                          23538,
		"ParseTimeValue(a string)":                                       5454,
		"ParseTimeValueBytes(among octets of no UTF-8)":                  5454,
		"ParseTimeValueBytes(among what it reads)":                       5454,
		"ParseTimeValueBytes(cut at its end)":                            5454,
		"ParseTimeValueBytes(whole)":                                     5454,
		"ParseTimeValueBytes(with room past it)":                         5454,
		"ParseTimeValueRange(among no UTF-8)":                            5454,
		"ParseTimeValueRange(among what it reads)":                       5454,
		"TryParse(a string)":                                             23538,
		"TryParseBytes(among octets of no UTF-8)":                        23538,
		"TryParseBytes(among what it reads)":                             23538,
		"TryParseBytes(cut at its end)":                                  23538,
		"TryParseBytes(whole)":                                           23538,
		"TryParseBytes(with room past it)":                               23538,
		"TryParseDateTimeValue(a string)":                                4214,
		"TryParseDateTimeValueBytes(among octets of no UTF-8)":           4214,
		"TryParseDateTimeValueBytes(among what it reads)":                4214,
		"TryParseDateTimeValueBytes(cut at its end)":                     4214,
		"TryParseDateTimeValueBytes(whole)":                              4214,
		"TryParseDateTimeValueBytes(with room past it)":                  4214,
		"TryParseDateTimeValueRange(among no UTF-8)":                     4214,
		"TryParseDateTimeValueRange(among what it reads)":                4214,
		"TryParseDateValue(a string)":                                    3354,
		"TryParseDateValueBytes(among octets of no UTF-8)":               3354,
		"TryParseDateValueBytes(among what it reads)":                    3354,
		"TryParseDateValueBytes(cut at its end)":                         3354,
		"TryParseDateValueBytes(whole)":                                  3354,
		"TryParseDateValueBytes(with room past it)":                      3354,
		"TryParseDateValueRange(among no UTF-8)":                         3354,
		"TryParseDateValueRange(among what it reads)":                    3354,
		"TryParseDurationValue(a string)":                                3786,
		"TryParseDurationValueBytes(among octets of no UTF-8)":           3786,
		"TryParseDurationValueBytes(among what it reads)":                3786,
		"TryParseDurationValueBytes(cut at its end)":                     3786,
		"TryParseDurationValueBytes(whole)":                              3786,
		"TryParseDurationValueBytes(with room past it)":                  3786,
		"TryParseDurationValueRange(among no UTF-8)":                     3786,
		"TryParseDurationValueRange(among what it reads)":                3786,
		"TryParseEpochSecondsValue(a string)":                            4647,
		"TryParseEpochSecondsValueBytes(among octets of no UTF-8)":       4647,
		"TryParseEpochSecondsValueBytes(among what it reads)":            4647,
		"TryParseEpochSecondsValueBytes(cut at its end)":                 4647,
		"TryParseEpochSecondsValueBytes(whole)":                          4647,
		"TryParseEpochSecondsValueBytes(with room past it)":              4647,
		"TryParseEpochSecondsValueRange(among no UTF-8)":                 4647,
		"TryParseEpochSecondsValueRange(among what it reads)":            4647,
		"TryParseMonths(a string)":                                       2083,
		"TryParseMonthsBytes(among octets of no UTF-8)":                  2083,
		"TryParseMonthsBytes(among what it reads)":                       2083,
		"TryParseMonthsBytes(cut at its end)":                            2083,
		"TryParseMonthsBytes(whole)":                                     2083,
		"TryParseMonthsBytes(with room past it)":                         2083,
		"TryParseMonthsRange(among no UTF-8)":                            2083,
		"TryParseMonthsRange(among what it reads)":                       2083,
		"TryParseNanoseconds(a string)":                                  3786,
		"TryParseNanosecondsBytes(among octets of no UTF-8)":             3786,
		"TryParseNanosecondsBytes(among what it reads)":                  3786,
		"TryParseNanosecondsBytes(cut at its end)":                       3786,
		"TryParseNanosecondsBytes(whole)":                                3786,
		"TryParseNanosecondsBytes(with room past it)":                    3786,
		"TryParseNanosecondsRange(among no UTF-8)":                       3786,
		"TryParseNanosecondsRange(among what it reads)":                  3786,
		"TryParsePeriodValue(a string)":                                  2083,
		"TryParsePeriodValueBytes(among octets of no UTF-8)":             2083,
		"TryParsePeriodValueBytes(among what it reads)":                  2083,
		"TryParsePeriodValueBytes(cut at its end)":                       2083,
		"TryParsePeriodValueBytes(whole)":                                2083,
		"TryParsePeriodValueBytes(with room past it)":                    2083,
		"TryParsePeriodValueRange(among no UTF-8)":                       2083,
		"TryParsePeriodValueRange(among what it reads)":                  2083,
		"TryParseRange(among no UTF-8)":                                  23538,
		"TryParseRange(among what it reads)":                             23538,
		"TryParseSeconds(a string)":                                      4647,
		"TryParseSecondsBytes(among octets of no UTF-8)":                 4647,
		"TryParseSecondsBytes(among what it reads)":                      4647,
		"TryParseSecondsBytes(cut at its end)":                           4647,
		"TryParseSecondsBytes(whole)":                                    4647,
		"TryParseSecondsBytes(with room past it)":                        4647,
		"TryParseSecondsRange(among no UTF-8)":                           4647,
		"TryParseSecondsRange(among what it reads)":                      4647,
		"TryParseString(a string)":                                       23538,
		"TryParseStringBytes(among octets of no UTF-8)":                  23538,
		"TryParseStringBytes(among what it reads)":                       23538,
		"TryParseStringBytes(cut at its end)":                            23538,
		"TryParseStringBytes(whole)":                                     23538,
		"TryParseStringBytes(with room past it)":                         23538,
		"TryParseStringRange(among no UTF-8)":                            23538,
		"TryParseStringRange(among what it reads)":                       23538,
		"TryParseTimeValue(a string)":                                    5454,
		"TryParseTimeValueBytes(among octets of no UTF-8)":               5454,
		"TryParseTimeValueBytes(among what it reads)":                    5454,
		"TryParseTimeValueBytes(cut at its end)":                         5454,
		"TryParseTimeValueBytes(whole)":                                  5454,
		"TryParseTimeValueBytes(with room past it)":                      5454,
		"TryParseTimeValueRange(among no UTF-8)":                         5454,
		"TryParseTimeValueRange(among what it reads)":                    5454,
		"UnknownOffset":                                                  31,
		"Valid(a string)":                                                23538,
		"ValidBytes(among octets of no UTF-8)":                           23538,
		"ValidBytes(among what it reads)":                                23538,
		"ValidBytes(cut at its end)":                                     23538,
		"ValidBytes(whole)":                                              23538,
		"ValidBytes(with room past it)":                                  23538,
		"ValidRange(among no UTF-8)":                                     23538,
		"ValidRange(among what it reads)":                                23538,
		"Writable":                                                       7828,
		"Writable again":                                                 1914,
		"WritableFields":                                                 4795,
		"WritableFields again":                                           1128,
		"WritableMonths":                                                 488,
		"WritableMonths again":                                           108,
		"WritableNanoseconds":                                            934,
		"WritableNanoseconds again":                                      210,
		"WritableSeconds":                                                1545,
		"WritableSeconds again":                                          468,
		"WritableString":                                                 21528,
		"by NewDateFormat":                                               58698,
		"by NewDateFormat with the reader's refusals":                    58698,
		"by NewDateTimeFormat":                                           82434,
		"by NewDateTimeFormat with the reader's refusals":                82434,
		"by NewDurationFormat":                                           86724,
		"by NewDurationFormat with the reader's refusals":                86724,
		"by NewEpochSecondsFormat":                                       119238,
		"by NewEpochSecondsFormat with the reader's refusals":            119238,
		"by NewPeriodFormat":                                             48081,
		"by NewPeriodFormat with the reader's refusals":                  48081,
		"by NewTimeFormat":                                               102645,
		"by NewTimeFormat with the reader's refusals":                    102645,
		"by StandardDate":                                                52488,
		"by StandardDateTime":                                            43674,
		"by StandardDuration":                                            63282,
		"by StandardEpochSeconds":                                        44658,
		"by StandardPeriod":                                              33411,
		"by StandardTime":                                                64047,
		"read again":                                                     772,
		"read again, nothing read":                                       136,
		"read back":                                                      1988,
		"NewDateFormat with the reader's read refusal alone":             6,
		"NewDateFormat with the reader's write refusal alone":            6,
		"NewDateTimeFormat with the reader's read refusal alone":         9,
		"NewDateTimeFormat with the reader's write refusal alone":        9,
		"NewDurationFormat with the reader's read refusal alone":         20,
		"NewDurationFormat with the reader's write refusal alone":        20,
		"NewEpochSecondsFormat with the reader's read refusal alone":     36,
		"NewEpochSecondsFormat with the reader's write refusal alone":    36,
		"NewPeriodFormat with the reader's read refusal alone":           17,
		"NewPeriodFormat with the reader's write refusal alone":          17,
		"NewTimeFormat with the reader's read refusal alone":             10,
		"NewTimeFormat with the reader's write refusal alone":            10,
		"by NewDateFormat with the reader's read refusal alone":          4518,
		"by NewDateFormat with the reader's write refusal alone":         54180,
		"by NewDateTimeFormat with the reader's read refusal alone":      7590,
		"by NewDateTimeFormat with the reader's write refusal alone":     74844,
		"by NewDurationFormat with the reader's read refusal alone":      4752,
		"by NewDurationFormat with the reader's write refusal alone":     81972,
		"by NewEpochSecondsFormat with the reader's read refusal alone":  7863,
		"by NewEpochSecondsFormat with the reader's write refusal alone": 111375,
		"by NewPeriodFormat with the reader's read refusal alone":        2559,
		"by NewPeriodFormat with the reader's write refusal alone":       45522,
		"by NewTimeFormat with the reader's read refusal alone":          8271,
		"by NewTimeFormat with the reader's write refusal alone":         94374,
		"ParseDateTimeValueRange(among characters past U+FFFF)":          4214,
		"ParseDateValueRange(among characters past U+FFFF)":              3354,
		"ParseDurationValueRange(among characters past U+FFFF)":          3786,
		"ParseEpochSecondsValueRange(among characters past U+FFFF)":      4647,
		"ParseMonthsRange(among characters past U+FFFF)":                 2083,
		"ParseNanosecondsRange(among characters past U+FFFF)":            3786,
		"ParsePeriodValueRange(among characters past U+FFFF)":            2083,
		"ParseRange(among characters past U+FFFF)":                       23538,
		"ParseSecondsRange(among characters past U+FFFF)":                4647,
		"ParseStringRange(among characters past U+FFFF)":                 23538,
		"ParseTimeValueRange(among characters past U+FFFF)":              5454,
		"TryParseDateTimeValueRange(among characters past U+FFFF)":       4214,
		"TryParseDateValueRange(among characters past U+FFFF)":           3354,
		"TryParseDurationValueRange(among characters past U+FFFF)":       3786,
		"TryParseEpochSecondsValueRange(among characters past U+FFFF)":   4647,
		"TryParseMonthsRange(among characters past U+FFFF)":              2083,
		"TryParseNanosecondsRange(among characters past U+FFFF)":         3786,
		"TryParsePeriodValueRange(among characters past U+FFFF)":         2083,
		"TryParseRange(among characters past U+FFFF)":                    23538,
		"TryParseSecondsRange(among characters past U+FFFF)":             4647,
		"TryParseStringRange(among characters past U+FFFF)":              23538,
		"TryParseTimeValueRange(among characters past U+FFFF)":           5454,
		"ValidRange(among characters past U+FFFF)":                       23538,
		"Date.Day":                 33996,
		"Date.Month":               33996,
		"Date.Year":                33996,
		"OffsetTime.Hour":          45096,
		"OffsetTime.Minute":        45096,
		"OffsetTime.Nanosecond":    45096,
		"OffsetTime.OffsetMinutes": 45096,
		"OffsetTime.Second":        45096,
		"OffsetTime.UnknownOffset": 45096,
		"Period.Months":            11106,
	},
}

type callerDateReadRefusal struct{ c *Caller }

func (r callerDateReadRefusal) Syntax(text string, from, to int, f *datetime.DateFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerDateReadRefusal) Bound(text string, from, to int, f *datetime.DateFormat, constraint datetime.Constraint, bound datetime.Date) error {
	return r.c.Call("Bound", text, from, to, f, constraint, bound)
}

type callerDateWriteRefusal struct{ c *Caller }

func (r callerDateWriteRefusal) Syntax(text string, f *datetime.DateFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerDateWriteRefusal) Bound(text string, f *datetime.DateFormat, constraint datetime.Constraint, bound datetime.Date) error {
	return r.c.Call("Bound", text, f, constraint, bound)
}

func (r callerDateWriteRefusal) Unwritable(f *datetime.DateFormat, reason datetime.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerDateTimeReadRefusal struct{ c *Caller }

func (r callerDateTimeReadRefusal) Syntax(text string, from, to int, f *datetime.DateTimeFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerDateTimeReadRefusal) Limit(text string, from, to int, f *datetime.DateTimeFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, from, to, f, limit, bound, index)
}

func (r callerDateTimeReadRefusal) FractionDigits(text string, from, to int, f *datetime.DateTimeFormat, bound int64) error {
	return r.c.Call("FractionDigits", text, from, to, f, bound)
}

func (r callerDateTimeReadRefusal) Bound(text string, from, to int, f *datetime.DateTimeFormat, constraint datetime.Constraint, bound time.Time) error {
	return r.c.Call("Bound", text, from, to, f, constraint, bound)
}

type callerDateTimeWriteRefusal struct{ c *Caller }

func (r callerDateTimeWriteRefusal) Syntax(text string, f *datetime.DateTimeFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerDateTimeWriteRefusal) Limit(text string, f *datetime.DateTimeFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, f, limit, bound, index)
}

func (r callerDateTimeWriteRefusal) FractionDigits(text string, f *datetime.DateTimeFormat, bound int64) error {
	return r.c.Call("FractionDigits", text, f, bound)
}

func (r callerDateTimeWriteRefusal) Bound(text string, f *datetime.DateTimeFormat, constraint datetime.Constraint, bound time.Time) error {
	return r.c.Call("Bound", text, f, constraint, bound)
}

func (r callerDateTimeWriteRefusal) Unwritable(f *datetime.DateTimeFormat, reason datetime.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerDurationReadRefusal struct{ c *Caller }

func (r callerDurationReadRefusal) Syntax(text string, from, to int, f *datetime.DurationFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerDurationReadRefusal) Length(text string, from, to int, f *datetime.DurationFormat, constraint datetime.Constraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

func (r callerDurationReadRefusal) Limit(text string, from, to int, f *datetime.DurationFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, from, to, f, limit, bound, index)
}

func (r callerDurationReadRefusal) FractionDigits(text string, from, to int, f *datetime.DurationFormat, bound int64) error {
	return r.c.Call("FractionDigits", text, from, to, f, bound)
}

func (r callerDurationReadRefusal) Bound(text string, from, to int, f *datetime.DurationFormat, constraint datetime.Constraint, bound time.Duration) error {
	return r.c.Call("Bound", text, from, to, f, constraint, bound)
}

type callerDurationWriteRefusal struct{ c *Caller }

func (r callerDurationWriteRefusal) Syntax(text string, f *datetime.DurationFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerDurationWriteRefusal) Length(f *datetime.DurationFormat, constraint datetime.Constraint, count, bound int64) error {
	return r.c.Call("Length", f, constraint, count, bound)
}

func (r callerDurationWriteRefusal) Limit(text string, f *datetime.DurationFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, f, limit, bound, index)
}

func (r callerDurationWriteRefusal) FractionDigits(text string, f *datetime.DurationFormat, bound int64) error {
	return r.c.Call("FractionDigits", text, f, bound)
}

func (r callerDurationWriteRefusal) Bound(text string, f *datetime.DurationFormat, constraint datetime.Constraint, bound time.Duration) error {
	return r.c.Call("Bound", text, f, constraint, bound)
}

func (r callerDurationWriteRefusal) Unwritable(f *datetime.DurationFormat, reason datetime.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerEpochSecondsReadRefusal struct{ c *Caller }

func (r callerEpochSecondsReadRefusal) Syntax(text string, from, to int, f *datetime.EpochSecondsFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerEpochSecondsReadRefusal) MaxDigits(text string, from, to int, f *datetime.EpochSecondsFormat, bound int64, index int) error {
	return r.c.Call("MaxDigits", text, from, to, f, bound, index)
}

func (r callerEpochSecondsReadRefusal) Length(text string, from, to int, f *datetime.EpochSecondsFormat, constraint datetime.Constraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

func (r callerEpochSecondsReadRefusal) Bound(text string, from, to int, f *datetime.EpochSecondsFormat, constraint datetime.Constraint, bound int64) error {
	return r.c.Call("Bound", text, from, to, f, constraint, bound)
}

type callerEpochSecondsWriteRefusal struct{ c *Caller }

func (r callerEpochSecondsWriteRefusal) Syntax(text string, f *datetime.EpochSecondsFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerEpochSecondsWriteRefusal) MaxDigits(text string, f *datetime.EpochSecondsFormat, bound int64, index int) error {
	return r.c.Call("MaxDigits", text, f, bound, index)
}

func (r callerEpochSecondsWriteRefusal) Length(f *datetime.EpochSecondsFormat, constraint datetime.Constraint, count, bound int64) error {
	return r.c.Call("Length", f, constraint, count, bound)
}

func (r callerEpochSecondsWriteRefusal) Bound(text string, f *datetime.EpochSecondsFormat, constraint datetime.Constraint, bound int64) error {
	return r.c.Call("Bound", text, f, constraint, bound)
}

func (r callerEpochSecondsWriteRefusal) Unwritable(f *datetime.EpochSecondsFormat, reason datetime.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerPeriodReadRefusal struct{ c *Caller }

func (r callerPeriodReadRefusal) Syntax(text string, from, to int, f *datetime.PeriodFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerPeriodReadRefusal) Length(text string, from, to int, f *datetime.PeriodFormat, constraint datetime.Constraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

func (r callerPeriodReadRefusal) Limit(text string, from, to int, f *datetime.PeriodFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, from, to, f, limit, bound, index)
}

func (r callerPeriodReadRefusal) Bound(text string, from, to int, f *datetime.PeriodFormat, constraint datetime.Constraint, bound datetime.Period) error {
	return r.c.Call("Bound", text, from, to, f, constraint, bound)
}

type callerPeriodWriteRefusal struct{ c *Caller }

func (r callerPeriodWriteRefusal) Syntax(text string, f *datetime.PeriodFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerPeriodWriteRefusal) Length(f *datetime.PeriodFormat, constraint datetime.Constraint, count, bound int64) error {
	return r.c.Call("Length", f, constraint, count, bound)
}

func (r callerPeriodWriteRefusal) Limit(text string, f *datetime.PeriodFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, f, limit, bound, index)
}

func (r callerPeriodWriteRefusal) Bound(text string, f *datetime.PeriodFormat, constraint datetime.Constraint, bound datetime.Period) error {
	return r.c.Call("Bound", text, f, constraint, bound)
}

type callerTimeReadRefusal struct{ c *Caller }

func (r callerTimeReadRefusal) Syntax(text string, from, to int, f *datetime.TimeFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerTimeReadRefusal) Limit(text string, from, to int, f *datetime.TimeFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, from, to, f, limit, bound, index)
}

func (r callerTimeReadRefusal) FractionDigits(text string, from, to int, f *datetime.TimeFormat, bound int64) error {
	return r.c.Call("FractionDigits", text, from, to, f, bound)
}

func (r callerTimeReadRefusal) Bound(text string, from, to int, f *datetime.TimeFormat, constraint datetime.Constraint, bound datetime.OffsetTime) error {
	return r.c.Call("Bound", text, from, to, f, constraint, bound)
}

type callerTimeWriteRefusal struct{ c *Caller }

func (r callerTimeWriteRefusal) Syntax(text string, f *datetime.TimeFormat, reason datetime.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerTimeWriteRefusal) Limit(text string, f *datetime.TimeFormat, limit datetime.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, f, limit, bound, index)
}

func (r callerTimeWriteRefusal) FractionDigits(text string, f *datetime.TimeFormat, bound int64) error {
	return r.c.Call("FractionDigits", text, f, bound)
}

func (r callerTimeWriteRefusal) Bound(text string, f *datetime.TimeFormat, constraint datetime.Constraint, bound datetime.OffsetTime) error {
	return r.c.Call("Bound", text, f, constraint, bound)
}
