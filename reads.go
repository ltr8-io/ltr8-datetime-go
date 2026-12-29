package datetime

import "time"

// The reads of every format, which are the same fifteen of each: a whole text, a range of one and
// a range of octets, by Parse, TryParse, ParseString, TryParseString and Valid, and a narrower read
// in the same forms where a format answers a second host type. The read by a value function is a
// function of the package, since a method takes no type parameter in the Go that go.mod admits.

// ---- the reads of a date ----
func parseDate[T text](f *DateFormat, text T, from, to int) (Date, error) {
	r, j := judgeDate(f, ranged(text, from, to))
	if !j.ok() {
		return Date{}, refuseDateRead(f, text, from, to, j)
	}
	return Date{year: int64(r.year), month: uint8(r.month - 1), day: uint8(r.day - 1)}, nil
}

func tryParseDate[T text](f *DateFormat, text T, from, to int) (Date, bool) {
	r, j := judgeDate(f, ranged(text, from, to))
	if !j.ok() {
		return Date{}, false
	}
	return Date{year: int64(r.year), month: uint8(r.month - 1), day: uint8(r.day - 1)}, true
}
func parseDateString[T text](f *DateFormat, text T, from, to int) (string, error) {
	part := ranged(text, from, to)
	if _, j := judgeDate(f, part); !j.ok() {
		return "", refuseDateRead(f, text, from, to, j)
	}
	return whole(part), nil
}

func tryParseDateString[T text](f *DateFormat, text T, from, to int) (string, bool) {
	part := ranged(text, from, to)
	if _, j := judgeDate(f, part); !j.ok() {
		return "", false
	}
	return whole(part), true
}

func validDate[T text](f *DateFormat, part T) bool {
	_, j := judgeDate(f, part)
	return j.ok()
}

// Parse reads text as RFC 3339 section 5.6 writes a full-date, "YYYY-MM-DD", with the day that the
// month has in the proleptic Gregorian calendar, whose year 0000 is a leap year, and holds the date
// to the format's bounds. A text that is no date is refused for the first fault from the left, the
// form before the fields, and a date that a bound refuses by the first of Min, ExclusiveMin, Max
// and ExclusiveMax that it breaks. The refusal is the format's DateReadRefusal's, by default a
// [*SyntaxError] or a [*ConstraintError], and the Date beside it is the zero one.
//
// The text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them. A character beyond ASCII is refused where it stands. No more than 10 octets are read,
// whatever the length of the text.
func (f *DateFormat) Parse(text string) (Date, error) { return parseDate(f, text, 0, len(text)) }

// ParseRange reads text[from:to] as [DateFormat.Parse] reads a text. An index of a refusal counts
// from the start of text, and not from from. A range out of order or past len(text) panics, with
// the library's message.
func (f *DateFormat) ParseRange(text string, from, to int) (Date, error) {
	return parseDate(f, text, from, to)
}

// ParseBytes reads text[from:to] as [DateFormat.Parse] reads a text. It judges the octets where
// they are, with no copy, and an index counts octets from the start of text. A range out of order
// or past len(text) panics, though it be within cap(text).
func (f *DateFormat) ParseBytes(text []byte, from, to int) (Date, error) {
	return parseDate(f, text, from, to)
}

// TryParse reads text as [DateFormat.Parse] does, and answers false where Parse refuses, with the
// value Parse answers beside a refusal. It calls no refusal and makes no error.
func (f *DateFormat) TryParse(text string) (Date, bool) {
	return tryParseDate(f, text, 0,
		len(text))
}

