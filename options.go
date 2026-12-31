package datetime

import (
	"cmp"
	"errors"
	"fmt"
	"time"

	units "ltr8.io/unicode-units"
)

const (
	// The default and the greatest maximum length of a duration's or a period's text, in code
	// points. They are the library's: neither XML Schema nor RFC 3339 bounds the digits of a span.
	// Every value that is read has a text of 27 code points or fewer, so a longer text is led by
	// zeros.
	defaultMaxLength = 64
	maxLengthBound   = 8 * defaultMaxLength
)

// Which of the four bounds of a format are set.
const (
	hasMin uint8 = 1 << iota
	hasExclusiveMin
	hasMax
	hasExclusiveMax
)

// bounds are the bounds of a format: each as the caller gave it, V, to be handed back, and in the
// key of the value's order, K, to be compared. At most one lower and one upper are set.
type bounds[V, K any] struct {
	min, exclusiveMin, max, exclusiveMax             V
	minKey, exclusiveMinKey, maxKey, exclusiveMaxKey K
	set                                              uint8
}

// violation is the first bound that a key breaks, in the order Min, ExclusiveMin, Max and
// ExclusiveMax.
func (b *bounds[V, K]) violation(v K, compare func(a, b K) int) (Constraint, bool) {
	switch {
	case b.set&hasMin != 0 && compare(v, b.minKey) < 0:
		return ConstraintMin, true
	case b.set&hasExclusiveMin != 0 && compare(v, b.exclusiveMinKey) <= 0:
		return ConstraintExclusiveMin, true
	case b.set&hasMax != 0 && compare(v, b.maxKey) > 0:
		return ConstraintMax, true
	case b.set&hasExclusiveMax != 0 && compare(v, b.exclusiveMaxKey) >= 0:
		return ConstraintExclusiveMax, true
	}
	return "", false
}

// bound is the bound that a constraint names, as the caller gave it.
func (b *bounds[V, K]) bound(c Constraint) V {
	switch c {
	case ConstraintMin:
		return b.min
	case ConstraintExclusiveMin:
		return b.exclusiveMin
	case ConstraintMax:
		return b.max
	}
	return b.exclusiveMax
}

// get answers a bound and whether it is set, for an accessor.
func (b *bounds[V, K]) get(which uint8) (V, bool) {
	switch which {
	case hasMin:
		return b.min, b.set&hasMin != 0
	case hasExclusiveMin:
		return b.exclusiveMin, b.set&hasExclusiveMin != 0
	case hasMax:
		return b.max, b.set&hasMax != 0
	}
	return b.exclusiveMax, b.set&hasExclusiveMax != 0
}

// makeBounds keeps and keys the four bounds that a caller gave, and refuses those that admit
// nothing: a minimum and an exclusive minimum together, a maximum and an exclusive maximum
// together, and a lower bound that is after the upper, or at it where either is exclusive. own
// makes the copy that the format keeps, so that it holds none of the caller's pointers.
func makeBounds[V, K any](lo, exLo, hi, exHi *V, own func(V) V, key func(V) K,
	compare func(a, b K) int) (b bounds[V, K], err error) {
	if lo != nil {
		b.min = own(*lo)
		b.minKey, b.set = key(b.min), b.set|hasMin
	}
	if exLo != nil {
		b.exclusiveMin = own(*exLo)
		b.exclusiveMinKey, b.set = key(b.exclusiveMin), b.set|hasExclusiveMin
	}
	if hi != nil {
		b.max = own(*hi)
		b.maxKey, b.set = key(b.max), b.set|hasMax
	}
	if exHi != nil {
		b.exclusiveMax = own(*exHi)
		b.exclusiveMaxKey, b.set = key(b.exclusiveMax), b.set|hasExclusiveMax
	}
	switch {
	case lo != nil && exLo != nil:
		return b, errors.New("datetime: Min and ExclusiveMin are both set")
	case hi != nil && exHi != nil:
		return b, errors.New("datetime: Max and ExclusiveMax are both set")
	}
	var lower, upper K
	var haveLower, haveUpper, exclusive bool
	switch {
	case lo != nil:
		lower, haveLower = b.minKey, true
	case exLo != nil:
		lower, haveLower, exclusive = b.exclusiveMinKey, true, true
	}
	switch {
	case hi != nil:
		upper, haveUpper = b.maxKey, true
	case exHi != nil:
		upper, haveUpper, exclusive = b.exclusiveMaxKey, true, true
	}
	if haveLower && haveUpper {
		if c := compare(lower, upper); c > 0 || c == 0 && exclusive {
			return b, errors.New("datetime: the lower bound is after the upper, or at it where one is exclusive")
		}
	}
	return b, nil
}

