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

// fieldsOfKind is the fields of the library's value as a case states them.
func fieldsOfKind(kind string) func(v any) (any, error) {
	return func(v any) (any, error) {
		switch kind {
		case "date":
			d, ok := v.(datetime.Date)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a Date", v)
			}
			return map[string]any{"year": d.Year(), "month": int64(d.Month()), "day": int64(d.Day())}, nil
		case "time":
			t, ok := v.(datetime.OffsetTime)
			if !ok {
				return nil, fmt.Errorf("a %T, and not an OffsetTime", v)
			}
			return clockOf(t, t.OffsetMinutes(), t.UnknownOffset()), nil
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
			return map[string]any{"months": int64(p.Months())}, nil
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
	back, err := fieldsOfKind("date-time")(t)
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
		return []Write{{"Append", held, "Writable"}, {"AppendFields", func(f, _ any) ([]any, bool) {
			m := f.(map[string]any)
			return []any{num(m, "year"), int(num(m, "month")), int(num(m, "day"))}, fitsInt(num(m, "month"), num(m, "day"))
		}, "WritableFields"}}
	case "time":
		return []Write{{"Append", held, "Writable"}, {"AppendFields", func(f, _ any) ([]any, bool) {
			m := f.(map[string]any)
			p, ok := clockParts(m)
			if !ok {
				return nil, false
			}
			return []any{p[0], p[1], p[2], p[3], p[4], m["unknown_offset"] == true}, true
		}, "WritableFields"}}
	case "date-time":
		return []Write{{"Append", held, "Writable"}, {"AppendFields", func(f, _ any) ([]any, bool) {
			m := f.(map[string]any)
			p, ok := clockParts(m)
			if !ok || !fitsInt(num(m, "month"), num(m, "day")) {
				return nil, false
			}
			return []any{num(m, "year"), int(num(m, "month")), int(num(m, "day")), p[0], p[1], p[2], p[3], p[4], m["unknown_offset"] == true}, true
		}, "WritableFields"}}
	case "duration":
		return []Write{{"Append", held, "Writable"}, {"AppendNanoseconds", func(f, v any) ([]any, bool) {
			if v == nil {
				return nil, false
			}
			return []any{int64(v.(time.Duration))}, true
		}, "WritableNanoseconds"}}
	case "period":
		return []Write{{"Append", held, "Writable"}, {"AppendMonths", func(f, v any) ([]any, bool) {
			if v == nil {
				return nil, false
			}
			return []any{v.(datetime.Period).Months()}, true
		}, "WritableMonths"}}
	}
	return []Write{{"Append", held, "Writable"}, {"AppendSeconds", func(f, v any) ([]any, bool) {
		t, ok := v.(time.Time)
		if !ok || t.Nanosecond() != 0 {
			return nil, false
		}
		return []any{t.Unix()}, true
	}, "WritableSeconds"}}
}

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
			if read != nil {
				o.ReadRefusal, o.WriteRefusal = read.(datetime.DateReadRefusal), write.(datetime.DateWriteRefusal)
			}
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		case "time":
			o := datetime.OffsetTimeOptions{ZReading: zReadingOf(options), FractionDigits: intOption(options, "fraction_digits")}
			if read != nil {
				o.ReadRefusal, o.WriteRefusal = read.(datetime.TimeReadRefusal), write.(datetime.TimeWriteRefusal)
			}
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		case "date-time":
			o := datetime.DateTimeOptions{ZReading: zReadingOf(options), FractionDigits: intOption(options, "fraction_digits")}
			if read != nil {
				o.ReadRefusal, o.WriteRefusal = read.(datetime.DateTimeReadRefusal), write.(datetime.DateTimeWriteRefusal)
			}
			return o, bounds(kind, options, &o.Min, &o.ExclusiveMin, &o.Max, &o.ExclusiveMax)
		case "duration":
			o := datetime.DurationOptions{MinLength: intOption(options, "min_length"), MaxLength: intOption(options, "max_length"),
				FractionDigits: intOption(options, "fraction_digits")}
			if read != nil {
				o.ReadRefusal, o.WriteRefusal = read.(datetime.DurationReadRefusal), write.(datetime.DurationWriteRefusal)
			}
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
			if read != nil {
				o.ReadRefusal, o.WriteRefusal = read.(datetime.PeriodReadRefusal), write.(datetime.PeriodWriteRefusal)
			}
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
		if read != nil {
			o.ReadRefusal, o.WriteRefusal = read.(datetime.EpochSecondsReadRefusal), write.(datetime.EpochSecondsWriteRefusal)
		}
		return o, nil
	}
}

