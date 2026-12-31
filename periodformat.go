package datetime

import "fmt"

// PeriodOptions are what a [PeriodFormat] is made of. An option is unset where it is nil. The zero
// PeriodOptions are the standard's reading, to the default length, with the library's errors,
// which is [StandardPeriod].
type PeriodOptions struct {
	// MinLength admits a text of at least this many code points, 0 or more. Unset admits any
	// length. A text of fewer octets than it is judged unread.
	MinLength *int64
	// MaxLength admits a text of at most this many code points, 1 to 512. Unset is 64. A text of
	// more than four times it in octets is judged unread, and one between is counted.
	MaxLength *int64
	// Min admits the period and the longer ones, by the signed months.
	Min *Period
	// ExclusiveMin admits the periods longer than it. It is not set beside Min.
	ExclusiveMin *Period
	// Max admits the period and the shorter ones.
	Max *Period
	// ExclusiveMax admits the periods shorter than it. It is not set beside Max.
	ExclusiveMax *Period
	// MultipleOf admits a period whose magnitude is a whole multiple of it, which is more than 0
	// months.
	MultipleOf *Period
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError], a [*LimitError] or a [*ConstraintError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	ReadRefusal PeriodReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, of the same types.
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	WriteRefusal PeriodWriteRefusal
}

// A PeriodFormat reads a period's text to a [Period] and writes one, under the options it was made
// of. It is immutable and keeps nothing of what it reads or writes, so any number of goroutines may
// share one.
//
// [NewPeriodFormat] makes one, and [StandardPeriod] is the one of no option. The zero PeriodFormat
// is none that a caller made, and panics where it is used. == of two does not compile; two
// *PeriodFormat are equal where they are the same format.
type PeriodFormat struct {
	// Formats made from different options may admit the same texts, and == would tell them apart.
	_ [0]func()

	made        bool
	least, most int64
	b           bounds[Period, int64]
	multiple    int32 // 0 where it is unset, which no caller can set.
	read        PeriodReadRefusal
	write       PeriodWriteRefusal
}

// StandardPeriod is the format of a period of no option: a yearMonthDuration of XML Schema of at
// most 64 code points, and the library's errors.
var StandardPeriod = mustFormat(NewPeriodFormat(PeriodOptions{}))

func periodKey(p Period) int64 { return int64(p.months) }

