package datetime

import (
	"slices"
	"time"
)

// DateTimeOptions are what a [DateTimeFormat] is made of. An option is unset where it is nil. The
// bounds are instants, which [time.Time.Compare] orders: a bound's offset and its zone change
// nothing, and a monotonic clock reading that it holds is not kept. The zero DateTimeOptions are
// the standard's reading with the library's errors, which is [StandardDateTime].
type DateTimeOptions struct {
	// ZReading says what "Z" means: [ZReadingRFC9557], the zero value, or [ZReadingRFC3339]. It
	// refuses no text and moves no bound, and a write spells the offset of zero by it.
	ZReading ZReading
	// FractionDigits admits a fraction that is a whole number of 10^-n seconds, n being 0 to 9.
	FractionDigits *int64
	// Min admits the instant and the instants after it.
	Min *time.Time
	// ExclusiveMin admits the instants after it. It is not set beside Min.
	ExclusiveMin *time.Time
	// Max admits the instant and the instants before it.
	Max *time.Time
	// ExclusiveMax admits the instants before it. It is not set beside Max.
	ExclusiveMax *time.Time
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError], a [*LimitError] or a [*ConstraintError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	ReadRefusal DateTimeReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, of the same types or a [*TextError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	WriteRefusal DateTimeWriteRefusal
}

// A DateTimeFormat reads a date-time's text to a time.Time and writes one, under the options it
// was made of. It is immutable and keeps nothing of what it reads or writes, so any number of
// goroutines may share one.
//
// [NewDateTimeFormat] makes one, and [StandardDateTime] is the one of no option. The zero
// DateTimeFormat is none that a caller made, and panics where it is used. == of two does not
// compile; two *DateTimeFormat are equal where they are the same format.
type DateTimeFormat struct {
	// Formats made from different options may admit the same texts, and == would tell them apart.
	_ [0]func()

	made   bool
	z      ZReading
	digits digits
	b      bounds[time.Time, instant]
	read   DateTimeReadRefusal
	write  DateTimeWriteRefusal
}

// StandardDateTime is the format of a date-time of no option: RFC 3339 section 5.6's date-time,
// under the default [ZReading], and the library's errors.
var StandardDateTime = mustFormat(NewDateTimeFormat(DateTimeOptions{}))

// ownTime is the copy of a bound that a format keeps: the instant and the location, with no
// monotonic clock reading.
func ownTime(t time.Time) time.Time { return t.Round(0) }

// NewDateTimeFormat makes the format of the options. It refuses options that admit no date-time, as
// [NewTimeFormat] does, with the bounds in the order of the instant. Beside an error it is
// nil.
func NewDateTimeFormat(o DateTimeOptions) (*DateTimeFormat, error) {
	if err := checkZReading(o.ZReading); err != nil {
		return nil, err
	}
	d, err := digitsOf(o.FractionDigits)
	if err != nil {
		return nil, err
	}
	b, err := makeBounds(o.Min, o.ExclusiveMin, o.Max, o.ExclusiveMax, ownTime, instantOf, compareInstants)
	if err != nil {
		return nil, err
	}
	return &DateTimeFormat{made: true, z: o.ZReading, digits: d, b: b, read: o.ReadRefusal,
		write: o.WriteRefusal}, nil
}

func (f *DateTimeFormat) check() {
	if !f.made {
		panic("datetime: the zero DateTimeFormat reads and writes nothing; NewDateTimeFormat makes one")
	}
}

// ZReading answers the format's reading of Z.
func (f *DateTimeFormat) ZReading() ZReading { f.check(); return f.z }

// FractionDigits answers the format's FractionDigits and whether it is set.
func (f *DateTimeFormat) FractionDigits() (int64, bool) {
	f.check()
	return f.digits.figure, f.digits.set
}

// Min answers the format's Min and whether it is set, with no monotonic clock reading.
func (f *DateTimeFormat) Min() (time.Time, bool) { f.check(); return f.b.get(hasMin) }

// ExclusiveMin answers the format's ExclusiveMin and whether it is set.
func (f *DateTimeFormat) ExclusiveMin() (time.Time, bool) { f.check(); return f.b.get(hasExclusiveMin) }

// Max answers the format's Max and whether it is set.
func (f *DateTimeFormat) Max() (time.Time, bool) { f.check(); return f.b.get(hasMax) }

// ExclusiveMax answers the format's ExclusiveMax and whether it is set.
func (f *DateTimeFormat) ExclusiveMax() (time.Time, bool) { f.check(); return f.b.get(hasExclusiveMax) }

// A DateTimeReadRefusal makes the error that a refused read of a [DateTimeFormat] returns, as an
// [TimeReadRefusal] does for a time.
type DateTimeReadRefusal interface {
	// Syntax is the error for text[from:to], which is no date-time.
	Syntax(text string, from, to int, f *DateTimeFormat, reason Reason, index int) error
	// Limit is the error for text[from:to], a date-time past a limit of the library.
	Limit(text string, from, to int, f *DateTimeFormat, limit Limit, bound int64, index int) error
	// FractionDigits is the error for text[from:to], a date-time whose fraction is not a whole
	// number of 10^-bound seconds.
	FractionDigits(text string, from, to int, f *DateTimeFormat, bound int64) error
	// Bound is the error for text[from:to], a date-time outside the bound that the constraint
	// names.
	Bound(text string, from, to int, f *DateTimeFormat, constraint Constraint, bound time.Time) error
}

// A DateTimeWriteRefusal makes the error that a refused write of a [DateTimeFormat] returns, as an
// [TimeWriteRefusal] does for a time, and for a time.Time that the form cannot spell.
type DateTimeWriteRefusal interface {
	// Syntax is the error for a text given to [DateTimeFormat.AppendString] that the format's read
	// refuses.
	Syntax(text string, f *DateTimeFormat, reason Reason, index int) error
	// Limit is the error for a text given to [DateTimeFormat.AppendString] that is past a limit.
	Limit(text string, f *DateTimeFormat, limit Limit, bound int64, index int) error
	// FractionDigits is the error for a write whose fraction is not a whole number of 10^-bound
	// seconds. The text is the caller's own string, or the text that a write of a value would have
	// appended, made for the call alone.
	FractionDigits(text string, f *DateTimeFormat, bound int64) error
	// Bound is the error for a write whose instant is outside the bound that the constraint names.
	Bound(text string, f *DateTimeFormat, constraint Constraint, bound time.Time) error
	// Unwritable is the error for a write of a time.Time that the form cannot spell, for the
	// reason: a year outside 0000 to 9999, an offset of 24 hours or more, or an offset of some
	// seconds. It is handed nothing of the value.
	Unwritable(f *DateTimeFormat, reason TextReason) error
}

// judgeInstant says why a date-time's value is refused by the options: FractionDigits, then the
// bounds.
func (f *DateTimeFormat) judgeInstant(nanosecond int, sec int64) judged {
	if f.digits.broken(nanosecond) {
		return judged{kind: refusedFraction, word: string(ConstraintFractionDigits)}
	}
	if c, bad := f.b.violation(instant{sec: sec, nsec: nanosecond}, compareInstants); bad {
		return judged{kind: refusedBound, word: string(c)}
	}
	return judged{}
}

// secondsOf is the instant of a date-time's fields in seconds from 1970 at UTC.
func secondsOf(year int64, month, day, hour, minute, second, offsetMinutes int) int64 {
	return daysFromCivil(year, month, day)*86400 + int64(hour*3600+minute*60+second) - int64(offsetMinutes)*60
}

func judgeDateTime[T text](f *DateTimeFormat, part T) (fields, judged) {
	f.check()
	r, reason, index := scanFields(part, kindDateTime)
	if reason != "" {
		return r, scanned(reason, index)
	}
	if !f.digits.set && f.b.set == 0 {
		// No option judges the value, so its instant is not made.
		return r, judged{}
	}
	return r, f.judgeInstant(r.nanosecond, secondsOf(int64(r.year), r.month, r.day, r.hour, r.minute,
		r.second, r.offset))
}

func refuseDateTimeRead[T text](f *DateTimeFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return libraryError(j, from+j.index, whatDateTime, false, f.digits.figureOf(j), -1)
	}
	s := handed(text, to)
	switch j.kind {
	case refusedBound:
		return answered(f.read.Bound(s, from, to, f, j.constraint(), f.b.bound(j.constraint())),
			"DateTimeReadRefusal", "Bound")
	case refusedFraction:
		return answered(f.read.FractionDigits(s, from, to, f, f.digits.figure),
			"DateTimeReadRefusal", "FractionDigits")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), false)
		return answered(f.read.Limit(s, from, to, f, limit, bound, from+j.index), "DateTimeReadRefusal", "Limit")
	}
	return answered(f.read.Syntax(s, from, to, f, j.reason(), from+j.index), "DateTimeReadRefusal", "Syntax")
}

