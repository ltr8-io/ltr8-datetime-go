package datetime

import "slices"

// DateOptions are what a [DateFormat] is made of: its bounds and its two refusals. A bound is
// unset where it is nil, since a date of any value is one that a caller sets. The zero DateOptions
// are the standard's reading with the library's errors, which is [StandardDate].
type DateOptions struct {
	// Min admits the date and the dates after it.
	Min *Date
	// ExclusiveMin admits the dates after it. It is not set beside Min.
	ExclusiveMin *Date
	// Max admits the date and the dates before it.
	Max *Date
	// ExclusiveMax admits the dates before it. It is not set beside Max.
	ExclusiveMax *Date
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError] or a [*ConstraintError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	ReadRefusal DateReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, a [*SyntaxError], a [*ConstraintError] or a [*TextError].
	// A typed nil pointer is set, and its methods are called as Go calls those of a nil pointer.
	WriteRefusal DateWriteRefusal
}

// A DateFormat reads a date's text to a [Date] and writes one, under the options it was made of.
// It is immutable and keeps nothing of what it reads or writes, so any number of goroutines may
// share one, as they may share its refusals: the library's own are safe.
//
// [NewDateFormat] makes one, and [StandardDate] is the one of no option. The zero DateFormat is
// none that a caller made, and panics where it is used. Two DateFormats cannot be compared with
// ==, which does not compile, since formats made from different options may admit the same texts;
// two *DateFormat are equal where they are the same format.
type DateFormat struct {
	// Formats made from different options may admit the same texts, and == would tell them apart.
	_ [0]func()

	made  bool
	b     bounds[Date, int64]
	read  DateReadRefusal
	write DateWriteRefusal
}

// StandardDate is the format of a date of no option: RFC 3339 section 5.6's full-date, every date
// of the years 0000 to 9999, and the library's errors.
var StandardDate = mustFormat(NewDateFormat(DateOptions{}))

func mustFormat[F any](f *F, err error) *F {
	if err != nil {
		panic(err)
	}
	return f
}