func same[V any](v V) V { return v }

// lengths checks the two options of a length and gives the format's, the default in force where
// the maximum is unset.
func lengths(minLength, maxLength *int64) (least, most int64, err error) {
	if minLength != nil {
		if *minLength < 0 {
			return 0, 0, fmt.Errorf("datetime: MinLength is %d, below 0", *minLength)
		}
		least = *minLength
	}
	most = defaultMaxLength
	if maxLength != nil {
		if *maxLength < 1 || *maxLength > maxLengthBound {
			return 0, 0, fmt.Errorf("datetime: MaxLength is %d, outside 1 to %d", *maxLength, maxLengthBound)
		}
		most = *maxLength
	}
	if least > most {
		return 0, 0, fmt.Errorf("datetime: MinLength is %d, above the MaxLength, %d", least, most)
	}
	return least, most, nil
}

// digits is a FractionDigits as a format holds it: the figure given, and the step of nanoseconds
// that a fraction is a whole number of, 1 where it is unset.
type digits struct {
	figure int64
	set    bool
	step   int
}

var powersOfTen = [10]int{1, 10, 100, 1000, 10_000, 100_000, 1_000_000, 10_000_000, 100_000_000, 1_000_000_000}

// digitsOf checks FractionDigits.
func digitsOf(fractionDigits *int64) (digits, error) {
	if fractionDigits == nil {
		return digits{step: 1}, nil
	}
	if *fractionDigits < 0 || *fractionDigits > 9 {
		return digits{}, fmt.Errorf("datetime: FractionDigits is %d, outside 0 to 9", *fractionDigits)
	}
	return digits{figure: *fractionDigits, set: true, step: powersOfTen[9-*fractionDigits]}, nil
}

// broken reports whether a fraction of nanoseconds is not a whole number of 10^-n seconds.
func (d digits) broken(nanosecond int) bool { return nanosecond%d.step != 0 }

// figureOf is the Bound of the library's error of a time or a date-time: FractionDigits where the
// fraction broke it, and -1 for a bound, which is held in the value's own type and is no whole
// number.
func (d digits) figureOf(j judged) int64 {
	if j.kind == refusedFraction {
		return d.figure
	}
	return -1
}

// The text a scan reads: a string, or the octets of a read of a []byte, which are judged where
// they are and never copied to be judged.
type text interface{ string | []byte }

// lengthBroken reports which bound of length the text breaks, counted in code points: a character
// of any width counts one, and so does each maximal subpart of octets that are no UTF-8. The count
// is ltr8-unicode-units', which reads a text only where its length in bytes leaves the answer
// open. It allocates nothing.
func lengthBroken[T text](least, most int64, s T) (Constraint, bool) {
	var tooShort, tooLong bool
	switch v := any(s).(type) {
	case string:
		tooShort = units.ShorterThanCodePoints(v, least)
		tooLong = units.LongerThanCodePoints(v, most)
	case []byte:
		tooShort = units.ShorterThanCodePointsBytes(v, least)
		tooLong = units.LongerThanCodePointsBytes(v, most)
	}
	switch {
	case tooShort:
		return ConstraintMinLength, true
	case tooLong:
		return ConstraintMaxLength, true
	}
	return "", false
}

// codePoints counts a text whole, for a refusal of its length: the library's error and a caller's
// Length. No judgement calls it.
func codePoints[T text](s T) int64 {
	if v, ok := any(s).(string); ok {
		return int64(units.CodePointsInString(v))
	}
	return int64(units.CodePoints(any(s).([]byte)))
}

// whole is a text as a string: the very string, or a copy of the octets.
func whole[T text](s T) string {
	if v, ok := any(s).(string); ok {
		return v
	}
	return string(any(s).([]byte))
}

// handed is the text a caller's read refusal is handed: the very string the read was given, or a
// copy of the array of a read of octets up to the range's end, made for the call alone, so that
// every index into it is an index into the array.
func handed[T text](s T, to int) string {
	if v, ok := any(s).(string); ok {
		return v
	}
	return string(any(s).([]byte)[:to])
}

// ranged is text[from:to], checked against len(text) before any octet is read. A slice of a
// []byte is checked against its cap, so text[from:to] alone would read octets past len that the
// caller never passed. A range out of order or past the text panics with the library's message,
// which holds the range and the length and nothing of the text.
func ranged[T text](text T, from, to int) T {
	if from < 0 || from > to || to > len(text) {
		outOfRange(from, to, len(text))
	}
	return text[from:to]
}

