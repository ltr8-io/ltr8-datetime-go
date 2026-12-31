package datetime

import (
	"fmt"
	"slices"
	"strconv"
	"time"
)

// The bounds of a count of seconds: the years 0000 to 9999 of the other formats where no bound of a
// side is set, and the widest a bound may be set, the fifteen digits of RFC 9651's Integer.
const (
	epochLeastDefault    = -62167219200
	epochGreatestDefault = 253402300799
	epochWidest          = 999999999999999
	// epochPast is past every bound, and far from overflow when one more digit is added to it: a
	// count of more digits is held there, so it is refused for its bound and never wraps.
	epochPast = 10 * (epochWidest + 1)
)

// EpochSecondsOptions are what an [EpochSecondsFormat] is made of. An option is unset where it is
// nil, since 0 is a value that a caller sets for each of them. The zero EpochSecondsOptions are the
// form's reading, with no leading zero, the years 0000 to 9999 and the default length, with the
// library's errors, which is [StandardEpochSeconds].
type EpochSecondsOptions struct {
	// AllowLeadingZeros admits a count led by zeros: "007" is 7 and "-00" is 0. Off, a text led by
	// "0" and more is refused for [ReasonDigit] at the character after that "0". A write writes no
	// leading zero either way.
	AllowLeadingZeros bool
	// MinLength admits a text of at least this many code points, 0 or more. Unset admits any
	// length.
	MinLength *int64
	// MaxLength admits a text of at most this many code points, 1 to 512. Unset is 64.
	MaxLength *int64
	// MaxDigits admits a count of at most this many digits as written, 1 to 512: leading zeros
	// among them and the sign not, as RFC 9651 section 4.2.4 counts an Integer's, so
	// "0000000000000001" has sixteen and "-000000000000001" fifteen. A digit past it is refused for
	// [ReasonDigit] at its place, before the count is judged. Unset is no bound but the length's.
	MaxDigits *int64
	// Min admits the count and the greater ones. It and ExclusiveMin unset, the least count is
	// -62167219200, 0000-01-01T00:00:00Z. A bound is -999999999999999 to 999999999999999.
	Min *int64
	// ExclusiveMin admits the counts greater than it. It is not set beside Min.
	ExclusiveMin *int64
	// Max admits the count and the lesser ones. It and ExclusiveMax unset, the greatest count is
	// 253402300799, 9999-12-31T23:59:59Z.
	Max *int64
	// ExclusiveMax admits the counts lesser than it. It is not set beside Max.
	ExclusiveMax *int64
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError] or a [*ConstraintError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	ReadRefusal EpochSecondsReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, of the same types or a [*TextError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	WriteRefusal EpochSecondsWriteRefusal
}

// An EpochSecondsFormat reads a count of seconds from the epoch, 1970-01-01T00:00:00Z, leap seconds
// not counted, and writes one, under the options it was made of. It is immutable and keeps nothing
// of what it reads or writes, so any number of goroutines may share one.
//
// The form is an optional "-" and one or more ASCII digits, ["-"] 1*DIGIT, with no leading zero but
// "0" itself unless AllowLeadingZeros is set; "-0" is 0. Its one syntax reason is [ReasonDigit]. A
// format of AllowLeadingZeros, MaxDigits 15 and the widest bounds reads RFC 9651's Date after its
// "@", and RFC 7519's NumericDate with no fraction is of the form.
//
// [NewEpochSecondsFormat] makes one, and [StandardEpochSeconds] is the one of no option. The zero
// EpochSecondsFormat is none that a caller made, and panics where it is used. == of two does not
// compile; two *EpochSecondsFormat are equal where they are the same format.
type EpochSecondsFormat struct {
	// Formats made from different options may admit the same texts, and == would tell them apart.
	_ [0]func()

	made        bool
	leading     bool
	least, most int64
	digits      int64 // 0 where it is unset, which no caller can set.
	b           bounds[int64, int64]
	read        EpochSecondsReadRefusal
	write       EpochSecondsWriteRefusal
}

// StandardEpochSeconds is the format of a count of seconds of no option: no leading zero, the years
// 0000 to 9999, at most 64 code points, and the library's errors.
var StandardEpochSeconds = mustFormat(NewEpochSecondsFormat(EpochSecondsOptions{}))

func epochKey(s int64) int64 { return s }

// NewEpochSecondsFormat makes the format of the options. It refuses options that admit no text or
// no count: a MinLength below 0, a MaxLength below 1 or above 512, a MinLength above the MaxLength,
// which is 64 where it is not set, a MaxDigits outside 1 to 512, a bound past -999999999999999 or
// 999999999999999, Min with ExclusiveMin, Max with ExclusiveMax, and a lower bound after the upper,
// or at it where either is exclusive, a side left unset being held at its year 0000 or 9999 as a
// bound set is. Beside an error it is nil.
func NewEpochSecondsFormat(o EpochSecondsOptions) (*EpochSecondsFormat, error) {
	least, most, err := lengths(o.MinLength, o.MaxLength)
	if err != nil {
		return nil, err
	}
	var digits int64
	if o.MaxDigits != nil {
		if *o.MaxDigits < 1 || *o.MaxDigits > maxLengthBound {
			return nil, fmt.Errorf("datetime: MaxDigits is %d, not 1 to %d", *o.MaxDigits, maxLengthBound)
		}
		digits = *o.MaxDigits
	}
	for _, bound := range []struct {
		name  string
		value *int64
	}{{"Min", o.Min}, {"ExclusiveMin", o.ExclusiveMin}, {"Max", o.Max}, {"ExclusiveMax", o.ExclusiveMax}} {
		if bound.value != nil && (*bound.value < -epochWidest || *bound.value > epochWidest) {
			return nil, fmt.Errorf("datetime: %s is %d, past %d seconds either side of the epoch, the widest a "+
				"bound may be", bound.name, *bound.value, int64(epochWidest))
		}
	}
	lower, upper := o.Min, o.Max
	if o.Min == nil && o.ExclusiveMin == nil {
		lower = new(int64(epochLeastDefault))
	}
	if o.Max == nil && o.ExclusiveMax == nil {
		upper = new(int64(epochGreatestDefault))
	}
	b, err := makeBounds(lower, o.ExclusiveMin, upper, o.ExclusiveMax, same[int64], epochKey, compareInts)
	if err != nil {
		return nil, err
	}
	return &EpochSecondsFormat{made: true, leading: o.AllowLeadingZeros, least: least, most: most,
		digits: digits, b: b, read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

func (f *EpochSecondsFormat) check() {
	if !f.made {
		panic("datetime: the zero EpochSecondsFormat reads and writes nothing; NewEpochSecondsFormat makes one")
	}
}

// AllowLeadingZeros answers whether the format reads a count led by zeros.
func (f *EpochSecondsFormat) AllowLeadingZeros() bool { f.check(); return f.leading }

// MinLength answers the least length in code points that the format admits, 0 where MinLength is
// unset.
func (f *EpochSecondsFormat) MinLength() int64 { f.check(); return f.least }

// MaxLength answers the greatest length in code points that the format admits, 64 where MaxLength
// is unset.
func (f *EpochSecondsFormat) MaxLength() int64 { f.check(); return f.most }

// MaxDigits answers the format's MaxDigits and whether it is set.
func (f *EpochSecondsFormat) MaxDigits() (int64, bool) { f.check(); return f.digits, f.digits != 0 }

// Min answers the least count that the format admits, as it is in force: the Min given, or
// -62167219200, the year 0000's first second, where no lower bound is set. Its bool is false where
// ExclusiveMin is set, which then holds.
func (f *EpochSecondsFormat) Min() (int64, bool) { f.check(); return f.b.get(hasMin) }

// ExclusiveMin answers the format's ExclusiveMin and whether it is set.
func (f *EpochSecondsFormat) ExclusiveMin() (int64, bool) {
	f.check()
	return f.b.get(hasExclusiveMin)
}

// Max answers the greatest count that the format admits, as it is in force: the Max given, or
// 253402300799, the year 9999's last second, where no upper bound is set. Its bool is false where
// ExclusiveMax is set, which then holds.
func (f *EpochSecondsFormat) Max() (int64, bool) { f.check(); return f.b.get(hasMax) }

// ExclusiveMax answers the format's ExclusiveMax and whether it is set.
func (f *EpochSecondsFormat) ExclusiveMax() (int64, bool) {
	f.check()
	return f.b.get(hasExclusiveMax)
}

// An EpochSecondsReadRefusal makes the error that a refused read of an [EpochSecondsFormat]
// returns, as a [DateReadRefusal] does for a date.
type EpochSecondsReadRefusal interface {
	// Syntax is the error for text[from:to], which is no count, for [ReasonDigit], the one reason.
	// A digit past MaxDigits comes to MaxDigits, and not here.
	Syntax(text string, from, to int, f *EpochSecondsFormat, reason Reason, index int) error
	// MaxDigits is the error for text[from:to], a run of digits longer than bound, the format's
	// MaxDigits: the library's error is the syntax refusal [ReasonDigit] at index, the first digit
	// past it.
	MaxDigits(text string, from, to int, f *EpochSecondsFormat, bound int64, index int) error
	// Length is the error for text[from:to], whose length of count code points breaks the bound of
	// the constraint, MinLength or MaxLength.
	Length(text string, from, to int, f *EpochSecondsFormat, constraint Constraint, count, bound int64) error
	// Bound is the error for text[from:to], a count outside the bound that the constraint names,
	// whose value is bound: where no bound of that side is set, the year 0000's or 9999's.
	Bound(text string, from, to int, f *EpochSecondsFormat, constraint Constraint, bound int64) error
}

// An EpochSecondsWriteRefusal makes the error that a refused write of an [EpochSecondsFormat]
// returns, as a [DateWriteRefusal] does for a date.
type EpochSecondsWriteRefusal interface {
	// Syntax is the error for a text given to [EpochSecondsFormat.AppendString] that the format's
	// read refuses.
	Syntax(text string, f *EpochSecondsFormat, reason Reason, index int) error
	// MaxDigits is the error for a write whose text has more digits than bound, the format's
	// MaxDigits, the first past them at index. The text is the caller's own string, or the text
	// that a write of a value would have appended, made for the call alone.
	MaxDigits(text string, f *EpochSecondsFormat, bound int64, index int) error
	// Length is the error for a write whose text, of count code points, breaks the bound of the
	// constraint. It is handed no text.
	Length(f *EpochSecondsFormat, constraint Constraint, count, bound int64) error
	// Bound is the error for a write whose count is outside the bound that the constraint names.
	Bound(text string, f *EpochSecondsFormat, constraint Constraint, bound int64) error
	// Unwritable is the error for a write of a time.Time that the form cannot spell, one with a
	// fraction of a second, for [TextReasonFraction]. It is handed nothing of the value.
	Unwritable(f *EpochSecondsFormat, reason TextReason) error
}

// scanEpochSeconds reads the form of a count over part: the count, held at ±epochPast past it, or
// a fault at an index and whether it is a digit past MaxDigits.
func scanEpochSeconds[T text](part T, leading bool, maxDigits int64) (count int64, index int, past bool,
	ok bool) {
	i := 0
	negative := i < len(part) && part[i] == '-'
	if negative {
		i++
	}
	if i == len(part) || !isDigit(part[i]) {
		return 0, i, false, false
	}
	start := i
	if !leading && part[i] == '0' {
		// 0 alone is a count; anything after it, a digit among them, is refused where it stands.
		if i+1 < len(part) {
			return 0, i + 1, false, false
		}
		return 0, 0, false, true
	}
	end := len(part)
	if maxDigits != 0 && int64(end-start) > maxDigits {
		end = start + int(maxDigits)
	}
	for ; i < end; i++ {
		c := part[i]
		if !isDigit(c) {
			return 0, i, false, false
		}
		count = min(count*10+int64(c-'0'), epochPast)
	}
	if end < len(part) {
		// The digits that the bound admits end here; what follows is refused, and is a digit past
		// MaxDigits where it is a digit.
		return 0, end, isDigit(part[end]), false
	}
	if negative {
		count = -count
	}
	return count, 0, false, true
}

// judgeSeconds says why a count is refused by the bounds.
func (f *EpochSecondsFormat) judgeSeconds(seconds int64) judged {
	if c, bad := f.b.violation(seconds, compareInts); bad {
		return judged{kind: refusedBound, word: string(c)}
	}
	return judged{}
}

// judgeEpochSeconds says why a count's text is refused: its length, then its form, then the bounds.
func judgeEpochSeconds[T text](f *EpochSecondsFormat, part T) (int64, judged) {
	f.check()
	if c, bad := lengthBroken(f.least, f.most, part); bad {
		return 0, judged{kind: refusedLength, word: string(c)}
	}
	count, index, past, ok := scanEpochSeconds(part, f.leading, f.digits)
	if !ok {
		if past {
			return 0, judged{kind: refusedDigits, index: index}
		}
		return 0, scanned(ReasonDigit, index)
	}
	return count, f.judgeSeconds(count)
}

func (f *EpochSecondsFormat) bound(c Constraint) int64 { return f.b.bound(c) }

func (f *EpochSecondsFormat) lengthFigure(c Constraint) int64 {
	if c == ConstraintMinLength {
		return f.least
	}
	return f.most
}

// figure is the Bound of the library's error of a refusal: the figure of the option broken, a
// length's, or a bound's count of seconds as the caller gave it, the default's where no bound of
// that side is set, which is what the EpochSecondsReadRefusal's Bound is handed.
func (f *EpochSecondsFormat) figure(j judged) int64 {
	switch j.kind {
	case refusedLength:
		return f.lengthFigure(j.constraint())
	case refusedBound:
		return f.bound(j.constraint())
	}
	return -1
}

func refuseEpochSecondsRead[T text](f *EpochSecondsFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return libraryError(j, from+j.index, whatEpochSeconds, false, f.figure(j),
			readCount(text[from:to], j))
	}
	s := handed(text, to)
	switch j.kind {
	case refusedLength:
		return answered(f.read.Length(s, from, to, f, j.constraint(), codePoints(text[from:to]),
			f.lengthFigure(j.constraint())), "EpochSecondsReadRefusal", "Length")
	case refusedBound:
		return answered(f.read.Bound(s, from, to, f, j.constraint(), f.bound(j.constraint())),
			"EpochSecondsReadRefusal", "Bound")
	case refusedDigits:
		return answered(f.read.MaxDigits(s, from, to, f, f.digits, from+j.index), "EpochSecondsReadRefusal",
			"MaxDigits")
	}
	return answered(f.read.Syntax(s, from, to, f, j.reason(), from+j.index), "EpochSecondsReadRefusal", "Syntax")
}

// refuseWrite makes the error of a write refused: of the caller's own text, or of made, the text a
// write of a count would have appended, which is ASCII and nil where the write is of a string.
func (f *EpochSecondsFormat) refuseWrite(j judged, given string, made []byte) error {
	if f.write == nil {
		return libraryError(j, j.index, whatEpochSeconds, false, f.figure(j),
			writeCount(j, given, made))
	}
	switch j.kind {
	case refusedUnwritable:
		return answered(f.write.Unwritable(f, j.unwritable()), "EpochSecondsWriteRefusal", "Unwritable")
	case refusedLength:
		return answered(f.write.Length(f, j.constraint(), lengthOf(given, made), f.lengthFigure(j.constraint())),
			"EpochSecondsWriteRefusal", "Length")
	case refusedBound:
		return answered(f.write.Bound(spelled(given, made), f, j.constraint(), f.bound(j.constraint())),
			"EpochSecondsWriteRefusal", "Bound")
	case refusedDigits:
		return answered(f.write.MaxDigits(spelled(given, made), f, f.digits, j.index), "EpochSecondsWriteRefusal",
			"MaxDigits")
	}
	return answered(f.write.Syntax(spelled(given, made), f, j.reason(), j.index), "EpochSecondsWriteRefusal",
		"Syntax")
}

// judgeWrite says why the write of a count is refused: the length of its text, then its digits
// past MaxDigits, then the bounds. text is its text, which is ASCII.
func (f *EpochSecondsFormat) judgeWrite(seconds int64, text []byte) judged {
	if c, bad := lengthBroken(f.least, f.most, text); bad {
		return judged{kind: refusedLength, word: string(c)}
	}
	sign := 0
	if seconds < 0 {
		sign = 1
	}
	if f.digits != 0 && int64(len(text)-sign) > f.digits {
		return judged{kind: refusedDigits, index: sign + int(f.digits)}
	}
	return f.judgeSeconds(seconds)
}

// AppendSeconds appends the text of a count of seconds to dst, and answers the longer slice: "-"
// before a negative count, then its digits with no leading zero, and "0" for zero, which the
// format's read reads back as the same count. A count whose text breaks MinLength or MaxLength is
// refused through the EpochSecondsWriteRefusal's Length, then one of more digits than MaxDigits
// through its MaxDigits, by default a [*SyntaxError] of [ReasonDigit], and then one outside the
// bounds through its Bound, by default a [*ConstraintError]. A refused write answers dst unchanged.
func (f *EpochSecondsFormat) AppendSeconds(dst []byte, seconds int64) ([]byte, error) {
	f.check()
	var buf [20]byte
	text := strconv.AppendInt(buf[:0], seconds, 10)
	if j := f.judgeWrite(seconds, text); !j.ok() {
		return dst, f.refuseWrite(j, "", text)
	}
	return append(slices.Grow(dst, len(text)), text...), nil
}

// Append appends the text of the count of t's seconds from the epoch to dst, as
// [EpochSecondsFormat.AppendSeconds] writes it, whatever t's location. A time.Time with a fraction
// of a second, which the form cannot spell, is refused first, through the
// EpochSecondsWriteRefusal's Unwritable, by default a [*TextError] of [TextReasonFraction]. A
// refused write answers dst unchanged. A monotonic clock reading is not read.
func (f *EpochSecondsFormat) Append(dst []byte, t time.Time) ([]byte, error) {
	f.check()
	if t.Nanosecond() != 0 {
		return dst, f.refuseWrite(judged{kind: refusedUnwritable, word: string(TextReasonFraction)}, "", nil)
	}
	return f.AppendSeconds(dst, t.Unix())
}

// AppendString appends text as it is to dst, where [EpochSecondsFormat.ParseString] reads it, its
// leading zeros among it, and refuses it where that read does, through the
// EpochSecondsWriteRefusal, each method handed the caller's own string but Length, which is handed
// none. A refused write answers dst unchanged.
func (f *EpochSecondsFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeEpochSeconds(f, text); !j.ok() {
		return dst, f.refuseWrite(j, text, nil)
	}
	return append(dst, text...), nil
}

// Writable reports whether [EpochSecondsFormat.Append] writes t. It makes nothing and calls no
// refusal.
func (f *EpochSecondsFormat) Writable(t time.Time) bool {
	f.check()
	return t.Nanosecond() == 0 && f.WritableSeconds(t.Unix())
}

// WritableSeconds reports whether [EpochSecondsFormat.AppendSeconds] writes the count.
func (f *EpochSecondsFormat) WritableSeconds(seconds int64) bool {
	f.check()
	var buf [20]byte
	return f.judgeWrite(seconds, strconv.AppendInt(buf[:0], seconds, 10)).ok()
}

// WritableString reports whether [EpochSecondsFormat.AppendString] writes text, which is where
// [EpochSecondsFormat.Valid] reads it.
func (f *EpochSecondsFormat) WritableString(text string) bool { return f.Valid(text) }