// refuseWrite makes the error of a write refused, as [TimeFormat]'s does.
func (f *DateTimeFormat) refuseWrite(j judged, given string, made []byte) error {
	if f.write == nil {
		return libraryError(j, j.index, whatDateTime, false, f.digits.figureOf(j), -1)
	}
	switch j.kind {
	case refusedUnwritable:
		return answered(f.write.Unwritable(f, j.unwritable()), "DateTimeWriteRefusal", "Unwritable")
	case refusedBound:
		return answered(f.write.Bound(spelled(given, made), f, j.constraint(), f.b.bound(j.constraint())),
			"DateTimeWriteRefusal", "Bound")
	case refusedFraction:
		return answered(f.write.FractionDigits(spelled(given, made), f, f.digits.figure), "DateTimeWriteRefusal", "FractionDigits")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), false)
		return answered(f.write.Limit(spelled(given, made), f, limit, bound, j.index), "DateTimeWriteRefusal", "Limit")
	}
	return answered(f.write.Syntax(spelled(given, made), f, j.reason(), j.index), "DateTimeWriteRefusal", "Syntax")
}

// civil is a date-time's fields as a write spells them.
type civil struct {
	year                                                 int64
	month, day, hour, minute, second, nanosecond, offset int // offset in seconds
	unknown                                              bool
}