func handed(method string, h map[string]any) PortRefusal {
	p := PortRefusal{Index: -1, Count: -1}
	at := func(k string) int { n, _ := h[k].(int); return n }
	figure := func(k string) any {
		if n, ok := h[k].(int64); ok {
			return n
		}
		return nil
	}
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
		Fields:         fieldsOfKind(kind),
		Around:         [2]string{"\U0001F40D\xff", "\xfe\U0001F980"},
		AroundOctets:   [2][]byte{[]byte("\xc2\xa7\xff"), []byte("\xfe\xe2\x80\xa0")},
		Continues:      [2]string{"1", "0"},
		Spelling:       spellingOf(kind),
		Unasked:        unasked(kind),
	}
	if epoch {
		fa.AcceptedValue = func(a any) (any, error) {
			return time.Unix(num(a.(map[string]any), "seconds"), 0).In(datetime.UnknownOffset()), nil
		}
		fa.ReadAgain = readAgain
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
			n, ok := map[string]int64{"min": -62167219200, "max": 253402300799}[option]
			return n, ok
		}
		fa.More, fa.MoreRequired = dateTimeOfCount, dateTimeAsked
	}
	return fa
}

func isEpoch(c *Case) bool { return c.Format == "epoch-seconds" }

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
		SetAside: map[string]string{
			"NewDate":       "a maker of a value, which the adapter's Value asks of a case's fields",
			"NewOffsetTime": "the same",
			"NewPeriod":     "the same",
			"DateOf":        "a conversion of a time.Time to its date, which no case states",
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
			"The formats":                       {Why: "its table of the formats, read for their names and held to the listing"},
			"A count of seconds":                {Asks: map[string]int{"UnknownOffset": 31, "DateTimeFormat.Append": 31}},
			"The reading of `Z`":                {Why: "the option z_reading, asked through each case that sets it"},
			"The length of a text":              {Why: "the options of a length, asked through each case that sets them"},
			"The reasons a text is refused for": {Why: "the reasons, read and held to the listing"},
			"The options":                       {Why: "its table of the options, read and held to the listing"},
			"The library's choices":             {Why: "the families of the choices, asked as any family"},
			"The choices":                       {Why: "the choices within families, asked through their cases"},
			"Disputed cases":                    {Why: "no case is disputed, and the reader reads none"},
			"The tools":                         {Why: "the hub's tools, of which the shared tests run the plants"},
		},
	}
}