// NewPeriodFormat makes the format of the options. It refuses options that admit no text or no
// period, as [NewDurationFormat] does, with a MultipleOf of 0 months or fewer. Beside an error it
// is nil.
func NewPeriodFormat(o PeriodOptions) (*PeriodFormat, error) {
	least, most, err := lengths(o.MinLength, o.MaxLength)
	if err != nil {
		return nil, err
	}
	var multiple int32
	if o.MultipleOf != nil {
		if o.MultipleOf.months <= 0 {
			return nil, fmt.Errorf("datetime: MultipleOf is %d months, not above 0", o.MultipleOf.months)
		}
		multiple = o.MultipleOf.months
	}
	b, err := makeBounds(o.Min, o.ExclusiveMin, o.Max, o.ExclusiveMax, same[Period], periodKey, compareInts)
	if err != nil {
		return nil, err
	}
	return &PeriodFormat{made: true, least: least, most: most, b: b, multiple: multiple,
		read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

func (f *PeriodFormat) check() {
	if !f.made {
		panic("datetime: the zero PeriodFormat reads and writes nothing; NewPeriodFormat makes one")
	}
}

// MinLength answers the least length in code points that the format admits, 0 where MinLength is
// unset.
func (f *PeriodFormat) MinLength() int64 { f.check(); return f.least }

// MaxLength answers the greatest length in code points that the format admits, 64 where MaxLength
// is unset.
func (f *PeriodFormat) MaxLength() int64 { f.check(); return f.most }

// Min answers the format's Min and whether it is set.
func (f *PeriodFormat) Min() (Period, bool) { f.check(); return f.b.get(hasMin) }

// ExclusiveMin answers the format's ExclusiveMin and whether it is set.
func (f *PeriodFormat) ExclusiveMin() (Period, bool) { f.check(); return f.b.get(hasExclusiveMin) }

// Max answers the format's Max and whether it is set.
func (f *PeriodFormat) Max() (Period, bool) { f.check(); return f.b.get(hasMax) }

// ExclusiveMax answers the format's ExclusiveMax and whether it is set.
func (f *PeriodFormat) ExclusiveMax() (Period, bool) { f.check(); return f.b.get(hasExclusiveMax) }

// MultipleOf answers the format's MultipleOf and whether it is set.
func (f *PeriodFormat) MultipleOf() (Period, bool) {
	f.check()
	return Period{months: f.multiple}, f.multiple != 0
}

// A PeriodReadRefusal makes the error that a refused read of a [PeriodFormat] returns, as a
// [DurationReadRefusal] does for a duration.
type PeriodReadRefusal interface {
	// Syntax is the error for text[from:to], which is no period.
	Syntax(text string, from, to int, f *PeriodFormat, reason Reason, index int) error
	// Length is the error for text[from:to], whose length of count code points breaks the bound of
	// the constraint.
	Length(text string, from, to int, f *PeriodFormat, constraint Constraint, count, bound int64) error
	// Limit is the error for text[from:to], a period of more than 2147483647 months or of less
	// than -2147483648.
	Limit(text string, from, to int, f *PeriodFormat, limit Limit, bound int64, index int) error
	// Bound is the error for text[from:to], a period outside the bound that the constraint names,
	// or not a whole multiple of MultipleOf.
	Bound(text string, from, to int, f *PeriodFormat, constraint Constraint, bound Period) error
}

// A PeriodWriteRefusal makes the error that a refused write of a [PeriodFormat] returns, as a
// [DurationWriteRefusal] does for a duration. Every Period has a text, so none is unwritable.
type PeriodWriteRefusal interface {
	// Syntax is the error for a text given to [PeriodFormat.AppendString] that the format's read
	// refuses.
	Syntax(text string, f *PeriodFormat, reason Reason, index int) error
	// Length is the error for a write whose text, of count code points, breaks the bound of the
	// constraint. It is handed no text.
	Length(f *PeriodFormat, constraint Constraint, count, bound int64) error
	// Limit is the error for a text given to [PeriodFormat.AppendString] that is past a limit.
	Limit(text string, f *PeriodFormat, limit Limit, bound int64, index int) error
	// Bound is the error for a write whose period is outside the bound that the constraint names,
	// or not a whole multiple of MultipleOf. The text is the caller's own string, or the text that
	// a write of a value would have appended, made for the call alone.
	Bound(text string, f *PeriodFormat, constraint Constraint, bound Period) error
}

// judgeMonths says why a period's value is refused by the options: the bounds, then MultipleOf.
func (f *PeriodFormat) judgeMonths(months int64) judged {
	if c, bad := f.b.violation(months, compareInts); bad {
		return judged{kind: refusedBound, word: string(c)}
	}
	if f.multiple != 0 && months%int64(f.multiple) != 0 {
		return judged{kind: refusedBound, word: string(ConstraintMultipleOf)}
	}
	return judged{}
}

func (f *PeriodFormat) bound(c Constraint) Period {
	if c == ConstraintMultipleOf {
		return Period{months: f.multiple}
	}
	return f.b.bound(c)
}

func (f *PeriodFormat) lengthFigure(c Constraint) int64 {
	if c == ConstraintMinLength {
		return f.least
	}
	return f.most
}

// figure is the Bound of the library's error of a refusal: the figure of a length broken, and -1
// for a bound or MultipleOf, which is held in a Period and is no whole number.
func (f *PeriodFormat) figure(j judged) int64 {
	if j.kind == refusedLength {
		return f.lengthFigure(j.constraint())
	}
	return -1
}

// judgePeriod says why a period's text is refused: its length, then its form, then the options. A
// period's limit names the side of zero, so the judgement keeps whether the text is negative.
func judgePeriod[T text](f *PeriodFormat, part T) (int64, judged) {
	f.check()
	if c, bad := lengthBroken(f.least, f.most, part); bad {
		return 0, judged{kind: refusedLength, word: string(c)}
	}
	months, reason, index := scanPeriod(part)
	if reason != "" {
		return 0, scanned(reason, index)
	}
	return months, f.judgeMonths(months)
}

// negativeText says whether the text of a period refused for a limit is negative, which names the
// side of zero of the limit's figure. A text refused for its length is never read here.
func negativeText[T text](part T, j judged) bool {
	return j.kind == refusedLimit && len(part) > 0 && part[0] == '-'
}

func refusePeriodRead[T text](f *PeriodFormat, text T, from, to int, j judged) error {
	negative := negativeText(text[from:to], j)
	if f.read == nil {
		return libraryError(j, from+j.index, whatPeriod, negative, f.figure(j),
			readCount(text[from:to], j))
	}
	s := handed(text, to)
	switch j.kind {
	case refusedLength:
		return answered(f.read.Length(s, from, to, f, j.constraint(), codePoints(text[from:to]),
			f.lengthFigure(j.constraint())), "PeriodReadRefusal", "Length")
	case refusedBound:
		return answered(f.read.Bound(s, from, to, f, j.constraint(), f.bound(j.constraint())),
			"PeriodReadRefusal", "Bound")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), negative)
		return answered(f.read.Limit(s, from, to, f, limit, bound, from+j.index), "PeriodReadRefusal", "Limit")
	}
	return answered(f.read.Syntax(s, from, to, f, j.reason(), from+j.index), "PeriodReadRefusal", "Syntax")
}