func civilOfTime(t time.Time) civil {
	year, month, day, hour, minute, second, nanosecond, offset := civilOf(t)
	return civil{year, month, day, hour, minute, second, nanosecond, offset, t.Location() == unknownOffset}
}

// spellable says why the form cannot spell the fields, or nothing: a year outside 0000 to 9999,
// then an offset of 24 hours or more, then one of some seconds.
func (c civil) spellable() judged {
	switch {
	case c.year < 0 || c.year > 9999:
		return judged{kind: refusedUnwritable, word: string(TextReasonYear)}
	case c.offset <= -86400 || c.offset >= 86400:
		return judged{kind: refusedUnwritable, word: string(TextReasonOffsetRange)}
	case c.offset%60 != 0:
		return judged{kind: refusedUnwritable, word: string(TextReasonOffsetSeconds)}
	}
	return judged{}
}

func (f *DateTimeFormat) judgeCivil(c civil) judged {
	if j := c.spellable(); !j.ok() {
		return j
	}
	return f.judgeInstant(c.nanosecond, secondsOf(c.year, c.month, c.day, c.hour, c.minute, c.second, c.offset/60))
}

func (c civil) appendTo(b []byte, z ZReading) []byte {
	b = appendDate(b, int(c.year), c.month, c.day)
	b = append(b, 'T')
	return appendTime(b, c.hour, c.minute, c.second, c.nanosecond, c.offset/60, c.unknown, z)
}

func (f *DateTimeFormat) appendCivil(dst []byte, c civil) ([]byte, error) {
	if j := f.judgeCivil(c); !j.ok() {
		var b [35]byte
		var made []byte
		if j.kind != refusedUnwritable {
			made = c.appendTo(b[:0], f.z)
		}
		return dst, f.refuseWrite(j, "", made)
	}
	return c.appendTo(slices.Grow(dst, 35), f.z), nil
}

