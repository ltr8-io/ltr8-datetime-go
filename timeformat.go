package datetime

import "slices"

// OffsetTimeOptions are what a [TimeFormat] is made of. An option is unset where it is nil,
// since 0 and a time of 00:00:00+00:00 are values that a caller sets. The bounds are in the order
// of [OffsetTime.Compare]: the time of day at UTC, modulo a day. The zero OffsetTimeOptions are the
// standard's reading with the library's errors, which is [StandardTime].
type OffsetTimeOptions struct {
	// ZReading says what "Z" means: [ZReadingRFC9557], the zero value, or [ZReadingRFC3339]. It
	// refuses no text and moves no bound, and a write spells the offset of zero by it.
	ZReading ZReading
	// FractionDigits admits a fraction that is a whole number of 10^-n seconds, n being 0 to 9.
	FractionDigits *int64
	// Min admits the time and the times after it.
	Min *OffsetTime
	// ExclusiveMin admits the times after it. It is not set beside Min.
	ExclusiveMin *OffsetTime
	// Max admits the time and the times before it.
	Max *OffsetTime
	// ExclusiveMax admits the times before it. It is not set beside Max.
	ExclusiveMax *OffsetTime
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError], a [*LimitError] or a [*ConstraintError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	ReadRefusal TimeReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, of the same types.
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	WriteRefusal TimeWriteRefusal
}

// A TimeFormat reads a time's text to an [OffsetTime] and writes one, under the options it
// was made of. It is immutable and keeps nothing of what it reads or writes, so any number of
// goroutines may share one.
//
// [NewTimeFormat] makes one, and [StandardTime] is the one of no option. The zero
// TimeFormat is none that a caller made, and panics where it is used. == of two does not
// compile; two *TimeFormat are equal where they are the same format.
type TimeFormat struct {
	// Formats made from different options may admit the same texts, and == would tell them apart.
	_ [0]func()

	made   bool
	z      ZReading
	digits digits
	b      bounds[OffsetTime, int64]
	read   TimeReadRefusal
	write  TimeWriteRefusal
}

// StandardTime is the format of a time of no option: RFC 3339 section 5.6's full-time, under
// the default [ZReading], and the library's errors.
var StandardTime = mustFormat(NewTimeFormat(OffsetTimeOptions{}))

func offsetTimeKey(t OffsetTime) int64 { return t.utcOfDay() }

// NewTimeFormat makes the format of the options. It refuses options that admit no time: a
// ZReading that is neither reading, a FractionDigits outside 0 to 9, Min with ExclusiveMin, Max
// with ExclusiveMax, and a lower bound after the upper, or at it where either is exclusive, in the
// order of [OffsetTime.Compare]. The format holds none of the caller's pointers. Beside an error it
// is nil.
func NewTimeFormat(o OffsetTimeOptions) (*TimeFormat, error) {
	if err := checkZReading(o.ZReading); err != nil {
		return nil, err
	}
	d, err := digitsOf(o.FractionDigits)
	if err != nil {
		return nil, err
	}
	b, err := makeBounds(o.Min, o.ExclusiveMin, o.Max, o.ExclusiveMax, same[OffsetTime], offsetTimeKey,
		compareInts)
	if err != nil {
		return nil, err
	}
	return &TimeFormat{made: true, z: o.ZReading, digits: d, b: b, read: o.ReadRefusal,
		write: o.WriteRefusal}, nil
}

func (f *TimeFormat) check() {
	if !f.made {
		panic("datetime: the zero TimeFormat reads and writes nothing; NewTimeFormat makes one")
	}
}

// ZReading answers the format's reading of Z.
func (f *TimeFormat) ZReading() ZReading { f.check(); return f.z }

// FractionDigits answers the format's FractionDigits and whether it is set.
func (f *TimeFormat) FractionDigits() (int64, bool) {
	f.check()
	return f.digits.figure, f.digits.set
}

// Min answers the format's Min and whether it is set.
func (f *TimeFormat) Min() (OffsetTime, bool) { f.check(); return f.b.get(hasMin) }

// ExclusiveMin answers the format's ExclusiveMin and whether it is set.
func (f *TimeFormat) ExclusiveMin() (OffsetTime, bool) {
	f.check()
	return f.b.get(hasExclusiveMin)
}