// refuseWrite makes the error of a write refused, as [DurationFormat]'s does.
func (f *PeriodFormat) refuseWrite(j judged, given string, made []byte, negative bool) error {
	if f.write == nil {
		return libraryError(j, j.index, whatPeriod, negative, f.figure(j),
			writeCount(j, given, made))
	}
	switch j.kind {
	case refusedLength:
		return answered(f.write.Length(f, j.constraint(), lengthOf(given, made), f.lengthFigure(j.constraint())),
			"PeriodWriteRefusal", "Length")
	case refusedBound:
		return answered(f.write.Bound(spelled(given, made), f, j.constraint(), f.bound(j.constraint())),
			"PeriodWriteRefusal", "Bound")
	case refusedLimit:
		limit, bound := limitOf(j.reason(), negative)
		return answered(f.write.Limit(spelled(given, made), f, limit, bound, j.index), "PeriodWriteRefusal", "Limit")
	}
	return answered(f.write.Syntax(spelled(given, made), f, j.reason(), j.index), "PeriodWriteRefusal", "Syntax")
}

func (f *PeriodFormat) judgeWrite(months int32, text []byte) judged {
	if c, bad := lengthBroken(f.least, f.most, text); bad {
		return judged{kind: refusedLength, word: string(c)}
	}
	return f.judgeMonths(int64(months))
}

// AppendMonths appends the text of a signed count of months to dst, as [PeriodFormat.Append] writes
// the Period of it.
func (f *PeriodFormat) AppendMonths(dst []byte, months int32) ([]byte, error) {
	f.check()
	var buf [16]byte
	text := appendPeriod(buf[:0], months)
	if j := f.judgeWrite(months, text); !j.ok() {
		return dst, f.refuseWrite(j, "", text, months < 0)
	}
	return append(dst, text...), nil
}

// Append appends the period's text to dst, as XML Schema 1.1 Part 2 Appendix E.2's
// duYearMonthCanonicalFragmentMap writes it, in years and months, and answers the longer slice: the
// years carry every twelve months, a component that is zero is left out, and zero is P0M. Every
// Period has a text. A text whose length breaks MinLength or MaxLength is refused through the
// PeriodWriteRefusal's Length, and a period that the options refuse through its Bound, each by
// default a [*ConstraintError]. A refused write answers dst unchanged.
func (f *PeriodFormat) Append(dst []byte, p Period) ([]byte, error) {
	return f.AppendMonths(dst, p.months)
}

// AppendString appends text as it is to dst, where [PeriodFormat.ParseString] reads it, and refuses
// it where that read does, through the PeriodWriteRefusal, each method handed the caller's own
// string but Length, which is handed none. A refused write answers dst unchanged.
func (f *PeriodFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgePeriod(f, text); !j.ok() {
		return dst, f.refuseWrite(j, text, nil, negativeText(text, j))
	}
	return append(dst, text...), nil
}

// Writable reports whether [PeriodFormat.Append] writes the period. It makes nothing and calls no
// refusal.
func (f *PeriodFormat) Writable(p Period) bool { return f.WritableMonths(p.months) }

// WritableMonths reports whether [PeriodFormat.AppendMonths] writes the count.
func (f *PeriodFormat) WritableMonths(months int32) bool {
	f.check()
	var buf [16]byte
	return f.judgeWrite(months, appendPeriod(buf[:0], months)).ok()
}

// WritableString reports whether [PeriodFormat.AppendString] writes text, which is where
// [PeriodFormat.Valid] reads it.
func (f *PeriodFormat) WritableString(text string) bool { return f.Valid(text) }