// outOfRange panics for a range out of a text of length octets.
func outOfRange(from, to, length int) {
	panic(fmt.Sprintf("datetime: the range [%d:%d] is out of a text of %d octets", from, to, length))
}

// spelled is the text a caller's write refusal is handed: the caller's own string, or a copy of
// the text a write of a value would have appended.
func spelled(given string, made []byte) string {
	if made != nil {
		return string(made)
	}
	return given
}

// lengthOf is the length in code points of the text of a write refused for its length: the text a
// write of a value made is ASCII.
func lengthOf(given string, made []byte) int64 {
	if made != nil {
		return int64(len(made))
	}
	return codePoints(given)
}

// readCount is the count of a library's error of a read: the length in code points of the text
// read where the read is refused for its length, which counts the text whole, and -1 where not.
func readCount[T text](s T, j judged) int64 {
	if j.kind != refusedLength {
		return -1
	}
	return codePoints(s)
}

// writeCount is the count of a library's error of a write, as readCount is of a read, of the text
// the write would have written.
func writeCount(j judged, given string, made []byte) int64 {
	if j.kind != refusedLength {
		return -1
	}
	return lengthOf(given, made)
}

// answered is the error a caller's refusal answered, which is never nil.
func answered(err error, refusal, method string) error {
	if err == nil {
		panic("datetime: the " + refusal + "'s " + method + " answered a nil error")
	}
	return err
}

// The kinds of a refusal, which say which method of a caller's refusal it goes to.
type refusalKind uint8

const (
	notRefused refusalKind = iota
	refusedSyntax
	refusedLimit
	refusedLength
	refusedBound
	refusedFraction
	refusedDigits
	refusedUnwritable
)

// judged is why a text or a value is refused, or nothing where it is read or written. An index is
// into what was judged, a read's range or a write's text.
type judged struct {
	kind  refusalKind
	index int
	// word is the reason of a syntax refusal or the scan's reason of a limit, the constraint of a
	// length, a bound or a fraction, or the reason of a value with no text, by the kind: one field
	// for the three keeps a judgement small, since every read returns one.
	word string
}

func (j judged) reason() Reason         { return Reason(j.word) }
func (j judged) constraint() Constraint { return Constraint(j.word) }
func (j judged) unwritable() TextReason { return TextReason(j.word) }

func (j judged) ok() bool { return j.kind == notRefused }

// scanned is the judgement of a scan's reason: a limit, or a syntax refusal.
func scanned(reason Reason, index int) judged {
	switch reason {
	case reasonFractionLength, reasonMagnitude, reasonMonthsRange:
		return judged{kind: refusedLimit, word: string(reason), index: index}
	}
	return judged{kind: refusedSyntax, word: string(reason), index: index}
}

// libraryError is the library's own error of a refusal, which holds nothing of the text but its
// length: index is into the text given, negative says that a period's text is, figure is the
// format's figure of the option broken, which its figure method makes, and count the text's length
// in code points, which readCount and writeCount make.
func libraryError(j judged, index int, what string, negative bool, figure, count int64) error {
	switch j.kind {
	case refusedLength, refusedBound, refusedFraction:
		return &ConstraintError{Constraint: j.constraint(), Count: count, Bound: figure}
	case refusedUnwritable:
		return &TextError{Reason: j.unwritable()}
	case refusedDigits:
		return &SyntaxError{Reason: ReasonDigit, Index: index, what: what}
	}
	return refuse(j.reason(), index, what, negative)
}

// limitOf is the limit and its figure that a scan's reason names; negative says that a period's
// text is.
func limitOf(reason Reason, negative bool) (Limit, int64) {
	switch reason {
	case reasonFractionLength:
		return LimitFractionLength, 9
	case reasonMagnitude:
		return LimitMagnitude, 1<<63 - 1
	}
	if negative {
		return LimitMonthsRange, -1 << 31
	}
	return LimitMonthsRange, 1<<31 - 1
}

type instant struct {
	sec  int64
	nsec int
}

func compareInstants(a, b instant) int {
	if c := cmp.Compare(a.sec, b.sec); c != 0 {
		return c
	}
	return cmp.Compare(a.nsec, b.nsec)
}

func compareInts(a, b int64) int { return cmp.Compare(a, b) }

func instantOf(t time.Time) instant { return instant{sec: t.Unix(), nsec: t.Nanosecond()} }