// Max answers the format's Max and whether it is set.
func (f *TimeFormat) Max() (OffsetTime, bool) { f.check(); return f.b.get(hasMax) }

// ExclusiveMax answers the format's ExclusiveMax and whether it is set.
func (f *TimeFormat) ExclusiveMax() (OffsetTime, bool) {
	f.check()
	return f.b.get(hasExclusiveMax)
}

// A TimeReadRefusal makes the error that a refused read of a [TimeFormat] returns, as
// a [DateReadRefusal] does for a date: each method is handed the very text and the range read, the
// format, and why, and is called only where a read refuses. An error answered must not be nil.
type TimeReadRefusal interface {
	// Syntax is the error for text[from:to], which is no time: why, and where, as a byte index into
	// text.
	Syntax(text string, from, to int, f *TimeFormat, reason Reason, index int) error
	// Limit is the error for text[from:to], a time past a limit of the library, a fraction of ten
	// digits or more: the limit, its figure, and the byte index into text of the first digit past
	// it.
	Limit(text string, from, to int, f *TimeFormat, limit Limit, bound int64, index int) error
	// FractionDigits is the error for text[from:to], a time whose fraction is not a whole number of
	// 10^-bound seconds.
	FractionDigits(text string, from, to int, f *TimeFormat, bound int64) error
	// Bound is the error for text[from:to], a time outside the bound that the constraint names.
	Bound(text string, from, to int, f *TimeFormat, constraint Constraint, bound OffsetTime) error
}

// A TimeWriteRefusal makes the error that a refused write of a [TimeFormat] returns,
// as a [DateWriteRefusal] does for a date. Every OffsetTime has a text, so none is unwritable.
type TimeWriteRefusal interface {
	// Syntax is the error for a text given to [TimeFormat.AppendString] that the format's
	// read refuses for the reason at the byte index into it.
	Syntax(text string, f *TimeFormat, reason Reason, index int) error
	// Limit is the error for a text given to [TimeFormat.AppendString] that is past a limit.
	Limit(text string, f *TimeFormat, limit Limit, bound int64, index int) error
	// FractionDigits is the error for a write whose time has a fraction that is not a whole number
	// of 10^-bound seconds. The text is the caller's own string, or the text that a write of a
	// value would have appended, made for the call alone.
	FractionDigits(text string, f *TimeFormat, bound int64) error
	// Bound is the error for a write whose time is outside the bound that the constraint names.
	Bound(text string, f *TimeFormat, constraint Constraint, bound OffsetTime) error
}

// judgeTime says why the value of a time is refused by the options: FractionDigits, then the
// bounds.
func (f *TimeFormat) judgeTime(nanosecond int, utc int64) judged {
	if f.digits.broken(nanosecond) {
		return judged{kind: refusedFraction, word: string(ConstraintFractionDigits)}
	}
	if c, bad := f.b.violation(utc, compareInts); bad {
		return judged{kind: refusedBound, word: string(c)}
	}
	return judged{}
}

// judgeOffsetTime says why a time's text is refused: its form from the left and its fields, then
// the options.
func judgeOffsetTime[T text](f *TimeFormat, part T) (fields, judged) {
	f.check()
	r, reason, index := scanFields(part, kindTime)
	if reason != "" {
		return r, scanned(reason, index)
	}
	if !f.digits.set && f.b.set == 0 {
		// No option judges the value, so its instant is not made.
		return r, judged{}
	}
	return r, f.judgeTime(r.nanosecond, utcOfDay(r.hour, r.minute, r.second, r.nanosecond, r.offset))
}

func refuseOffsetTimeRead[T text](f *TimeFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return libraryError(j, from+j.index, whatTime, false, f.digits.figureOf(j), -1)
	}
	s := handed(text, to)
	switch j.kind {
	case refusedBound:
		return answered(f.read.Bound(s, from, to, f, j.constraint(), f.b.bound(j.constraint())),
			"TimeReadRefusal", "Bound")
	case refusedFraction:
		return answered(f.read.FractionDigits(s, from, to, f, f.digits.figure),
			"TimeReadRefusal", "FractionDigits")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), false)
		return answered(f.read.Limit(s, from, to, f, limit, bound, from+j.index),
			"TimeReadRefusal", "Limit")
	}
	return answered(f.read.Syntax(s, from, to, f, j.reason(), from+j.index), "TimeReadRefusal", "Syntax")
}