// The figures at the pin: the cases judged, those each declaration skips, and each entry point's
// questions over them.
var datetimeCounts = Counts{
	Run:     6897,
	Skipped: map[string]int{"MAGNITUDE": 5, "MONTHS_RANGE": 3, capLone: 27},
	Asked: map[string]int{
		"Append(into a full slice)":                                5522,
		"Append(into a full slice) again":                          1278,
		"Append(into room)":                                        5522,
		"Append(into room) again":                                  1278,
		"AppendFields(into a full slice)":                          3403,
		"AppendFields(into a full slice) again":                    752,
		"AppendFields(into room)":                                  3403,
		"AppendFields(into room) again":                            752,
		"AppendMonths(into a full slice)":                          340,
		"AppendMonths(into a full slice) again":                    72,
		"AppendMonths(into room)":                                  340,
		"AppendMonths(into room) again":                            72,
		"AppendNanoseconds(into a full slice)":                     657,
		"AppendNanoseconds(into a full slice) again":               140,
		"AppendNanoseconds(into room)":                             657,
		"AppendNanoseconds(into room) again":                       140,
		"AppendSeconds(into a full slice)":                         1073,
		"AppendSeconds(into a full slice) again":                   314,
		"AppendSeconds(into room)":                                 1073,
		"AppendSeconds(into room) again":                           314,
		"AppendString(into a full slice)":                          15544,
		"AppendString(into room)":                                  15544,
		"DateTimeFormat.Append":                                    31,
		"NewDateFormat":                                            6,
		"NewDateFormat with the reader's refusals":                 6,
		"NewDateTimeFormat":                                        9,
		"NewDateTimeFormat with the reader's refusals":             9,
		"NewDurationFormat":                                        20,
		"NewDurationFormat with the reader's refusals":             20,
		"NewEpochSecondsFormat":                                    36,
		"NewEpochSecondsFormat with the reader's refusals":         36,
		"NewPeriodFormat":                                          17,
		"NewPeriodFormat with the reader's refusals":               17,
		"NewTimeFormat":                                            10,
		"NewTimeFormat with the reader's refusals":                 10,
		"Parse(a string)":                                          17043,
		"ParseBytes(among octets of no UTF-8)":                     17043,
		"ParseBytes(among what it reads)":                          17043,
		"ParseBytes(cut at its end)":                               17043,
		"ParseBytes(whole)":                                        17043,
		"ParseBytes(with room past it)":                            17043,
		"ParseDateTimeValue(a string)":                             3026,
		"ParseDateTimeValueBytes(among octets of no UTF-8)":        3026,
		"ParseDateTimeValueBytes(among what it reads)":             3026,
		"ParseDateTimeValueBytes(cut at its end)":                  3026,
		"ParseDateTimeValueBytes(whole)":                           3026,
		"ParseDateTimeValueBytes(with room past it)":               3026,
		"ParseDateTimeValueRange(among no UTF-8)":                  3026,
		"ParseDateTimeValueRange(among what it reads)":             3026,
		"ParseDateValue(a string)":                                 2494,
		"ParseDateValueBytes(among octets of no UTF-8)":            2494,
		"ParseDateValueBytes(among what it reads)":                 2494,
		"ParseDateValueBytes(cut at its end)":                      2494,
		"ParseDateValueBytes(whole)":                               2494,
		"ParseDateValueBytes(with room past it)":                   2494,
		"ParseDateValueRange(among no UTF-8)":                      2494,
		"ParseDateValueRange(among what it reads)":                 2494,
		"ParseDurationValue(a string)":                             2774,
		"ParseDurationValueBytes(among octets of no UTF-8)":        2774,
		"ParseDurationValueBytes(among what it reads)":             2774,
		"ParseDurationValueBytes(cut at its end)":                  2774,
		"ParseDurationValueBytes(whole)":                           2774,
		"ParseDurationValueBytes(with room past it)":               2774,
		"ParseDurationValueRange(among no UTF-8)":                  2774,
		"ParseDurationValueRange(among what it reads)":             2774,
		"ParseEpochSecondsValue(a string)":                         3272,
		"ParseEpochSecondsValueBytes(among octets of no UTF-8)":    3272,
		"ParseEpochSecondsValueBytes(among what it reads)":         3272,
		"ParseEpochSecondsValueBytes(cut at its end)":              3272,
		"ParseEpochSecondsValueBytes(whole)":                       3272,
		"ParseEpochSecondsValueBytes(with room past it)":           3272,
		"ParseEpochSecondsValueRange(among no UTF-8)":              3272,
		"ParseEpochSecondsValueRange(among what it reads)":         3272,
		"ParseMonths(a string)":                                    1521,
		"ParseMonthsBytes(among octets of no UTF-8)":               1521,
		"ParseMonthsBytes(among what it reads)":                    1521,
		"ParseMonthsBytes(cut at its end)":                         1521,
		"ParseMonthsBytes(whole)":                                  1521,
		"ParseMonthsBytes(with room past it)":                      1521,
		"ParseMonthsRange(among no UTF-8)":                         1521,
		"ParseMonthsRange(among what it reads)":                    1521,
		"ParseNanoseconds(a string)":                               2774,
		"ParseNanosecondsBytes(among octets of no UTF-8)":          2774,
		"ParseNanosecondsBytes(among what it reads)":               2774,
		"ParseNanosecondsBytes(cut at its end)":                    2774,
		"ParseNanosecondsBytes(whole)":                             2774,
		"ParseNanosecondsBytes(with room past it)":                 2774,
		"ParseNanosecondsRange(among no UTF-8)":                    2774,
		"ParseNanosecondsRange(among what it reads)":               2774,
		"ParsePeriodValue(a string)":                               1521,
		"ParsePeriodValueBytes(among octets of no UTF-8)":          1521,
		"ParsePeriodValueBytes(among what it reads)":               1521,
		"ParsePeriodValueBytes(cut at its end)":                    1521,
		"ParsePeriodValueBytes(whole)":                             1521,
		"ParsePeriodValueBytes(with room past it)":                 1521,
		"ParsePeriodValueRange(among no UTF-8)":                    1521,
		"ParsePeriodValueRange(among what it reads)":               1521,
		"ParseRange(among no UTF-8)":                               17043,
		"ParseRange(among what it reads)":                          17043,
		"ParseSeconds(a string)":                                   3272,
		"ParseSecondsBytes(among octets of no UTF-8)":              3272,
		"ParseSecondsBytes(among what it reads)":                   3272,
		"ParseSecondsBytes(cut at its end)":                        3272,
		"ParseSecondsBytes(whole)":                                 3272,
		"ParseSecondsBytes(with room past it)":                     3272,
		"ParseSecondsRange(among no UTF-8)":                        3272,
		"ParseSecondsRange(among what it reads)":                   3272,
		"ParseString(a string)":                                    17043,
		"ParseStringBytes(among octets of no UTF-8)":               17043,
		"ParseStringBytes(among what it reads)":                    17043,
		"ParseStringBytes(cut at its end)":                         17043,
		"ParseStringBytes(whole)":                                  17043,
		"ParseStringBytes(with room past it)":                      17043,
		"ParseStringRange(among no UTF-8)":                         17043,
		"ParseStringRange(among what it reads)":                    17043,
		"ParseTimeValue(a string)":                                 3956,
		"ParseTimeValueBytes(among octets of no UTF-8)":            3956,
		"ParseTimeValueBytes(among what it reads)":                 3956,
		"ParseTimeValueBytes(cut at its end)":                      3956,
		"ParseTimeValueBytes(whole)":                               3956,
		"ParseTimeValueBytes(with room past it)":                   3956,
		"ParseTimeValueRange(among no UTF-8)":                      3956,
		"ParseTimeValueRange(among what it reads)":                 3956,
		"TryParse(a string)":                                       17043,
		"TryParseBytes(among octets of no UTF-8)":                  17043,
		"TryParseBytes(among what it reads)":                       17043,
		"TryParseBytes(cut at its end)":                            17043,
		"TryParseBytes(whole)":                                     17043,
		"TryParseBytes(with room past it)":                         17043,
		"TryParseDateTimeValue(a string)":                          3026,
		"TryParseDateTimeValueBytes(among octets of no UTF-8)":     3026,
		"TryParseDateTimeValueBytes(among what it reads)":          3026,
		"TryParseDateTimeValueBytes(cut at its end)":               3026,
		"TryParseDateTimeValueBytes(whole)":                        3026,
		"TryParseDateTimeValueBytes(with room past it)":            3026,
		"TryParseDateTimeValueRange(among no UTF-8)":               3026,
		"TryParseDateTimeValueRange(among what it reads)":          3026,
		"TryParseDateValue(a string)":                              2494,
		"TryParseDateValueBytes(among octets of no UTF-8)":         2494,
		"TryParseDateValueBytes(among what it reads)":              2494,
		"TryParseDateValueBytes(cut at its end)":                   2494,
		"TryParseDateValueBytes(whole)":                            2494,
		"TryParseDateValueBytes(with room past it)":                2494,
		"TryParseDateValueRange(among no UTF-8)":                   2494,
		"TryParseDateValueRange(among what it reads)":              2494,
		"TryParseDurationValue(a string)":                          2774,
		"TryParseDurationValueBytes(among octets of no UTF-8)":     2774,
		"TryParseDurationValueBytes(among what it reads)":          2774,
		"TryParseDurationValueBytes(cut at its end)":               2774,
		"TryParseDurationValueBytes(whole)":                        2774,
		"TryParseDurationValueBytes(with room past it)":            2774,
		"TryParseDurationValueRange(among no UTF-8)":               2774,
		"TryParseDurationValueRange(among what it reads)":          2774,
		"TryParseEpochSecondsValue(a string)":                      3272,
		"TryParseEpochSecondsValueBytes(among octets of no UTF-8)": 3272,
		"TryParseEpochSecondsValueBytes(among what it reads)":      3272,
		"TryParseEpochSecondsValueBytes(cut at its end)":           3272,
		"TryParseEpochSecondsValueBytes(whole)":                    3272,
		"TryParseEpochSecondsValueBytes(with room past it)":        3272,
		"TryParseEpochSecondsValueRange(among no UTF-8)":           3272,
		"TryParseEpochSecondsValueRange(among what it reads)":      3272,
		"TryParseMonths(a string)":                                 1521,
		"TryParseMonthsBytes(among octets of no UTF-8)":            1521,
		"TryParseMonthsBytes(among what it reads)":                 1521,
		"TryParseMonthsBytes(cut at its end)":                      1521,
		"TryParseMonthsBytes(whole)":                               1521,
		"TryParseMonthsBytes(with room past it)":                   1521,
		"TryParseMonthsRange(among no UTF-8)":                      1521,
		"TryParseMonthsRange(among what it reads)":                 1521,
		"TryParseNanoseconds(a string)":                            2774,
		"TryParseNanosecondsBytes(among octets of no UTF-8)":       2774,
		"TryParseNanosecondsBytes(among what it reads)":            2774,
		"TryParseNanosecondsBytes(cut at its end)":                 2774,
		"TryParseNanosecondsBytes(whole)":                          2774,
		"TryParseNanosecondsBytes(with room past it)":              2774,
		"TryParseNanosecondsRange(among no UTF-8)":                 2774,
		"TryParseNanosecondsRange(among what it reads)":            2774,
		"TryParsePeriodValue(a string)":                            1521,
		"TryParsePeriodValueBytes(among octets of no UTF-8)":       1521,
		"TryParsePeriodValueBytes(among what it reads)":            1521,
		"TryParsePeriodValueBytes(cut at its end)":                 1521,
		"TryParsePeriodValueBytes(whole)":                          1521,
		"TryParsePeriodValueBytes(with room past it)":              1521,
		"TryParsePeriodValueRange(among no UTF-8)":                 1521,
		"TryParsePeriodValueRange(among what it reads)":            1521,
		"TryParseRange(among no UTF-8)":                            17043,
		"TryParseRange(among what it reads)":                       17043,
		"TryParseSeconds(a string)":                                3272,
		"TryParseSecondsBytes(among octets of no UTF-8)":           3272,
		"TryParseSecondsBytes(among what it reads)":                3272,
		"TryParseSecondsBytes(cut at its end)":                     3272,
		"TryParseSecondsBytes(whole)":                              3272,
		"TryParseSecondsBytes(with room past it)":                  3272,
		"TryParseSecondsRange(among no UTF-8)":                     3272,
		"TryParseSecondsRange(among what it reads)":                3272,
		"TryParseString(a string)":                                 17043,
		"TryParseStringBytes(among octets of no UTF-8)":            17043,
		"TryParseStringBytes(among what it reads)":                 17043,
		"TryParseStringBytes(cut at its end)":                      17043,
		"TryParseStringBytes(whole)":                               17043,
		"TryParseStringBytes(with room past it)":                   17043,
		"TryParseStringRange(among no UTF-8)":                      17043,
		"TryParseStringRange(among what it reads)":                 17043,
		"TryParseTimeValue(a string)":                              3956,
		"TryParseTimeValueBytes(among octets of no UTF-8)":         3956,
		"TryParseTimeValueBytes(among what it reads)":              3956,
		"TryParseTimeValueBytes(cut at its end)":                   3956,
		"TryParseTimeValueBytes(whole)":                            3956,
		"TryParseTimeValueBytes(with room past it)":                3956,
		"TryParseTimeValueRange(among no UTF-8)":                   3956,
		"TryParseTimeValueRange(among what it reads)":              3956,
		"UnknownOffset":                                            31,
		"Valid(a string)":                                          17043,
		"ValidBytes(among octets of no UTF-8)":                     17043,
		"ValidBytes(among what it reads)":                          17043,
		"ValidBytes(cut at its end)":                               17043,
		"ValidBytes(whole)":                                        17043,
		"ValidBytes(with room past it)":                            17043,
		"ValidRange(among no UTF-8)":                               17043,
		"ValidRange(among what it reads)":                          17043,
		"Writable":                                                 5522,
		"Writable again":                                           1278,
		"WritableFields":                                           3403,
		"WritableFields again":                                     752,
		"WritableMonths":                                           340,
		"WritableMonths again":                                     72,
		"WritableNanoseconds":                                      657,
		"WritableNanoseconds again":                                140,
		"WritableSeconds":                                          1073,
		"WritableSeconds again":                                    314,
		"WritableString":                                           15544,
		"by NewDateFormat":                                         52678,
		"by NewDateFormat with the reader's refusals":              52678,
		"by NewDateTimeFormat":                                     74118,
		"by NewDateTimeFormat with the reader's refusals":          74118,
		"by NewDurationFormat":                                     77616,
		"by NewDurationFormat with the reader's refusals":          77616,
		"by NewEpochSecondsFormat":                                 106863,
		"by NewEpochSecondsFormat with the reader's refusals":      106863,
		"by NewPeriodFormat":                                       43023,
		"by NewPeriodFormat with the reader's refusals":            43023,
		"by NewTimeFormat":                                         92159,
		"by NewTimeFormat with the reader's refusals":              92159,
		"by StandardDate":                                          47070,
		"by StandardDateTime":                                      39124,
		"by StandardDuration":                                      56532,
		"by StandardEpochSeconds":                                  39960,
		"by StandardPeriod":                                        29838,
		"by StandardTime":                                          57327,
		"read again":                                               772,
		"read again, nothing read":                                 136,
		"read back":                                                1988,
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
