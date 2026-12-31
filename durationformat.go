package datetime

import (
	"fmt"
	"time"
)

// DurationOptions are what a [DurationFormat] is made of. An option is unset where it is nil,
// since 0 is a value that a caller sets for each of them but MultipleOf. The zero DurationOptions
// are the standard's reading, to the default length, with the library's errors, which is
// [StandardDuration].
type DurationOptions struct {
	// MinLength admits a text of at least this many code points, 0 or more. Unset admits any
	// length. A text of fewer octets than it is judged unread.
	MinLength *int64
	// MaxLength admits a text of at most this many code points, 1 to 512. Unset is 64. A text of
	// more than four times it in octets is judged unread, and one between is counted.
	MaxLength *int64
	// FractionDigits admits a fraction of a second that is a whole number of 10^-n seconds, n
	// being 0 to 9.
	FractionDigits *int64
	// Min admits the duration and the longer ones, by the signed length.
	Min *time.Duration
	// ExclusiveMin admits the durations longer than it. It is not set beside Min.
	ExclusiveMin *time.Duration
	// Max admits the duration and the shorter ones.
	Max *time.Duration
	// ExclusiveMax admits the durations shorter than it. It is not set beside Max.
	ExclusiveMax *time.Duration
	// MultipleOf admits a duration whose magnitude is a whole multiple of it, which is more than
	// 0.
	MultipleOf *time.Duration
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError], a [*LimitError] or a [*ConstraintError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	ReadRefusal DurationReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, of the same types or a [*TextError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	WriteRefusal DurationWriteRefusal
}

// A DurationFormat reads a duration's text to a time.Duration and writes one, under the options it
// was made of. It is immutable and keeps nothing of what it reads or writes, so any number of
// goroutines may share one.
//
// [NewDurationFormat] makes one, and [StandardDuration] is the one of no option. The zero
// DurationFormat is none that a caller made, and panics where it is used. == of two does not
// compile; two *DurationFormat are equal where they are the same format.
type DurationFormat struct {
	// Formats made from different options may admit the same texts, and == would tell them apart.
	_ [0]func()

	made        bool
	least, most int64
	digits      digits
	b           bounds[time.Duration, int64]
	multiple    time.Duration // 0 where it is unset, which no caller can set.
	read        DurationReadRefusal
	write       DurationWriteRefusal
}

// StandardDuration is the format of a duration of no option: a dayTimeDuration of XML Schema or a
// week of RFC 3339 of at most 64 code points, and the library's errors.
var StandardDuration = mustFormat(NewDurationFormat(DurationOptions{}))

func durationKey(d time.Duration) int64 { return int64(d) }

// NewDurationFormat makes the format of the options. It refuses options that admit no text or no
// duration: a MinLength below 0, a MaxLength below 1 or above 512, a MinLength above the
// MaxLength, which is 64 where it is not set, a FractionDigits outside 0 to 9, a MultipleOf of 0
// or below, Min with ExclusiveMin, Max with ExclusiveMax, and a lower bound after the upper, or at
// it where either is exclusive. Beside an error it is nil.
func NewDurationFormat(o DurationOptions) (*DurationFormat, error) {
	least, most, err := lengths(o.MinLength, o.MaxLength)
	if err != nil {
		return nil, err
	}
	d, err := digitsOf(o.FractionDigits)
	if err != nil {
		return nil, err
	}
	var multiple time.Duration
	if o.MultipleOf != nil {
		if *o.MultipleOf <= 0 {
			return nil, fmt.Errorf("datetime: MultipleOf is %d nanoseconds, not above 0", int64(*o.MultipleOf))
		}
		multiple = *o.MultipleOf
	}
	b, err := makeBounds(o.Min, o.ExclusiveMin, o.Max, o.ExclusiveMax, same[time.Duration], durationKey,
		compareInts)
	if err != nil {
		return nil, err
	}
	return &DurationFormat{made: true, least: least, most: most, digits: d, b: b, multiple: multiple, read: o.ReadRefusal,
		write: o.WriteRefusal}, nil
}

func (f *DurationFormat) check() {
	if !f.made {
		panic("datetime: the zero DurationFormat reads and writes nothing; NewDurationFormat makes one")
	}
}

// MinLength answers the least length in code points that the format admits, 0 where MinLength is
// unset.
func (f *DurationFormat) MinLength() int64 { f.check(); return f.least }

// MaxLength answers the greatest length in code points that the format admits, 64 where MaxLength
// is unset.
func (f *DurationFormat) MaxLength() int64 { f.check(); return f.most }

// FractionDigits answers the format's FractionDigits and whether it is set.
func (f *DurationFormat) FractionDigits() (int64, bool) {
	f.check()
	return f.digits.figure, f.digits.set
}

// Min answers the format's Min and whether it is set.
func (f *DurationFormat) Min() (time.Duration, bool) { f.check(); return f.b.get(hasMin) }

// ExclusiveMin answers the format's ExclusiveMin and whether it is set.
func (f *DurationFormat) ExclusiveMin() (time.Duration, bool) {
	f.check()
	return f.b.get(hasExclusiveMin)
}

// Max answers the format's Max and whether it is set.
func (f *DurationFormat) Max() (time.Duration, bool) { f.check(); return f.b.get(hasMax) }

// ExclusiveMax answers the format's ExclusiveMax and whether it is set.
func (f *DurationFormat) ExclusiveMax() (time.Duration, bool) {
	f.check()
	return f.b.get(hasExclusiveMax)
}

// MultipleOf answers the format's MultipleOf and whether it is set.
func (f *DurationFormat) MultipleOf() (time.Duration, bool) {
	f.check()
	return f.multiple, f.multiple != 0
}

// A DurationReadRefusal makes the error that a refused read of a [DurationFormat] returns, as a
// [DateReadRefusal] does for a date.
type DurationReadRefusal interface {
	// Syntax is the error for text[from:to], which is no duration.
	Syntax(text string, from, to int, f *DurationFormat, reason Reason, index int) error
	// Length is the error for text[from:to], whose length of count code points breaks the bound of
	// the constraint, MinLength or MaxLength.
	Length(text string, from, to int, f *DurationFormat, constraint Constraint, count, bound int64) error
	// Limit is the error for text[from:to], a duration past a limit of the library: a fraction of
	// ten digits or more, or more than 2^63 - 1 nanoseconds either side of zero.
	Limit(text string, from, to int, f *DurationFormat, limit Limit, bound int64, index int) error
	// FractionDigits is the error for text[from:to], a duration whose fraction is not a whole
	// number of 10^-bound seconds.
	FractionDigits(text string, from, to int, f *DurationFormat, bound int64) error
	// Bound is the error for text[from:to], a duration outside the bound that the constraint names,
	// or not a whole multiple of MultipleOf.
	Bound(text string, from, to int, f *DurationFormat, constraint Constraint, bound time.Duration) error
}

// A DurationWriteRefusal makes the error that a refused write of a [DurationFormat] returns, as a
// [DateWriteRefusal] does for a date.
type DurationWriteRefusal interface {
	// Syntax is the error for a text given to [DurationFormat.AppendString] that the format's read
	// refuses.
	Syntax(text string, f *DurationFormat, reason Reason, index int) error
	// Length is the error for a write whose text, of count code points, breaks the bound of the
	// constraint. It is handed no text.
	Length(f *DurationFormat, constraint Constraint, count, bound int64) error
	// Limit is the error for a text given to [DurationFormat.AppendString] that is past a limit.
	Limit(text string, f *DurationFormat, limit Limit, bound int64, index int) error
	// FractionDigits is the error for a write whose fraction is not a whole number of 10^-bound
	// seconds. The text is the caller's own string, or the text that a write of a value would have
	// appended, made for the call alone.
	FractionDigits(text string, f *DurationFormat, bound int64) error
	// Bound is the error for a write whose duration is outside the bound that the constraint
	// names, or not a whole multiple of MultipleOf.
	Bound(text string, f *DurationFormat, constraint Constraint, bound time.Duration) error
	// Unwritable is the error for a write of a duration that the form cannot spell, -2^63
	// nanoseconds, for [TextReasonMagnitude]. It is handed nothing of the value.
	Unwritable(f *DurationFormat, reason TextReason) error
}

// judgeNanos says why a duration's value is refused by the options: FractionDigits, the bounds and
// then MultipleOf.
func (f *DurationFormat) judgeNanos(nanos int64) judged {
	if f.digits.broken(fractionOf(nanos)) {
		return judged{kind: refusedFraction, word: string(ConstraintFractionDigits)}
	}
	if c, bad := f.b.violation(nanos, compareInts); bad {
		return judged{kind: refusedBound, word: string(c)}
	}
	if f.multiple != 0 && nanos%int64(f.multiple) != 0 {
		return judged{kind: refusedBound, word: string(ConstraintMultipleOf)}
	}
	return judged{}
}

func (f *DurationFormat) bound(c Constraint) time.Duration {
	if c == ConstraintMultipleOf {
		return f.multiple
	}
	return f.b.bound(c)
}

func (f *DurationFormat) lengthFigure(c Constraint) int64 {
	if c == ConstraintMinLength {
		return f.least
	}
	return f.most
}

// figure is the Bound of the library's error of a refusal: the figure of the option broken, a
// length's or FractionDigits', and -1 for a bound or MultipleOf, which is held in a time.Duration
// and is no whole number.
func (f *DurationFormat) figure(j judged) int64 {
	switch j.kind {
	case refusedLength:
		return f.lengthFigure(j.constraint())
	case refusedFraction:
		return f.digits.figure
	}
	return -1
}

// fractionOf is the nanoseconds of the fraction of a second in a count of them.
func fractionOf(nanos int64) int { return int(nanos % nsPerSecond) }

// judgeDuration says why a duration's text is refused: its length, then its form, then the options.
func judgeDuration[T text](f *DurationFormat, part T) (int64, judged) {
	f.check()
	if c, bad := lengthBroken(f.least, f.most, part); bad {
		return 0, judged{kind: refusedLength, word: string(c)}
	}
	nanos, reason, index := scanDuration(part)
	if reason != "" {
		return 0, scanned(reason, index)
	}
	return nanos, f.judgeNanos(nanos)
}

func refuseDurationRead[T text](f *DurationFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return libraryError(j, from+j.index, whatDuration, false, f.figure(j),
			readCount(text[from:to], j))
	}
	s := handed(text, to)
	switch j.kind {
	case refusedLength:
		return answered(f.read.Length(s, from, to, f, j.constraint(), codePoints(text[from:to]),
			f.lengthFigure(j.constraint())), "DurationReadRefusal", "Length")
	case refusedBound:
		return answered(f.read.Bound(s, from, to, f, j.constraint(), f.bound(j.constraint())),
			"DurationReadRefusal", "Bound")
	case refusedFraction:
		return answered(f.read.FractionDigits(s, from, to, f, f.digits.figure),
			"DurationReadRefusal", "FractionDigits")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), false)
		return answered(f.read.Limit(s, from, to, f, limit, bound, from+j.index), "DurationReadRefusal", "Limit")
	}
	return answered(f.read.Syntax(s, from, to, f, j.reason(), from+j.index), "DurationReadRefusal", "Syntax")
}