// TryParseRange reads text[from:to] as [DateFormat.ParseRange] does, and answers false where it
// refuses.
func (f *DateFormat) TryParseRange(text string, from, to int) (Date, bool) {
	return tryParseDate(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [DateFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *DateFormat) TryParseBytes(text []byte, from, to int) (Date, bool) {
	return tryParseDate(f, text, from, to)
}

// ParseString reads text as [DateFormat.Parse] does, judged by every option alike, and answers the
// text as it was given, the same string.
func (f *DateFormat) ParseString(text string) (string, error) {
	return parseDateString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [DateFormat.ParseString] does, and answers that slice of
// the text.
func (f *DateFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseDateString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [DateFormat.ParseString] does, and answers its octets as
// a new string.
func (f *DateFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseDateString(f, text, from, to)
}

// TryParseString reads text as [DateFormat.ParseString] does, and answers false where it refuses.
func (f *DateFormat) TryParseString(text string) (string, bool) {
	return tryParseDateString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [DateFormat.ParseStringRange] does, and answers false
// where it refuses.
func (f *DateFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseDateString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [DateFormat.ParseStringBytes] does, and answers false
// where it refuses.
func (f *DateFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseDateString(f, text, from, to)
}

// Valid reports whether [DateFormat.Parse] reads text. It allocates nothing and calls no refusal,
// for a text that is refused as for one that is read.
func (f *DateFormat) Valid(text string) bool { return validDate(f, text) }

// ValidRange reports whether [DateFormat.ParseRange] reads text[from:to].
func (f *DateFormat) ValidRange(text string, from, to int) bool {
	return validDate(f,
		ranged(text, from, to))
}

// ValidBytes reports whether [DateFormat.ParseBytes] reads text[from:to].
func (f *DateFormat) ValidBytes(text []byte, from, to int) bool {
	return validDate(f,
		ranged(text, from, to))
}

func parseDateValue[T text, V any](f *DateFormat, text T, from, to int, value func(year int64,
	month, day int) V) (V, error) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeDate(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, refuseDateRead(f, text, from, to, j)
	}
	return value(int64(r.year), r.month, r.day), nil
}

func tryParseDateValue[T text, V any](f *DateFormat, text T, from, to int, value func(year int64,
	month, day int) V) (V, bool) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeDate(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(int64(r.year), r.month, r.day), true
}

// ParseDateValue reads text as [DateFormat.Parse] does, and answers what the value function makes
// of the year, the month 1 to 12 and the day, as [NewDate] takes them. The function is called once,
// after the whole text is judged, and never for a text refused; beside a refusal the value is V's
// zero. A nil function panics.
func ParseDateValue[V any](f *DateFormat, text string, value func(year int64, month,
	day int) V) (V, error) {
	return parseDateValue(f, text, 0, len(text), value)
}

// ParseDateValueRange reads text[from:to] as [ParseDateValue] reads a text, an index counting from
// the start of text.
func ParseDateValueRange[V any](f *DateFormat, text string, from, to int, value func(year int64,
	month, day int) V) (V, error) {
	return parseDateValue(f, text, from, to, value)
}

// ParseDateValueBytes reads text[from:to] as [ParseDateValue] reads a text, judging the octets
// where they are.
func ParseDateValueBytes[V any](f *DateFormat, text []byte, from, to int, value func(year int64,
	month, day int) V) (V, error) {
	return parseDateValue(f, text, from, to, value)
}

// TryParseDateValue reads text as [ParseDateValue] does, and answers false where it refuses, never
// calling the function then.
func TryParseDateValue[V any](f *DateFormat, text string, value func(year int64, month,
	day int) V) (V, bool) {
	return tryParseDateValue(f, text, 0, len(text), value)
}

// TryParseDateValueRange reads text[from:to] as [ParseDateValueRange] does, and answers false
// where it refuses.
func TryParseDateValueRange[V any](f *DateFormat, text string, from, to int, value func(year int64,
	month, day int) V) (V, bool) {
	return tryParseDateValue(f, text, from, to, value)
}

// TryParseDateValueBytes reads text[from:to] as [ParseDateValueBytes] does, and answers false
// where it refuses.
func TryParseDateValueBytes[V any](f *DateFormat, text []byte, from, to int, value func(year int64,
	month, day int) V) (V, bool) {
	return tryParseDateValue(f, text, from, to, value)
}

// ---- the reads of a time ----
func parseOffsetTime[T text](f *TimeFormat, text T, from, to int) (OffsetTime, error) {
	r, j := judgeOffsetTime(f, ranged(text, from, to))
	if !j.ok() {
		return OffsetTime{}, refuseOffsetTimeRead(f, text, from, to, j)
	}
	return offsetTimeOf(r, f.z), nil
}

func tryParseOffsetTime[T text](f *TimeFormat, text T, from, to int) (OffsetTime, bool) {
	r, j := judgeOffsetTime(f, ranged(text, from, to))
	if !j.ok() {
		return OffsetTime{}, false
	}
	return offsetTimeOf(r, f.z), true
}
func parseOffsetTimeString[T text](f *TimeFormat, text T, from, to int) (string, error) {
	part := ranged(text, from, to)
	if _, j := judgeOffsetTime(f, part); !j.ok() {
		return "", refuseOffsetTimeRead(f, text, from, to, j)
	}
	return whole(part), nil
}

func tryParseOffsetTimeString[T text](f *TimeFormat, text T, from, to int) (string, bool) {
	part := ranged(text, from, to)
	if _, j := judgeOffsetTime(f, part); !j.ok() {
		return "", false
	}
	return whole(part), true
}

func validOffsetTime[T text](f *TimeFormat, part T) bool {
	_, j := judgeOffsetTime(f, part)
	return j.ok()
}

// Parse reads text as RFC 3339 section 5.6 writes a full-time: hour, minute and second in two
// digits each, ":" between them, a "." and one or more digits for a fraction, and an offset: "Z" or
// "z", or "+" or "-" and an hour and a minute in two digits each, with a ":". The offset reaches
// 23:59. What "Z" means is the format's [ZReading]: under the default "Z", "z" and "-00:00" are the
// unknown offset and "+00:00" a known 0. A fraction has at most nine digits, and a leap second, 60,
// is refused: both are admitted by the RFC and refused by the library. A time that an option
// refuses is refused by the first of FractionDigits, Min, ExclusiveMin, Max and ExclusiveMax that
// it breaks. The refusal is the format's TimeReadRefusal's, by default a [*SyntaxError], a
// [*LimitError] for a fraction of ten digits or more, or a [*ConstraintError], and the OffsetTime
// beside it is the zero one, which is a time and not the sign of an error.
//
// The text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them. A character beyond ASCII is refused where it stands. A text is read as far as its first
// fault, and no fault is further than the end of the digits of a fraction.
func (f *TimeFormat) Parse(text string) (OffsetTime, error) {
	return parseOffsetTime(f, text,
		0, len(text))
}

// ParseRange reads text[from:to] as [TimeFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of order or past len(text) panics,
// with the library's message.
func (f *TimeFormat) ParseRange(text string, from, to int) (OffsetTime, error) {
	return parseOffsetTime(f, text, from, to)
}

// ParseBytes reads text[from:to] as [TimeFormat.Parse] reads a text. It judges the octets where
// they are, with no copy, and an index counts octets from the start of text. A range out of order
// or past len(text) panics, though it be within cap(text).
func (f *TimeFormat) ParseBytes(text []byte, from, to int) (OffsetTime, error) {
	return parseOffsetTime(f, text, from, to)
}

// TryParse reads text as [TimeFormat.Parse] does, and answers false where Parse refuses, with
// the value Parse answers beside a refusal. It calls no refusal and makes no error.
func (f *TimeFormat) TryParse(text string) (OffsetTime, bool) {
	return tryParseOffsetTime(f,
		text, 0, len(text))
}

// TryParseRange reads text[from:to] as [TimeFormat.ParseRange] does, and answers false where
// it refuses.
func (f *TimeFormat) TryParseRange(text string, from, to int) (OffsetTime, bool) {
	return tryParseOffsetTime(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [TimeFormat.ParseBytes] does, and answers false where
// it refuses.
func (f *TimeFormat) TryParseBytes(text []byte, from, to int) (OffsetTime, bool) {
	return tryParseOffsetTime(f, text, from, to)
}

// ParseString reads text as [TimeFormat.Parse] does, judged by every option alike, and
// answers the text as it was given, the same string.
func (f *TimeFormat) ParseString(text string) (string, error) {
	return parseOffsetTimeString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [TimeFormat.ParseString] does, and answers that
// slice of the text.
func (f *TimeFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseOffsetTimeString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [TimeFormat.ParseString] does, and answers its
// octets as a new string.
func (f *TimeFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseOffsetTimeString(f, text, from, to)
}

// TryParseString reads text as [TimeFormat.ParseString] does, and answers false where it
// refuses.
func (f *TimeFormat) TryParseString(text string) (string, bool) {
	return tryParseOffsetTimeString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [TimeFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *TimeFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseOffsetTimeString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [TimeFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *TimeFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseOffsetTimeString(f, text, from, to)
}

// Valid reports whether [TimeFormat.Parse] reads text. It allocates nothing and calls no
// refusal, for a text that is refused as for one that is read.
func (f *TimeFormat) Valid(text string) bool { return validOffsetTime(f, text) }

// ValidRange reports whether [TimeFormat.ParseRange] reads text[from:to].
func (f *TimeFormat) ValidRange(text string, from, to int) bool {
	return validOffsetTime(f,
		ranged(text, from, to))
}

// ValidBytes reports whether [TimeFormat.ParseBytes] reads text[from:to].
func (f *TimeFormat) ValidBytes(text []byte, from, to int) bool {
	return validOffsetTime(f,
		ranged(text, from, to))
}

func parseOffsetTimeValue[T text, V any](f *TimeFormat, text T, from, to int,
	value func(hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V,
	error) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeOffsetTime(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, refuseOffsetTimeRead(f, text, from, to, j)
	}
	return value(r.hour, r.minute, r.second, r.nanosecond, r.offset, r.unknownUnder(f.z)), nil
}

func tryParseTimeValue[T text, V any](f *TimeFormat, text T, from, to int,
	value func(hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V,
	bool) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeOffsetTime(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(r.hour, r.minute, r.second, r.nanosecond, r.offset, r.unknownUnder(f.z)), true
}

// ParseTimeValue reads text as [TimeFormat.Parse] does, and answers what the value
// function makes of the fields as [NewOffsetTime] takes them: the offset in minutes as it was
// written, and whether it is the unknown offset under the format's [ZReading]. The function is
// called once, after the whole text is judged, and never for a text refused; beside a refusal the
// value is V's zero. A nil function panics.
func ParseTimeValue[V any](f *TimeFormat, text string, value func(hour, minute, second,
	nanosecond, offsetMinutes int, unknownOffset bool) V) (V, error) {
	return parseOffsetTimeValue(f, text, 0, len(text), value)
}

// ParseTimeValueRange reads text[from:to] as [ParseTimeValue] reads a text, an index
// counting from the start of text.
func ParseTimeValueRange[V any](f *TimeFormat, text string, from, to int,
	value func(hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V,
	error) {
	return parseOffsetTimeValue(f, text, from, to, value)
}

// ParseTimeValueBytes reads text[from:to] as [ParseTimeValue] reads a text, judging the
// octets where they are.
func ParseTimeValueBytes[V any](f *TimeFormat, text []byte, from, to int,
	value func(hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V,
	error) {
	return parseOffsetTimeValue(f, text, from, to, value)
}

// TryParseTimeValue reads text as [ParseTimeValue] does, and answers false where it
// refuses, never calling the function then.
func TryParseTimeValue[V any](f *TimeFormat, text string, value func(hour, minute,
	second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V, bool) {
	return tryParseTimeValue(f, text, 0, len(text), value)
}

// TryParseTimeValueRange reads text[from:to] as [ParseTimeValueRange] does, and answers
// false where it refuses.
func TryParseTimeValueRange[V any](f *TimeFormat, text string, from, to int,
	value func(hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V,
	bool) {
	return tryParseTimeValue(f, text, from, to, value)
}

// TryParseTimeValueBytes reads text[from:to] as [ParseTimeValueBytes] does, and answers
// false where it refuses.
func TryParseTimeValueBytes[V any](f *TimeFormat, text []byte, from, to int,
	value func(hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V,
	bool) {
	return tryParseTimeValue(f, text, from, to, value)
}

// ---- the reads of a date-time ----
func parseDateTime[T text](f *DateTimeFormat, text T, from, to int) (time.Time, error) {
	r, j := judgeDateTime(f, ranged(text, from, to))
	if !j.ok() {
		return time.Time{}, refuseDateTimeRead(f, text, from, to, j)
	}
	return dateTimeOf(r, f.z), nil
}

func tryParseDateTime[T text](f *DateTimeFormat, text T, from, to int) (time.Time, bool) {
	r, j := judgeDateTime(f, ranged(text, from, to))
	if !j.ok() {
		return time.Time{}, false
	}
	return dateTimeOf(r, f.z), true
}
func parseDateTimeString[T text](f *DateTimeFormat, text T, from, to int) (string, error) {
	part := ranged(text, from, to)
	if _, j := judgeDateTime(f, part); !j.ok() {
		return "", refuseDateTimeRead(f, text, from, to, j)
	}
	return whole(part), nil
}

func tryParseDateTimeString[T text](f *DateTimeFormat, text T, from, to int) (string, bool) {
	part := ranged(text, from, to)
	if _, j := judgeDateTime(f, part); !j.ok() {
		return "", false
	}
	return whole(part), true
}

func validDateTime[T text](f *DateTimeFormat, part T) bool {
	_, j := judgeDateTime(f, part)
	return j.ok()
}

// Parse reads text as RFC 3339 section 5.6 writes a date-time: a full-date, "T" or "t", and a
// full-time as [TimeFormat.Parse] reads it, so that a leap second and a fraction of ten
// digits or more are refused, which the RFC admits. A date-time that an option refuses is refused
// by the first of FractionDigits, Min, ExclusiveMin, Max and ExclusiveMax that it breaks. The
// refusal is the format's DateTimeReadRefusal's, by default a [*SyntaxError], a [*LimitError] for a
// fraction of ten digits or more, or a [*ConstraintError], and the time.Time beside it is the zero
// one.
//
// The time.Time has the offset as it was written: [UnknownOffset] for the unknown offset, which is
// "Z", "z" and "-00:00" under the default [ZReading] and "-00:00" alone under [ZReadingRFC3339],
// time.UTC for a known 0, and time.FixedZone of the offset for every other, which is never
// time.Local. A caller who tests t.Location() == time.UTC after a read of "Z" under the default
// finds it false. The offset is not folded into UTC, and the year may be 0000, which the host
// holds. Compare two with [time.Time.Equal], [time.Time.Compare] or [time.Time.Before], and never
// with ==, which compares the pointer of the location as well as the instant: time.FixedZone gives
// one pointer for each whole hour from -12 to +14 and a new one for any other offset, so == of the
// same text read twice is true of "+01:00" and false of "+05:45". time.Time.Sub stops at 292 years
// and time.Time.UnixNano is wrong outside 1678 to 2262, so no date-time of the library is compared
// by either.
//
// The text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them. A character beyond ASCII is refused where it stands.
func (f *DateTimeFormat) Parse(text string) (time.Time, error) {
	return parseDateTime(f, text, 0,
		len(text))
}

// ParseRange reads text[from:to] as [DateTimeFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of order or past len(text) panics,
// with the library's message.
func (f *DateTimeFormat) ParseRange(text string, from, to int) (time.Time, error) {
	return parseDateTime(f, text, from, to)
}

// ParseBytes reads text[from:to] as [DateTimeFormat.Parse] reads a text. It judges the octets where
// they are, with no copy, and an index counts octets from the start of text. A range out of order
// or past len(text) panics, though it be within cap(text).
func (f *DateTimeFormat) ParseBytes(text []byte, from, to int) (time.Time, error) {
	return parseDateTime(f, text, from, to)
}

// TryParse reads text as [DateTimeFormat.Parse] does, and answers false where Parse refuses, with
// the value Parse answers beside a refusal. It calls no refusal and makes no error.
func (f *DateTimeFormat) TryParse(text string) (time.Time, bool) {
	return tryParseDateTime(f, text,
		0, len(text))
}

// TryParseRange reads text[from:to] as [DateTimeFormat.ParseRange] does, and answers false where it
// refuses.
func (f *DateTimeFormat) TryParseRange(text string, from, to int) (time.Time, bool) {
	return tryParseDateTime(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [DateTimeFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *DateTimeFormat) TryParseBytes(text []byte, from, to int) (time.Time, bool) {
	return tryParseDateTime(f, text, from, to)
}

// ParseString reads text as [DateTimeFormat.Parse] does, judged by every option alike, and answers
// the text as it was given, the same string.
func (f *DateTimeFormat) ParseString(text string) (string, error) {
	return parseDateTimeString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [DateTimeFormat.ParseString] does, and answers that slice
// of the text.
func (f *DateTimeFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseDateTimeString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [DateTimeFormat.ParseString] does, and answers its octets
// as a new string.
func (f *DateTimeFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseDateTimeString(f, text, from, to)
}

// TryParseString reads text as [DateTimeFormat.ParseString] does, and answers false where it
// refuses.
func (f *DateTimeFormat) TryParseString(text string) (string, bool) {
	return tryParseDateTimeString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [DateTimeFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *DateTimeFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseDateTimeString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [DateTimeFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *DateTimeFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseDateTimeString(f, text, from, to)
}

// Valid reports whether [DateTimeFormat.Parse] reads text. It allocates nothing and calls no
// refusal, for a text that is refused as for one that is read.
func (f *DateTimeFormat) Valid(text string) bool { return validDateTime(f, text) }

// ValidRange reports whether [DateTimeFormat.ParseRange] reads text[from:to].
func (f *DateTimeFormat) ValidRange(text string, from, to int) bool {
	return validDateTime(f,
		ranged(text, from, to))
}

// ValidBytes reports whether [DateTimeFormat.ParseBytes] reads text[from:to].
func (f *DateTimeFormat) ValidBytes(text []byte, from, to int) bool {
	return validDateTime(f,
		ranged(text, from, to))
}

func parseDateTimeValue[T text, V any](f *DateTimeFormat, text T, from, to int,
	value func(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
		unknownOffset bool) V) (V, error) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeDateTime(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, refuseDateTimeRead(f, text, from, to, j)
	}
	return value(int64(r.year), r.month, r.day, r.hour, r.minute, r.second, r.nanosecond, r.offset,
		r.unknownUnder(f.z)), nil
}

func tryParseDateTimeValue[T text, V any](f *DateTimeFormat, text T, from, to int,
	value func(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
		unknownOffset bool) V) (V, bool) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeDateTime(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(int64(r.year), r.month, r.day, r.hour, r.minute, r.second, r.nanosecond, r.offset,
		r.unknownUnder(f.z)), true
}

// ParseDateTimeValue reads text as [DateTimeFormat.Parse] does, and answers what the value function
// makes of the date's fields and then the time's, the offset in minutes as it was written, and
// whether it is the unknown offset under the format's [ZReading]. The function is called once,
// after the whole text is judged, and never for a text refused; beside a refusal the value is V's
// zero. A nil function panics.
func ParseDateTimeValue[V any](f *DateTimeFormat, text string, value func(year int64, month, day,
	hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V, error) {
	return parseDateTimeValue(f, text, 0, len(text), value)
}

// ParseDateTimeValueRange reads text[from:to] as [ParseDateTimeValue] reads a text, an index
// counting from the start of text.
func ParseDateTimeValueRange[V any](f *DateTimeFormat, text string, from, to int,
	value func(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
		unknownOffset bool) V) (V, error) {
	return parseDateTimeValue(f, text, from, to, value)
}

// ParseDateTimeValueBytes reads text[from:to] as [ParseDateTimeValue] reads a text, judging the
// octets where they are.
func ParseDateTimeValueBytes[V any](f *DateTimeFormat, text []byte, from, to int,
	value func(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
		unknownOffset bool) V) (V, error) {
	return parseDateTimeValue(f, text, from, to, value)
}

// TryParseDateTimeValue reads text as [ParseDateTimeValue] does, and answers false where it
// refuses, never calling the function then.
func TryParseDateTimeValue[V any](f *DateTimeFormat, text string, value func(year int64, month,
	day, hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) V) (V, bool) {
	return tryParseDateTimeValue(f, text, 0, len(text), value)
}

// TryParseDateTimeValueRange reads text[from:to] as [ParseDateTimeValueRange] does, and answers
// false where it refuses.
func TryParseDateTimeValueRange[V any](f *DateTimeFormat, text string, from, to int,
	value func(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
		unknownOffset bool) V) (V, bool) {
	return tryParseDateTimeValue(f, text, from, to, value)
}

// TryParseDateTimeValueBytes reads text[from:to] as [ParseDateTimeValueBytes] does, and answers
// false where it refuses.
func TryParseDateTimeValueBytes[V any](f *DateTimeFormat, text []byte, from, to int,
	value func(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
		unknownOffset bool) V) (V, bool) {
	return tryParseDateTimeValue(f, text, from, to, value)
}

// ---- the reads of a duration ----
func parseDuration[T text](f *DurationFormat, text T, from, to int) (time.Duration, error) {
	r, j := judgeDuration(f, ranged(text, from, to))
	if !j.ok() {
		return 0, refuseDurationRead(f, text, from, to, j)
	}
	return time.Duration(r), nil
}

func tryParseDuration[T text](f *DurationFormat, text T, from, to int) (time.Duration, bool) {
	r, j := judgeDuration(f, ranged(text, from, to))
	if !j.ok() {
		return 0, false
	}
	return time.Duration(r), true
}
func parseDurationNanoseconds[T text](f *DurationFormat, text T, from, to int) (int64, error) {
	r, j := judgeDuration(f, ranged(text, from, to))
	if !j.ok() {
		return 0, refuseDurationRead(f, text, from, to, j)
	}
	return r, nil
}

func tryParseDurationNanoseconds[T text](f *DurationFormat, text T, from, to int) (int64, bool) {
	r, j := judgeDuration(f, ranged(text, from, to))
	if !j.ok() {
		return 0, false
	}
	return r, true
}
func parseDurationString[T text](f *DurationFormat, text T, from, to int) (string, error) {
	part := ranged(text, from, to)
	if _, j := judgeDuration(f, part); !j.ok() {
		return "", refuseDurationRead(f, text, from, to, j)
	}
	return whole(part), nil
}

func tryParseDurationString[T text](f *DurationFormat, text T, from, to int) (string, bool) {
	part := ranged(text, from, to)
	if _, j := judgeDuration(f, part); !j.ok() {
		return "", false
	}
	return whole(part), true
}

func validDuration[T text](f *DurationFormat, part T) bool {
	_, j := judgeDuration(f, part)
	return j.ok()
}

// Parse reads text as XML Schema 1.1 Part 2 section 3.4.27 writes a dayTimeDuration, with RFC 3339
// Appendix A's dur-week besides: an optional "-", "P", then digits and "W" alone, or digits and "D"
// with or without a time part, or the time part alone: "T" and one or more of digits and "H", "M"
// and "S", in that order, the seconds alone with a "." and one or more digits. The sign, the
// fraction and a component left out between two others (PT1H1S) are XML Schema's, and RFC 3339
// Appendix A has none of the three. The week, which stands alone, is RFC 3339's and XML Schema has
// none. Years and months, which are not an exact length, are refused: [PeriodFormat.Parse] reads
// them. "PT.5S" and "PT1.S" are refused as section 3.3.6.2's expression refuses them. "P1DT" and
// "PT" are refused as both standards refuse them.
//
// A text whose length breaks MinLength or MaxLength is refused first, for that: a text of more than
// four times MaxLength in octets, or of fewer octets than MinLength, is judged unread, and one
// between is counted as far as the judgement needs; the error counts it whole, for its Count. What
// the RFC and the schema admit and this library refuses is a fraction of ten digits or more, and a
// duration of more than 2^63 - 1 nanoseconds either side of zero, which no time.Duration holds. A
// duration that an option refuses is refused by the first of FractionDigits, Min, ExclusiveMin,
// Max, ExclusiveMax and MultipleOf that it breaks. The refusal is the format's
// DurationReadRefusal's, by default a [*SyntaxError], a [*LimitError] or a [*ConstraintError], and
// the time.Duration beside it is 0. The standard library's time.ParseDuration reads other texts,
// such as 1h30m0s, and none of these.
func (f *DurationFormat) Parse(text string) (time.Duration, error) {
	return parseDuration(f, text,
		0, len(text))
}

// ParseRange reads text[from:to] as [DurationFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of order or past len(text) panics,
// with the library's message.
func (f *DurationFormat) ParseRange(text string, from, to int) (time.Duration, error) {
	return parseDuration(f, text, from, to)
}

// ParseBytes reads text[from:to] as [DurationFormat.Parse] reads a text. It judges the octets where
// they are, with no copy, and an index counts octets from the start of text. A range out of order
// or past len(text) panics, though it be within cap(text).
func (f *DurationFormat) ParseBytes(text []byte, from, to int) (time.Duration, error) {
	return parseDuration(f, text, from, to)
}

// TryParse reads text as [DurationFormat.Parse] does, and answers false where Parse refuses, with
// the value Parse answers beside a refusal. It calls no refusal and makes no error.
func (f *DurationFormat) TryParse(text string) (time.Duration, bool) {
	return tryParseDuration(f,
		text, 0, len(text))
}

// TryParseRange reads text[from:to] as [DurationFormat.ParseRange] does, and answers false where it
// refuses.
func (f *DurationFormat) TryParseRange(text string, from, to int) (time.Duration, bool) {
	return tryParseDuration(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [DurationFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *DurationFormat) TryParseBytes(text []byte, from, to int) (time.Duration, bool) {
	return tryParseDuration(f, text, from, to)
}

// ParseNanoseconds reads text as [DurationFormat.Parse] does, judged alike, and answers the
// duration's count of nanoseconds, the int64 that a time.Duration is. It allocates nothing but a
// refusal's error. Beside a refusal it is 0.
func (f *DurationFormat) ParseNanoseconds(text string) (int64, error) {
	return parseDurationNanoseconds(f, text, 0, len(text))
}

// ParseNanosecondsRange reads text[from:to] as [DurationFormat.ParseNanoseconds] reads a text, an
// index counting from the start of text.
func (f *DurationFormat) ParseNanosecondsRange(text string, from, to int) (int64, error) {
	return parseDurationNanoseconds(f, text, from, to)
}

// ParseNanosecondsBytes reads text[from:to] as [DurationFormat.ParseNanoseconds] reads a text,
// judging the octets where they are.
func (f *DurationFormat) ParseNanosecondsBytes(text []byte, from, to int) (int64, error) {
	return parseDurationNanoseconds(f, text, from, to)
}

// TryParseNanoseconds reads text as [DurationFormat.ParseNanoseconds] does, and answers false where
// it refuses.
func (f *DurationFormat) TryParseNanoseconds(text string) (int64, bool) {
	return tryParseDurationNanoseconds(f, text, 0, len(text))
}

// TryParseNanosecondsRange reads text[from:to] as [DurationFormat.ParseNanosecondsRange] does, and
// answers false where it refuses.
func (f *DurationFormat) TryParseNanosecondsRange(text string, from, to int) (int64, bool) {
	return tryParseDurationNanoseconds(f, text, from, to)
}

// TryParseNanosecondsBytes reads text[from:to] as [DurationFormat.ParseNanosecondsBytes] does, and
// answers false where it refuses.
func (f *DurationFormat) TryParseNanosecondsBytes(text []byte, from, to int) (int64, bool) {
	return tryParseDurationNanoseconds(f, text, from, to)
}

// ParseString reads text as [DurationFormat.Parse] does, judged by every option alike, and answers
// the text as it was given, the same string.
func (f *DurationFormat) ParseString(text string) (string, error) {
	return parseDurationString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [DurationFormat.ParseString] does, and answers that slice
// of the text.
func (f *DurationFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseDurationString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [DurationFormat.ParseString] does, and answers its octets
// as a new string.
func (f *DurationFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseDurationString(f, text, from, to)
}

// TryParseString reads text as [DurationFormat.ParseString] does, and answers false where it
// refuses.
func (f *DurationFormat) TryParseString(text string) (string, bool) {
	return tryParseDurationString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [DurationFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *DurationFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseDurationString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [DurationFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *DurationFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseDurationString(f, text, from, to)
}

// Valid reports whether [DurationFormat.Parse] reads text. It allocates nothing and calls no
// refusal, for a text that is refused as for one that is read.
func (f *DurationFormat) Valid(text string) bool { return validDuration(f, text) }

// ValidRange reports whether [DurationFormat.ParseRange] reads text[from:to].
func (f *DurationFormat) ValidRange(text string, from, to int) bool {
	return validDuration(f,
		ranged(text, from, to))
}

// ValidBytes reports whether [DurationFormat.ParseBytes] reads text[from:to].
func (f *DurationFormat) ValidBytes(text []byte, from, to int) bool {
	return validDuration(f,
		ranged(text, from, to))
}

func parseDurationValue[T text, V any](f *DurationFormat, text T, from, to int,
	value func(nanoseconds int64) V) (V, error) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeDuration(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, refuseDurationRead(f, text, from, to, j)
	}
	return value(r), nil
}

func tryParseDurationValue[T text, V any](f *DurationFormat, text T, from, to int,
	value func(nanoseconds int64) V) (V, bool) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeDuration(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(r), true
}

// ParseDurationValue reads text as [DurationFormat.Parse] does, and answers what the value function
// makes of the signed count of nanoseconds. The function is called once, after the whole text is
// judged, and never for a text refused; beside a refusal the value is V's zero. A nil function
// panics.
func ParseDurationValue[V any](f *DurationFormat, text string, value func(nanoseconds int64) V) (V,
	error) {
	return parseDurationValue(f, text, 0, len(text), value)
}

// ParseDurationValueRange reads text[from:to] as [ParseDurationValue] reads a text, an index
// counting from the start of text.
func ParseDurationValueRange[V any](f *DurationFormat, text string, from, to int,
	value func(nanoseconds int64) V) (V, error) {
	return parseDurationValue(f, text, from, to, value)
}

// ParseDurationValueBytes reads text[from:to] as [ParseDurationValue] reads a text, judging the
// octets where they are.
func ParseDurationValueBytes[V any](f *DurationFormat, text []byte, from, to int,
	value func(nanoseconds int64) V) (V, error) {
	return parseDurationValue(f, text, from, to, value)
}

// TryParseDurationValue reads text as [ParseDurationValue] does, and answers false where it
// refuses, never calling the function then.
func TryParseDurationValue[V any](f *DurationFormat, text string,
	value func(nanoseconds int64) V) (V, bool) {
	return tryParseDurationValue(f, text, 0, len(text), value)
}

// TryParseDurationValueRange reads text[from:to] as [ParseDurationValueRange] does, and answers
// false where it refuses.
func TryParseDurationValueRange[V any](f *DurationFormat, text string, from, to int,
	value func(nanoseconds int64) V) (V, bool) {
	return tryParseDurationValue(f, text, from, to, value)
}

// TryParseDurationValueBytes reads text[from:to] as [ParseDurationValueBytes] does, and answers
// false where it refuses.
func TryParseDurationValueBytes[V any](f *DurationFormat, text []byte, from, to int,
	value func(nanoseconds int64) V) (V, bool) {
	return tryParseDurationValue(f, text, from, to, value)
}

// ---- the reads of a period ----
func parsePeriod[T text](f *PeriodFormat, text T, from, to int) (Period, error) {
	r, j := judgePeriod(f, ranged(text, from, to))
	if !j.ok() {
		return Period{}, refusePeriodRead(f, text, from, to, j)
	}
	return Period{months: int32(r)}, nil
}

func tryParsePeriod[T text](f *PeriodFormat, text T, from, to int) (Period, bool) {
	r, j := judgePeriod(f, ranged(text, from, to))
	if !j.ok() {
		return Period{}, false
	}
	return Period{months: int32(r)}, true
}
func parsePeriodMonths[T text](f *PeriodFormat, text T, from, to int) (int32, error) {
	r, j := judgePeriod(f, ranged(text, from, to))
	if !j.ok() {
		return 0, refusePeriodRead(f, text, from, to, j)
	}
	return int32(r), nil
}

func tryParsePeriodMonths[T text](f *PeriodFormat, text T, from, to int) (int32, bool) {
	r, j := judgePeriod(f, ranged(text, from, to))
	if !j.ok() {
		return 0, false
	}
	return int32(r), true
}
func parsePeriodString[T text](f *PeriodFormat, text T, from, to int) (string, error) {
	part := ranged(text, from, to)
	if _, j := judgePeriod(f, part); !j.ok() {
		return "", refusePeriodRead(f, text, from, to, j)
	}
	return whole(part), nil
}

func tryParsePeriodString[T text](f *PeriodFormat, text T, from, to int) (string, bool) {
	part := ranged(text, from, to)
	if _, j := judgePeriod(f, part); !j.ok() {
		return "", false
	}
	return whole(part), true
}

func validPeriod[T text](f *PeriodFormat, part T) bool {
	_, j := judgePeriod(f, part)
	return j.ok()
}

// Parse reads text as XML Schema 1.1 Part 2 section 3.4.26 writes a yearMonthDuration: an optional
// "-", "P", then digits and "Y", digits and "M", or both in that order. Days, weeks and a time
// part, which are an exact length or a calendar's, are refused: [DurationFormat.Parse] reads those.
// The sign is XML Schema's.
//
// A text whose length breaks MinLength or MaxLength is refused first, for that, as
// [DurationFormat.Parse] judges it. A period of more than 2147483647 months, or of less than
// -2147483648, is refused for a limit. A period that an option refuses is refused by the first of
// Min, ExclusiveMin, Max, ExclusiveMax and MultipleOf that it breaks. The refusal is the format's
// PeriodReadRefusal's, by default a [*SyntaxError], a [*LimitError] or a [*ConstraintError], and
// the Period beside it is the zero one.
func (f *PeriodFormat) Parse(text string) (Period, error) {
	return parsePeriod(f, text, 0,
		len(text))
}

// ParseRange reads text[from:to] as [PeriodFormat.Parse] reads a text. An index of a refusal counts
// from the start of text, and not from from. A range out of order or past len(text) panics, with
// the library's message.
func (f *PeriodFormat) ParseRange(text string, from, to int) (Period, error) {
	return parsePeriod(f, text, from, to)
}

// ParseBytes reads text[from:to] as [PeriodFormat.Parse] reads a text. It judges the octets where
// they are, with no copy, and an index counts octets from the start of text. A range out of order
// or past len(text) panics, though it be within cap(text).
func (f *PeriodFormat) ParseBytes(text []byte, from, to int) (Period, error) {
	return parsePeriod(f, text, from, to)
}

// TryParse reads text as [PeriodFormat.Parse] does, and answers false where Parse refuses, with the
// value Parse answers beside a refusal. It calls no refusal and makes no error.
func (f *PeriodFormat) TryParse(text string) (Period, bool) {
	return tryParsePeriod(f, text, 0,
		len(text))
}

// TryParseRange reads text[from:to] as [PeriodFormat.ParseRange] does, and answers false where it
// refuses.
func (f *PeriodFormat) TryParseRange(text string, from, to int) (Period, bool) {
	return tryParsePeriod(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [PeriodFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *PeriodFormat) TryParseBytes(text []byte, from, to int) (Period, bool) {
	return tryParsePeriod(f, text, from, to)
}

// ParseMonths reads text as [PeriodFormat.Parse] does, judged alike, and answers the period's
// signed count of months, the int32 that a Period holds. It allocates nothing but a refusal's
// error. Beside a refusal it is 0.
func (f *PeriodFormat) ParseMonths(text string) (int32, error) {
	return parsePeriodMonths(f, text, 0, len(text))
}

// ParseMonthsRange reads text[from:to] as [PeriodFormat.ParseMonths] reads a text, an index
// counting from the start of text.
func (f *PeriodFormat) ParseMonthsRange(text string, from, to int) (int32, error) {
	return parsePeriodMonths(f, text, from, to)
}

// ParseMonthsBytes reads text[from:to] as [PeriodFormat.ParseMonths] reads a text, judging the
// octets where they are.
func (f *PeriodFormat) ParseMonthsBytes(text []byte, from, to int) (int32, error) {
	return parsePeriodMonths(f, text, from, to)
}

// TryParseMonths reads text as [PeriodFormat.ParseMonths] does, and answers false where it refuses.
func (f *PeriodFormat) TryParseMonths(text string) (int32, bool) {
	return tryParsePeriodMonths(f, text, 0, len(text))
}

// TryParseMonthsRange reads text[from:to] as [PeriodFormat.ParseMonthsRange] does, and answers
// false where it refuses.
func (f *PeriodFormat) TryParseMonthsRange(text string, from, to int) (int32, bool) {
	return tryParsePeriodMonths(f, text, from, to)
}

// TryParseMonthsBytes reads text[from:to] as [PeriodFormat.ParseMonthsBytes] does, and answers
// false where it refuses.
func (f *PeriodFormat) TryParseMonthsBytes(text []byte, from, to int) (int32, bool) {
	return tryParsePeriodMonths(f, text, from, to)
}

// ParseString reads text as [PeriodFormat.Parse] does, judged by every option alike, and answers
// the text as it was given, the same string.
func (f *PeriodFormat) ParseString(text string) (string, error) {
	return parsePeriodString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [PeriodFormat.ParseString] does, and answers that slice
// of the text.
func (f *PeriodFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parsePeriodString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [PeriodFormat.ParseString] does, and answers its octets
// as a new string.
func (f *PeriodFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parsePeriodString(f, text, from, to)
}

// TryParseString reads text as [PeriodFormat.ParseString] does, and answers false where it refuses.
func (f *PeriodFormat) TryParseString(text string) (string, bool) {
	return tryParsePeriodString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [PeriodFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *PeriodFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParsePeriodString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [PeriodFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *PeriodFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParsePeriodString(f, text, from, to)
}

// Valid reports whether [PeriodFormat.Parse] reads text. It allocates nothing and calls no refusal,
// for a text that is refused as for one that is read.
func (f *PeriodFormat) Valid(text string) bool { return validPeriod(f, text) }

// ValidRange reports whether [PeriodFormat.ParseRange] reads text[from:to].
func (f *PeriodFormat) ValidRange(text string, from, to int) bool {
	return validPeriod(f,
		ranged(text, from, to))
}

// ValidBytes reports whether [PeriodFormat.ParseBytes] reads text[from:to].
func (f *PeriodFormat) ValidBytes(text []byte, from, to int) bool {
	return validPeriod(f,
		ranged(text, from, to))
}

func parsePeriodValue[T text, V any](f *PeriodFormat, text T, from, to int,
	value func(months int32) V) (V, error) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgePeriod(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, refusePeriodRead(f, text, from, to, j)
	}
	return value(int32(r)), nil
}

func tryParsePeriodValue[T text, V any](f *PeriodFormat, text T, from, to int,
	value func(months int32) V) (V, bool) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgePeriod(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(int32(r)), true
}

// ParsePeriodValue reads text as [PeriodFormat.Parse] does, and answers what the value function
// makes of the signed count of months. The function is called once, after the whole text is judged,
// and never for a text refused; beside a refusal the value is V's zero. A nil function panics.
func ParsePeriodValue[V any](f *PeriodFormat, text string, value func(months int32) V) (V, error) {
	return parsePeriodValue(f, text, 0, len(text), value)
}

// ParsePeriodValueRange reads text[from:to] as [ParsePeriodValue] reads a text, an index counting
// from the start of text.
func ParsePeriodValueRange[V any](f *PeriodFormat, text string, from, to int,
	value func(months int32) V) (V, error) {
	return parsePeriodValue(f, text, from, to, value)
}

// ParsePeriodValueBytes reads text[from:to] as [ParsePeriodValue] reads a text, judging the octets
// where they are.
func ParsePeriodValueBytes[V any](f *PeriodFormat, text []byte, from, to int,
	value func(months int32) V) (V, error) {
	return parsePeriodValue(f, text, from, to, value)
}

// TryParsePeriodValue reads text as [ParsePeriodValue] does, and answers false where it refuses,
// never calling the function then.
func TryParsePeriodValue[V any](f *PeriodFormat, text string, value func(months int32) V) (V,
	bool) {
	return tryParsePeriodValue(f, text, 0, len(text), value)
}

// TryParsePeriodValueRange reads text[from:to] as [ParsePeriodValueRange] does, and answers false
// where it refuses.
func TryParsePeriodValueRange[V any](f *PeriodFormat, text string, from, to int,
	value func(months int32) V) (V, bool) {
	return tryParsePeriodValue(f, text, from, to, value)
}

// TryParsePeriodValueBytes reads text[from:to] as [ParsePeriodValueBytes] does, and answers false
// where it refuses.
func TryParsePeriodValueBytes[V any](f *PeriodFormat, text []byte, from, to int,
	value func(months int32) V) (V, bool) {
	return tryParsePeriodValue(f, text, from, to, value)
}

// ---- the reads of a count of seconds ----
func parseEpochSeconds[T text](f *EpochSecondsFormat, text T, from, to int) (time.Time, error) {
	r, j := judgeEpochSeconds(f, ranged(text, from, to))
	if !j.ok() {
		return time.Time{}, refuseEpochSecondsRead(f, text, from, to, j)
	}
	return time.Unix(r, 0).In(unknownOffset), nil
}

func tryParseEpochSeconds[T text](f *EpochSecondsFormat, text T, from, to int) (time.Time, bool) {
	r, j := judgeEpochSeconds(f, ranged(text, from, to))
	if !j.ok() {
		return time.Time{}, false
	}
	return time.Unix(r, 0).In(unknownOffset), true
}
func parseEpochSecondsSeconds[T text](f *EpochSecondsFormat, text T, from, to int) (int64, error) {
	r, j := judgeEpochSeconds(f, ranged(text, from, to))
	if !j.ok() {
		return 0, refuseEpochSecondsRead(f, text, from, to, j)
	}
	return r, nil
}

func tryParseEpochSecondsSeconds[T text](f *EpochSecondsFormat, text T, from, to int) (int64,
	bool) {
	r, j := judgeEpochSeconds(f, ranged(text, from, to))
	if !j.ok() {
		return 0, false
	}
	return r, true
}
func parseEpochSecondsString[T text](f *EpochSecondsFormat, text T, from, to int) (string, error) {
	part := ranged(text, from, to)
	if _, j := judgeEpochSeconds(f, part); !j.ok() {
		return "", refuseEpochSecondsRead(f, text, from, to, j)
	}
	return whole(part), nil
}

func tryParseEpochSecondsString[T text](f *EpochSecondsFormat, text T, from, to int) (string,
	bool) {
	part := ranged(text, from, to)
	if _, j := judgeEpochSeconds(f, part); !j.ok() {
		return "", false
	}
	return whole(part), true
}

func validEpochSeconds[T text](f *EpochSecondsFormat, part T) bool {
	_, j := judgeEpochSeconds(f, part)
	return j.ok()
}

// Parse reads text as a count of seconds from 1970-01-01T00:00:00Z, leap seconds not counted, as
// POSIX counts them, and a negative count as RFC 9651 section 3.3.7 reads one: an optional "-" and
// one or more of "0" to "9", with no "+", no fraction, no exponent and no leading "0" unless
// AllowLeadingZeros is set. "-0" is 0. It answers the instant as a time.Time in [UnknownOffset],
// since a count names no offset, which [DateTimeFormat.Append] writes with "Z" under the default
// [ZReading].
//
// A text whose length breaks MinLength or MaxLength is refused first, for that, as
// [DurationFormat.Parse] judges it; then a text not of the form, or of more digits than MaxDigits,
// for [ReasonDigit] at the first character that no text of the format holds there; then a count
// outside the bounds, which are the years 0000 to 9999 where no bound of a side is set, for Min,
// ExclusiveMin, Max or ExclusiveMax. A text of more digits than any bound reaches is refused for
// its bound, whatever its digits, and never wraps. The refusal is the format's
// EpochSecondsReadRefusal's, by default a [*SyntaxError] or a [*ConstraintError], and the time.Time
// beside it is the zero one. A count meets no limit.
func (f *EpochSecondsFormat) Parse(text string) (time.Time, error) {
	return parseEpochSeconds(f,
		text, 0, len(text))
}

// ParseRange reads text[from:to] as [EpochSecondsFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of order or past len(text) panics,
// with the library's message.
func (f *EpochSecondsFormat) ParseRange(text string, from, to int) (time.Time, error) {
	return parseEpochSeconds(f, text, from, to)
}

// ParseBytes reads text[from:to] as [EpochSecondsFormat.Parse] reads a text. It judges the octets
// where they are, with no copy, and an index counts octets from the start of text. A range out of
// order or past len(text) panics, though it be within cap(text).
func (f *EpochSecondsFormat) ParseBytes(text []byte, from, to int) (time.Time, error) {
	return parseEpochSeconds(f, text, from, to)
}

// TryParse reads text as [EpochSecondsFormat.Parse] does, and answers false where Parse refuses,
// with the value Parse answers beside a refusal. It calls no refusal and makes no error.
func (f *EpochSecondsFormat) TryParse(text string) (time.Time,
	bool) {
	return tryParseEpochSeconds(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [EpochSecondsFormat.ParseRange] does, and answers false
// where it refuses.
func (f *EpochSecondsFormat) TryParseRange(text string, from, to int) (time.Time, bool) {
	return tryParseEpochSeconds(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [EpochSecondsFormat.ParseBytes] does, and answers false
// where it refuses.
func (f *EpochSecondsFormat) TryParseBytes(text []byte, from, to int) (time.Time, bool) {
	return tryParseEpochSeconds(f, text, from, to)
}

// ParseSeconds reads text as [EpochSecondsFormat.Parse] does, judged alike, and answers the count
// of seconds. It allocates nothing but a refusal's error. Beside a refusal it is 0.
func (f *EpochSecondsFormat) ParseSeconds(text string) (int64, error) {
	return parseEpochSecondsSeconds(f, text, 0, len(text))
}

// ParseSecondsRange reads text[from:to] as [EpochSecondsFormat.ParseSeconds] reads a text, an index
// counting from the start of text.
func (f *EpochSecondsFormat) ParseSecondsRange(text string, from, to int) (int64, error) {
	return parseEpochSecondsSeconds(f, text, from, to)
}

// ParseSecondsBytes reads text[from:to] as [EpochSecondsFormat.ParseSeconds] reads a text, judging
// the octets where they are.
func (f *EpochSecondsFormat) ParseSecondsBytes(text []byte, from, to int) (int64, error) {
	return parseEpochSecondsSeconds(f, text, from, to)
}

// TryParseSeconds reads text as [EpochSecondsFormat.ParseSeconds] does, and answers false where it
// refuses.
func (f *EpochSecondsFormat) TryParseSeconds(text string) (int64, bool) {
	return tryParseEpochSecondsSeconds(f, text, 0, len(text))
}

// TryParseSecondsRange reads text[from:to] as [EpochSecondsFormat.ParseSecondsRange] does, and
// answers false where it refuses.
func (f *EpochSecondsFormat) TryParseSecondsRange(text string, from, to int) (int64, bool) {
	return tryParseEpochSecondsSeconds(f, text, from, to)
}

// TryParseSecondsBytes reads text[from:to] as [EpochSecondsFormat.ParseSecondsBytes] does, and
// answers false where it refuses.
func (f *EpochSecondsFormat) TryParseSecondsBytes(text []byte, from, to int) (int64, bool) {
	return tryParseEpochSecondsSeconds(f, text, from, to)
}

// ParseString reads text as [EpochSecondsFormat.Parse] does, judged by every option alike, and
// answers the text as it was given, the same string.
func (f *EpochSecondsFormat) ParseString(text string) (string, error) {
	return parseEpochSecondsString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [EpochSecondsFormat.ParseString] does, and answers that
// slice of the text.
func (f *EpochSecondsFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseEpochSecondsString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [EpochSecondsFormat.ParseString] does, and answers its
// octets as a new string.
func (f *EpochSecondsFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseEpochSecondsString(f, text, from, to)
}

// TryParseString reads text as [EpochSecondsFormat.ParseString] does, and answers false where it
// refuses.
func (f *EpochSecondsFormat) TryParseString(text string) (string, bool) {
	return tryParseEpochSecondsString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [EpochSecondsFormat.ParseStringRange] does, and
// answers false where it refuses.
func (f *EpochSecondsFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseEpochSecondsString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [EpochSecondsFormat.ParseStringBytes] does, and
// answers false where it refuses.
func (f *EpochSecondsFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseEpochSecondsString(f, text, from, to)
}

// Valid reports whether [EpochSecondsFormat.Parse] reads text. It allocates nothing and calls no
// refusal, for a text that is refused as for one that is read.
func (f *EpochSecondsFormat) Valid(text string) bool { return validEpochSeconds(f, text) }

// ValidRange reports whether [EpochSecondsFormat.ParseRange] reads text[from:to].
func (f *EpochSecondsFormat) ValidRange(text string, from,
	to int) bool {
	return validEpochSeconds(f, ranged(text, from, to))
}

// ValidBytes reports whether [EpochSecondsFormat.ParseBytes] reads text[from:to].
func (f *EpochSecondsFormat) ValidBytes(text []byte, from,
	to int) bool {
	return validEpochSeconds(f, ranged(text, from, to))
}

func parseEpochSecondsValue[T text, V any](f *EpochSecondsFormat, text T, from, to int,
	value func(seconds int64) V) (V, error) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeEpochSeconds(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, refuseEpochSecondsRead(f, text, from, to, j)
	}
	return value(r), nil
}

func tryParseEpochSecondsValue[T text, V any](f *EpochSecondsFormat, text T, from, to int,
	value func(seconds int64) V) (V, bool) {
	if value == nil {
		panic("datetime: the value function is nil")
	}
	r, j := judgeEpochSeconds(f, ranged(text, from, to))
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(r), true
}

// ParseEpochSecondsValue reads text as [EpochSecondsFormat.Parse] does, and answers what the value
// function makes of the count of seconds, within the format's bounds. The function is called once,
// after the whole text is judged, and never for a text refused; beside a refusal the value is V's
// zero. A nil function panics.
func ParseEpochSecondsValue[V any](f *EpochSecondsFormat, text string,
	value func(seconds int64) V) (V, error) {
	return parseEpochSecondsValue(f, text, 0, len(text), value)
}

// ParseEpochSecondsValueRange reads text[from:to] as [ParseEpochSecondsValue] reads a text, an
// index counting from the start of text.
func ParseEpochSecondsValueRange[V any](f *EpochSecondsFormat, text string, from, to int,
	value func(seconds int64) V) (V, error) {
	return parseEpochSecondsValue(f, text, from, to, value)
}

// ParseEpochSecondsValueBytes reads text[from:to] as [ParseEpochSecondsValue] reads a text, judging
// the octets where they are.
func ParseEpochSecondsValueBytes[V any](f *EpochSecondsFormat, text []byte, from, to int,
	value func(seconds int64) V) (V, error) {
	return parseEpochSecondsValue(f, text, from, to, value)
}

// TryParseEpochSecondsValue reads text as [ParseEpochSecondsValue] does, and answers false where it
// refuses, never calling the function then.
func TryParseEpochSecondsValue[V any](f *EpochSecondsFormat, text string,
	value func(seconds int64) V) (V, bool) {
	return tryParseEpochSecondsValue(f, text, 0, len(text), value)
}

// TryParseEpochSecondsValueRange reads text[from:to] as [ParseEpochSecondsValueRange] does, and
// answers false where it refuses.
func TryParseEpochSecondsValueRange[V any](f *EpochSecondsFormat, text string, from, to int,
	value func(seconds int64) V) (V, bool) {
	return tryParseEpochSecondsValue(f, text, from, to, value)
}

// TryParseEpochSecondsValueBytes reads text[from:to] as [ParseEpochSecondsValueBytes] does, and
// answers false where it refuses.
func TryParseEpochSecondsValueBytes[V any](f *EpochSecondsFormat, text []byte, from, to int,
	value func(seconds int64) V) (V, bool) {
	return tryParseEpochSecondsValue(f, text, from, to, value)
}