// refuseWrite makes the error of a write refused: of the caller's own text, or of made, the text a
// write of a value would have appended, nil where the write is of a string.
func (f *TimeFormat) refuseWrite(j judged, given string, made []byte) error {
	if f.write == nil {
		return libraryError(j, j.index, whatTime, false, f.digits.figureOf(j), -1)
	}
	switch j.kind {
	case refusedBound:
		return answered(f.write.Bound(spelled(given, made), f, j.constraint(), f.b.bound(j.constraint())),
			"TimeWriteRefusal", "Bound")
	case refusedFraction:
		return answered(f.write.FractionDigits(spelled(given, made), f, f.digits.figure),
			"TimeWriteRefusal", "FractionDigits")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), false)
		return answered(f.write.Limit(spelled(given, made), f, limit, bound, j.index), "TimeWriteRefusal", "Limit")
	}
	return answered(f.write.Syntax(spelled(given, made), f, j.reason(), j.index), "TimeWriteRefusal", "Syntax")
}

// Append appends the time's text to dst, as RFC 3339 section 5.6 writes a full-time, and answers
// the longer slice: the fraction in the fewest digits that state it and none for zero, and the
// offset of zero as the format's [ZReading] says. Under the default the unknown offset is "Z" and a
// known zero "+00:00"; under [ZReadingRFC3339] a known zero is "Z" and the unknown offset "-00:00".
// A time that the format's options refuse is refused through its TimeWriteRefusal, by default
// a [*ConstraintError], with dst unchanged.
func (f *TimeFormat) Append(dst []byte, t OffsetTime) ([]byte, error) {
	f.check()
	if j := f.judgeTime(int(t.nanosecond), t.utcOfDay()); !j.ok() {
		var b [24]byte
		return dst, f.refuseWrite(j, "", t.appendTo(b[:0], f.z))
	}
	return t.appendTo(slices.Grow(dst, 24), f.z), nil
}

// AppendFields appends the text of the time of the fields, as [NewOffsetTime] takes them, as
// [TimeFormat.Append] writes a time. Fields that make no time are refused with a
// [*RangeError] that names the first of them, before anything else is judged and through no
// refusal. A refused write answers dst unchanged.
func (f *TimeFormat) AppendFields(dst []byte, hour, minute, second, nanosecond, offsetMinutes int,
	unknownOffset bool) ([]byte, error) {
	f.check()
	t, err := NewOffsetTime(hour, minute, second, nanosecond, offsetMinutes, unknownOffset)
	if err != nil {
		return dst, err
	}
	return f.Append(dst, t)
}

// AppendString appends text as it is to dst, where [TimeFormat.ParseString] reads it, and
// refuses it where that read does, through the TimeWriteRefusal, each method handed the
// caller's own string. A refused write answers dst unchanged.
func (f *TimeFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeOffsetTime(f, text); !j.ok() {
		return dst, f.refuseWrite(j, text, nil)
	}
	return append(dst, text...), nil
}

// Writable reports whether [TimeFormat.Append] writes the time. It makes nothing and calls no
// refusal.
func (f *TimeFormat) Writable(t OffsetTime) bool {
	f.check()
	return f.judgeTime(int(t.nanosecond), t.utcOfDay()).ok()
}

// WritableFields reports whether [TimeFormat.AppendFields] writes the fields.
func (f *TimeFormat) WritableFields(hour, minute, second, nanosecond, offsetMinutes int,
	unknownOffset bool) bool {
	f.check()
	if timeFieldFault(hour, minute, second, nanosecond, offsetMinutes, unknownOffset) != "" {
		return false
	}
	t, _ := NewOffsetTime(hour, minute, second, nanosecond, offsetMinutes, unknownOffset)
	return f.Writable(t)
}

// WritableString reports whether [TimeFormat.AppendString] writes text, which is where
// [TimeFormat.Valid] reads it.
func (f *TimeFormat) WritableString(text string) bool { return f.Valid(text) }