// refuseWrite makes the error of a write refused: of the caller's own text, or of made, the text a
// write of a value would have appended, which is ASCII and nil where the write is of a string. A
// text's length is counted only for a refusal of its length.
func (f *DurationFormat) refuseWrite(j judged, given string, made []byte) error {
	if f.write == nil {
		return libraryError(j, j.index, whatDuration, false, f.figure(j),
			writeCount(j, given, made))
	}
	switch j.kind {
	case refusedUnwritable:
		return answered(f.write.Unwritable(f, j.unwritable()), "DurationWriteRefusal", "Unwritable")
	case refusedLength:
		return answered(f.write.Length(f, j.constraint(), lengthOf(given, made), f.lengthFigure(j.constraint())),
			"DurationWriteRefusal", "Length")
	case refusedBound:
		return answered(f.write.Bound(spelled(given, made), f, j.constraint(), f.bound(j.constraint())),
			"DurationWriteRefusal", "Bound")
	case refusedFraction:
		return answered(f.write.FractionDigits(spelled(given, made), f, f.digits.figure), "DurationWriteRefusal", "FractionDigits")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), false)
		return answered(f.write.Limit(spelled(given, made), f, limit, bound, j.index), "DurationWriteRefusal", "Limit")
	}
	return answered(f.write.Syntax(spelled(given, made), f, j.reason(), j.index), "DurationWriteRefusal", "Syntax")
}