// Append appends the date-time's text to dst, as RFC 3339 section 5.6 writes one, and answers the
// longer slice: "T" and "Z" in upper case, the fraction in the fewest digits that state it and
// none for zero, and the offset of the time.Time at its instant. The offset of zero is spelled as
// the format's [ZReading] says: under the default, "Z" where the location is [UnknownOffset] and
// "+00:00" for a known zero, time.UTC among them; under [ZReadingRFC3339] a known zero is "Z" and
// the unknown offset "-00:00".
//
// A time.Time holds what the form cannot write, and none of it is written in silence, as the host's
// Format writes it. A year outside 0000 to 9999, that of the time.Time in its own offset and not at
// UTC, is refused through the DateTimeWriteRefusal's Unwritable, by default a [*TextError] of
// [TextReasonYear]; an offset of 24 hours or more with [TextReasonOffsetRange]; and an offset of
// whole minutes and some seconds, as Monrovia's of 1960 is, with [TextReasonOffsetSeconds], the
// first in that order. Then a time.Time that the options refuse, by default with a
// [*ConstraintError]. A refused write answers dst unchanged. A monotonic clock reading is not read.
func (f *DateTimeFormat) Append(dst []byte, t time.Time) ([]byte, error) {
	f.check()
	return f.appendCivil(dst, civilOfTime(t))
}

// AppendFields appends the text of the date-time of the fields: the date's as [NewDate] takes them
// and the time's as [NewOffsetTime] does, as [DateTimeFormat.Append] writes a date-time. Fields
// that make no date-time are refused with a [*RangeError] that names the first of them, before
// anything else is judged and through no refusal; then a year outside 0000 to 9999 is unwritable,
// and the options are judged. A refused write answers dst unchanged.
func (f *DateTimeFormat) AppendFields(dst []byte, year int64, month, day, hour, minute, second, nanosecond,
	offsetMinutes int, unknownOffset bool) ([]byte, error) {
	f.check()
	if field := dateTimeFieldFault(year, month, day, hour, minute, second, nanosecond, offsetMinutes,
		unknownOffset); field != "" {
		return dst, &RangeError{Field: field}
	}
	return f.appendCivil(dst, civil{year, month, day, hour, minute, second, nanosecond, offsetMinutes * 60,
		unknownOffset})
}

// dateTimeFieldFault is the first field of a date-time that is outside what it can be, or "" where
// none is.
func dateTimeFieldFault(year int64, month, day, hour, minute, second, nanosecond, offsetMinutes int,
	unknownOffset bool) Field {
	if field := dateFieldFault(year, month, day); field != "" {
		return field
	}
	return timeFieldFault(hour, minute, second, nanosecond, offsetMinutes, unknownOffset)
}

// AppendString appends text as it is to dst, where [DateTimeFormat.ParseString] reads it, and
// refuses it where that read does, through the DateTimeWriteRefusal, each method handed the
// caller's own string. A refused write answers dst unchanged.
func (f *DateTimeFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeDateTime(f, text); !j.ok() {
		return dst, f.refuseWrite(j, text, nil)
	}
	return append(dst, text...), nil
}

// Writable reports whether [DateTimeFormat.Append] writes the time.Time. It makes nothing and calls
// no refusal.
func (f *DateTimeFormat) Writable(t time.Time) bool {
	f.check()
	return f.judgeCivil(civilOfTime(t)).ok()
}

// WritableFields reports whether [DateTimeFormat.AppendFields] writes the fields.
func (f *DateTimeFormat) WritableFields(year int64, month, day, hour, minute, second, nanosecond,
	offsetMinutes int, unknownOffset bool) bool {
	f.check()
	return dateTimeFieldFault(year, month, day, hour, minute, second, nanosecond, offsetMinutes,
		unknownOffset) == "" && f.judgeCivil(civil{year, month, day, hour, minute, second, nanosecond,
		offsetMinutes * 60, unknownOffset}).ok()
}

// WritableString reports whether [DateTimeFormat.AppendString] writes text, which is where
// [DateTimeFormat.Valid] reads it.
func (f *DateTimeFormat) WritableString(text string) bool { return f.Valid(text) }