// NewDateFormat makes the format of the options. It refuses options that admit no date: Min with
// ExclusiveMin, Max with ExclusiveMax, and a lower bound after the upper, or at it where either is
// exclusive. The format holds none of the caller's pointers. Beside an error it is nil.
func NewDateFormat(o DateOptions) (*DateFormat, error) {
	b, err := makeBounds(o.Min, o.ExclusiveMin, o.Max, o.ExclusiveMax, same[Date], dateKey, compareInts)
	if err != nil {
		return nil, err
	}
	return &DateFormat{made: true, b: b, read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

// dateKey is the number of days from 1970-01-01.
func dateKey(d Date) int64 { return daysFromCivil(d.year, d.Month(), d.Day()) }

// Min answers the format's Min and whether it is set.
func (f *DateFormat) Min() (Date, bool) { f.check(); return f.b.get(hasMin) }

// ExclusiveMin answers the format's ExclusiveMin and whether it is set.
func (f *DateFormat) ExclusiveMin() (Date, bool) { f.check(); return f.b.get(hasExclusiveMin) }

// Max answers the format's Max and whether it is set.
func (f *DateFormat) Max() (Date, bool) { f.check(); return f.b.get(hasMax) }

// ExclusiveMax answers the format's ExclusiveMax and whether it is set.
func (f *DateFormat) ExclusiveMax() (Date, bool) { f.check(); return f.b.get(hasExclusiveMax) }

func (f *DateFormat) check() {
	if !f.made {
		panic("datetime: the zero DateFormat reads and writes nothing; NewDateFormat makes one")
	}
}

// A DateReadRefusal makes the error that a refused read of a [DateFormat] returns, and the read
// returns it as it is. A format is made with one, or with nil for the library's own. A method is
// called only where a read refuses: never by a TryParse or a Valid. Each is handed the very string
// the read was given, the same string, and the range read; a read of a []byte hands a copy of the
// array up to the range's end as a new string, made for the call alone, whose every byte is the
// array's and every index an index into it. Then the format that
// refused, and why. An error answered must not be nil: a nil one panics.
type DateReadRefusal interface {
	// Syntax is the error for text[from:to], which is no date: why, and where, as a byte index
	// into text, counted from its start and not from from.
	Syntax(text string, from, to int, f *DateFormat, reason Reason, index int) error
	// Bound is the error for text[from:to], a date outside the bound that the constraint names,
	// which is handed as the format holds it.
	Bound(text string, from, to int, f *DateFormat, constraint Constraint, bound Date) error
}

// A DateWriteRefusal makes the error that a refused write of a [DateFormat] returns, and the write
// returns it as it is, with the destination unchanged. A format is made with one, or with nil for
// the library's own. A method is called only where a write refuses: never by a Writable. Each is
// handed text and never the value, then the format that refused, and why. An error answered must
// not be nil: a nil one panics.
type DateWriteRefusal interface {
	// Syntax is the error for a text given to [DateFormat.AppendString], the caller's own string,
	// which the format's read refuses for the reason at the byte index into it. No write of a value
	// reaches it.
	Syntax(text string, f *DateFormat, reason Reason, index int) error
	// Bound is the error for a write whose date is outside the bound that the constraint names.
	// The text is the caller's own string, or the text that a write of a value would have
	// appended, made for the call alone.
	Bound(text string, f *DateFormat, constraint Constraint, bound Date) error
	// Unwritable is the error for a write of a date that the form cannot spell, a year outside
	// 0000 to 9999, for the reason. It is handed nothing of the value.
	Unwritable(f *DateFormat, reason TextReason) error
}

// judgeDate says why a date's text is refused: its form from the left, then its fields, then its
// bounds.
func judgeDate[T text](f *DateFormat, part T) (fields, judged) {
	f.check()
	r, reason, index := scanFields(part, kindDate)
	if reason != "" {
		return r, scanned(reason, index)
	}
	if f.b.set == 0 {
		return r, judged{}
	}
	if c, bad := f.b.violation(daysFromCivil(int64(r.year), r.month, r.day), compareInts); bad {
		return r, judged{kind: refusedBound, word: string(c)}
	}
	return r, judged{}
}

// refuseDateRead makes the error of a read refused. The library's own is made with nothing copied.
func refuseDateRead[T text](f *DateFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return libraryError(j, from+j.index, whatDate, false, -1, -1)
	}
	s := handed(text, to)
	if j.kind == refusedBound {
		return answered(f.read.Bound(s, from, to, f, j.constraint(), f.b.bound(j.constraint())),
			"DateReadRefusal", "Bound")
	}
	return answered(f.read.Syntax(s, from, to, f, j.reason(), from+j.index), "DateReadRefusal", "Syntax")
}

// ---- the writes of a date ----

// judgeValue says why the write of a date's fields, which make a date, is refused: a year the
// form cannot spell, then the bounds.
func (f *DateFormat) judgeValue(year int64, month, day int) judged {
	f.check()
	if year < 0 || year > 9999 {
		return judged{kind: refusedUnwritable, word: string(TextReasonYear)}
	}
	if c, bad := f.b.violation(daysFromCivil(year, month, day), compareInts); bad {
		return judged{kind: refusedBound, word: string(c)}
	}
	return judged{}
}

func (f *DateFormat) refuseValue(j judged, year int64, month, day int) error {
	if f.write == nil {
		return libraryError(j, 0, whatDate, false, -1, -1)
	}
	if j.kind == refusedUnwritable {
		return answered(f.write.Unwritable(f, j.unwritable()), "DateWriteRefusal", "Unwritable")
	}
	var buf [10]byte
	return answered(f.write.Bound(string(appendDate(buf[:0], int(year), month, day)), f, j.constraint(),
		f.b.bound(j.constraint())), "DateWriteRefusal", "Bound")
}

// Append appends the date's text to dst, as RFC 3339 section 5.6 writes a full-date, YYYY-MM-DD,
// and answers the longer slice. A year outside 0000 to 9999 has no text, and is refused through
// the DateWriteRefusal's Unwritable, by default a [*TextError] of [TextReasonYear]; a date outside
// the format's bounds through its Bound, by default a [*ConstraintError]. A refused write answers
// dst unchanged, with nothing written past its length either.
func (f *DateFormat) Append(dst []byte, d Date) ([]byte, error) {
	if j := f.judgeValue(d.year, d.Month(), d.Day()); !j.ok() {
		return dst, f.refuseValue(j, d.year, d.Month(), d.Day())
	}
	return appendDate(slices.Grow(dst, 10), int(d.year), d.Month(), d.Day()), nil
}

// AppendFields appends the text of the date of a year, a month 1 to 12 and a day 1 to the length of
// the month, as [NewDate] takes them, as [DateFormat.Append] writes a date. Fields that make no
// date are the caller's fault, and are refused with a [*RangeError] that names the first of them,
// before anything else is judged and through no refusal; then the write is judged as Append judges
// it. A refused write answers dst unchanged.
func (f *DateFormat) AppendFields(dst []byte, year int64, month, day int) ([]byte, error) {
	if field := dateFieldFault(year, month, day); field != "" {
		return dst, &RangeError{Field: field}
	}
	if j := f.judgeValue(year, month, day); !j.ok() {
		return dst, f.refuseValue(j, year, month, day)
	}
	return appendDate(slices.Grow(dst, 10), int(year), month, day), nil
}

// AppendString appends text as it is to dst, where [DateFormat.ParseString] reads it, and refuses
// it where that read does, through the DateWriteRefusal's Syntax or Bound, each handed the caller's
// own string. A refused write answers dst unchanged.
func (f *DateFormat) AppendString(dst []byte, text string) ([]byte, error) {
	_, j := judgeDate(f, text)
	if j.ok() {
		return append(dst, text...), nil
	}
	if f.write == nil {
		return dst, libraryError(j, j.index, whatDate, false, -1, -1)
	}
	if j.kind == refusedBound {
		return dst, answered(f.write.Bound(text, f, j.constraint(), f.b.bound(j.constraint())),
			"DateWriteRefusal", "Bound")
	}
	return dst, answered(f.write.Syntax(text, f, j.reason(), j.index), "DateWriteRefusal", "Syntax")
}

// Writable reports whether [DateFormat.Append] writes the date. It makes nothing and calls no
// refusal.
func (f *DateFormat) Writable(d Date) bool { return f.judgeValue(d.year, d.Month(), d.Day()).ok() }

// WritableFields reports whether [DateFormat.AppendFields] writes the fields.
func (f *DateFormat) WritableFields(year int64, month, day int) bool {
	f.check()
	return dateFieldFault(year, month, day) == "" && f.judgeValue(year, month, day).ok()
}

// WritableString reports whether [DateFormat.AppendString] writes text, which is where
// [DateFormat.Valid] reads it.
func (f *DateFormat) WritableString(text string) bool { return f.Valid(text) }