// judgeWrite says why the write of a count of nanoseconds is refused: -2^63, which the form cannot
// spell, then the length of its text, then the options. text is the text, which is ASCII.
func (f *DurationFormat) judgeWrite(nanos int64, text []byte) judged {
	if nanos == -1<<63 {
		return judged{kind: refusedUnwritable, word: string(TextReasonMagnitude)}
	}
	if c, bad := lengthBroken(f.least, f.most, text); bad {
		return judged{kind: refusedLength, word: string(c)}
	}
	return f.judgeNanos(nanos)
}

// AppendNanoseconds appends the text of a count of nanoseconds to dst, as [DurationFormat.Append]
// writes the time.Duration of it.
func (f *DurationFormat) AppendNanoseconds(dst []byte, nanoseconds int64) ([]byte, error) {
	f.check()
	var buf [27]byte
	var text []byte
	if nanoseconds != -1<<63 {
		text = appendDuration(buf[:0], nanoseconds)
	}
	if j := f.judgeWrite(nanoseconds, text); !j.ok() {
		return dst, f.refuseWrite(j, "", text)
	}
	return append(dst, text...), nil
}

// Append appends the duration's text to dst, as XML Schema 1.1 Part 2 writes a dayTimeDuration, in
// hours, minutes and seconds, and answers the longer slice: the hours carry every day and week, so
// that 3 weeks are PT504H and no consumer reads a day as 24 hours where the calendar says
// otherwise; components that are zero are left out, and zero is PT0S. The fraction of the seconds
// has the fewest digits that state it.
//
// A time.Duration holds -2^63 nanoseconds, which is one past the library's range of 2^63 - 1 either
// side of zero. It is refused through the DurationWriteRefusal's Unwritable, by default a
// [*TextError] of [TextReasonMagnitude]. Then a text whose length breaks MinLength or MaxLength,
// through its Length, and a duration that the options refuse, by the first of FractionDigits, Min,
// ExclusiveMin, Max, ExclusiveMax and MultipleOf, each by default a [*ConstraintError]. A refused
// write answers dst unchanged.
func (f *DurationFormat) Append(dst []byte, d time.Duration) ([]byte, error) {
	return f.AppendNanoseconds(dst, int64(d))
}

// AppendString appends text as it is to dst, where [DurationFormat.ParseString] reads it, and
// refuses it where that read does, through the DurationWriteRefusal, each method handed the
// caller's own string but Length, which is handed none. A refused write answers dst unchanged.
func (f *DurationFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeDuration(f, text); !j.ok() {
		return dst, f.refuseWrite(j, text, nil)
	}
	return append(dst, text...), nil
}

// Writable reports whether [DurationFormat.Append] writes the duration. It makes nothing and calls
// no refusal.
func (f *DurationFormat) Writable(d time.Duration) bool { return f.WritableNanoseconds(int64(d)) }

// WritableNanoseconds reports whether [DurationFormat.AppendNanoseconds] writes the count.
func (f *DurationFormat) WritableNanoseconds(nanoseconds int64) bool {
	f.check()
	var buf [27]byte
	var text []byte
	if nanoseconds != -1<<63 {
		text = appendDuration(buf[:0], nanoseconds)
	}
	return f.judgeWrite(nanoseconds, text).ok()
}

// WritableString reports whether [DurationFormat.AppendString] writes text, which is where
// [DurationFormat.Valid] reads it.
func (f *DurationFormat) WritableString(text string) bool { return f.Valid(text) }
