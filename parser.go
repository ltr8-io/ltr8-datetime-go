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

// Which of the four bounds of a parser are set.
const (
	hasMin uint8 = 1 << iota
	hasExclusiveMin
	hasMax
	hasExclusiveMax
)

// bounds are the bounds of a parser in the key of the value's order: at most one lower and one
// upper.
type bounds[K any] struct {
	min, exclusiveMin, max, exclusiveMax K
	set                                  uint8
}

// violation is the first bound that a key breaks, in the order Min, ExclusiveMin, Max and
// ExclusiveMax.
func (b *bounds[K]) violation(v K, compare func(a, b K) int) (Constraint, bool) {
	switch {
	case b.set&hasMin != 0 && compare(v, b.min) < 0:
		return ConstraintMin, true
	case b.set&hasExclusiveMin != 0 && compare(v, b.exclusiveMin) <= 0:
		return ConstraintExclusiveMin, true
	case b.set&hasMax != 0 && compare(v, b.max) > 0:
		return ConstraintMax, true
	case b.set&hasExclusiveMax != 0 && compare(v, b.exclusiveMax) >= 0:
		return ConstraintExclusiveMax, true
	}
	return "", false
}

// makeBounds keys the four bounds that a caller gave, and refuses those that admit nothing: a
// minimum and an exclusive minimum together, a maximum and an exclusive maximum together, and a
// lower bound that is after the upper, or at it where either is exclusive.
func makeBounds[V, K any](lo, exLo, hi, exHi *V, key func(V) K, compare func(a, b K) int) (b bounds[K], err error) {
	if lo != nil {
		b.min, b.set = key(*lo), b.set|hasMin
	}
	if exLo != nil {
		b.exclusiveMin, b.set = key(*exLo), b.set|hasExclusiveMin
	}
	if hi != nil {
		b.max, b.set = key(*hi), b.set|hasMax
	}
	if exHi != nil {
		b.exclusiveMax, b.set = key(*exHi), b.set|hasExclusiveMax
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
		lower, haveLower = b.min, true
	case exLo != nil:
		lower, haveLower, exclusive = b.exclusiveMin, true, true
	}
	switch {
	case hi != nil:
		upper, haveUpper = b.max, true
	case exHi != nil:
		upper, haveUpper, exclusive = b.exclusiveMax, true, true
	}
	if haveLower && haveUpper {
		if c := compare(lower, upper); c > 0 || c == 0 && exclusive {
			return b, errors.New("datetime: the lower bound is after the upper, or at it where one is exclusive")
		}
	}
	return b, nil
}

// lengths checks the two options of a length and gives the parser's. The maximum is 0 where it is
// unset, which no caller can set.
func lengths(minLength, maxLength *int) (least, most int, err error) {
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
	// The default is stored as unset, so that two parsers of the same reading are ==.
	if most == defaultMaxLength {
		most = 0
	}
	return least, most, nil
}

// digitsOf checks FractionDigits and answers it plus one, so that 0 is unset.
func digitsOf(fractionDigits *int) (int8, error) {
	if fractionDigits == nil {
		return 0, nil
	}
	if *fractionDigits < 0 || *fractionDigits > 9 {
		return 0, fmt.Errorf("datetime: FractionDigits is %d, outside 0 to 9", *fractionDigits)
	}
	if *fractionDigits == 9 {
		// A nanosecond is the finest that is read, so nine digits hold nothing back and are stored
		// as unset, so that two parsers of the same reading are ==.
		return 0, nil
	}
	return int8(*fractionDigits) + 1, nil
}

var powersOfTen = [10]int{1, 10, 100, 1000, 10_000, 100_000, 1_000_000, 10_000_000, 100_000_000, 1_000_000_000}

// fractionBroken reports whether a fraction of nanoseconds is not a whole number of 10^-n seconds,
// n being digits - 1, where digits is not 0.
func fractionBroken(digits int8, nanosecond int) bool {
	return digits != 0 && nanosecond%powersOfTen[9-(digits-1)] != 0
}

// lengthBroken reports which limit of length the text breaks, counted in code points, and that
// limit: a character of any width counts one, and so does each maximal subpart of octets that are
// no UTF-8. The count is ltr8-unicode-units', which reads a text only where its length in bytes
// leaves the answer open. It allocates nothing.
func lengthBroken[T text](least, most int, s T) (c Constraint, limit int, bad bool) {
	if most == 0 {
		most = defaultMaxLength
	}
	var tooShort, tooLong bool
	switch v := any(s).(type) {
	case string:
		tooShort = units.ShorterThanCodePoints(v, int64(least))
		tooLong = units.LongerThanCodePoints(v, int64(most))
	case []byte:
		tooShort = units.ShorterThanCodePointsBytes(v, int64(least))
		tooLong = units.LongerThanCodePointsBytes(v, int64(most))
	}
	switch {
	case tooShort:
		return ConstraintMinLength, least, true
	case tooLong:
		return ConstraintMaxLength, most, true
	}
	return "", 0, false
}

// lengthRefusal is the refusal for the limit of length that the text breaks, or nil.
func lengthRefusal[T text](least, most int, s T) *ConstraintError {
	if c, limit, bad := lengthBroken(least, most, s); bad {
		return &ConstraintError{Constraint: c, Bound: limit}
	}
	return nil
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

// dateKey is the number of days from 1970-01-01.
func dateKey(d Date) int64 { return daysFromCivil(d.year, d.Month(), d.Day()) }

// ---- Date ----

// DateOptions holds the options of a [DateParser]. An option is unset where it is nil, since a
// date of any value is one that a caller sets.
type DateOptions struct {
	// Min admits the date and the dates after it.
	Min *Date
	// ExclusiveMin admits the dates after it. It is not set beside Min.
	ExclusiveMin *Date
	// Max admits the date and the dates before it.
	Max *Date
	// ExclusiveMax admits the dates before it. It is not set beside Max.
	ExclusiveMax *Date
}

// A DateParser reads a date as [ParseDate] does, and holds the value to the options that made it.
// It changes nothing that a read uses, so any number of goroutines may use one.
//
// The zero DateParser is the one that [NewDateParser] makes of no option. It is also the value
// beside the error of options that make no parser, so a caller who ignores that error has no
// option at all.
type DateParser struct {
	b bounds[int64]
}

// NewDateParser makes a parser of the options. It refuses options that admit no date: Min with
// ExclusiveMin, Max with ExclusiveMax, and a lower bound after the upper, or at it where either is
// exclusive. The DateParser beside an error is the zero one, which admits every date, so the error
// is never to be ignored.
func NewDateParser(options DateOptions) (DateParser, error) {
	b, err := makeBounds(options.Min, options.ExclusiveMin, options.Max, options.ExclusiveMax, dateKey, compareInts)
	if err != nil {
		return DateParser{}, err
	}
	return DateParser{b: b}, nil
}

// Parse reads text as [ParseDate] does, under the options. A text that is no date is refused with a
// [*SyntaxError], and a date that an option refuses with a [*ConstraintError], by the first of Min,
// ExclusiveMin, Max and ExclusiveMax that it breaks. The Date beside an error is the zero one.
func (p DateParser) Parse(text string) (Date, error) {
	d, err := parseDate(text)
	if err != nil {
		return Date{}, err
	}
	if c, bad := p.Violation(d); bad {
		return Date{}, &ConstraintError{Constraint: c, Bound: -1}
	}
	return d, nil
}

// Valid reports whether [DateParser.Parse] reads text. It allocates nothing, for a text that is
// refused as for one that is read.
func (p DateParser) Valid(text string) bool {
	f, reason, _ := scanFields(text, kindDate)
	if reason != "" {
		return false
	}
	_, bad := p.b.violation(daysFromCivil(int64(f.year), f.month, f.day), compareInts)
	return !bad
}

// Violation answers the first of Min, ExclusiveMin, Max and ExclusiveMax that the date breaks, and
// whether it breaks one. It allocates nothing.
func (p DateParser) Violation(d Date) (Constraint, bool) {
	return p.b.violation(dateKey(d), compareInts)
}

// ---- OffsetTime ----

// OffsetTimeOptions holds the options of an [OffsetTimeParser]. An option is unset where it is nil,
// since 0 and a time of 00:00:00+00:00 are values that a caller sets. The bounds are in the order
// of [OffsetTime.Compare]: the time of day at UTC, modulo a day.
type OffsetTimeOptions struct {
	// ZReading says what "Z" means: [ZReadingRFC9557], the zero value, or [ZReadingRFC3339]. It
	// refuses no text and moves no bound.
	ZReading ZReading
	// FractionDigits admits a fraction that is a whole number of 10^-n seconds, n being 0 to 9.
	FractionDigits *int
	// Min admits the time and the times after it.
	Min *OffsetTime
	// ExclusiveMin admits the times after it. It is not set beside Min.
	ExclusiveMin *OffsetTime
	// Max admits the time and the times before it.
	Max *OffsetTime
	// ExclusiveMax admits the times before it. It is not set beside Max.
	ExclusiveMax *OffsetTime
}

// An OffsetTimeParser reads a time as [ParseOffsetTime] does, and holds the value to the options
// that made it. It changes nothing that a read uses, so any number of goroutines may use one. Its
// zero value is the one that [NewOffsetTimeParser] makes of no option, and the value beside the
// error of options that make no parser.
type OffsetTimeParser struct {
	b      bounds[int64]
	digits int8 // FractionDigits plus one, or 0 where it is unset.
	z      ZReading
}

func offsetTimeKey(t OffsetTime) int64 { return t.utcOfDay() }

// NewOffsetTimeParser makes a parser of the options. It refuses options that admit no time: a
// FractionDigits outside 0 to 9, Min with ExclusiveMin, Max with ExclusiveMax, and a lower bound
// after the upper, or at it where either is exclusive, in the order of [OffsetTime.Compare]. The
// OffsetTimeParser beside an error is the zero one.
func NewOffsetTimeParser(options OffsetTimeOptions) (OffsetTimeParser, error) {
	if err := checkZReading(options.ZReading); err != nil {
		return OffsetTimeParser{}, err
	}
	digits, err := digitsOf(options.FractionDigits)
	if err != nil {
		return OffsetTimeParser{}, err
	}
	b, err := makeBounds(options.Min, options.ExclusiveMin, options.Max, options.ExclusiveMax,
		offsetTimeKey, compareInts)
	if err != nil {
		return OffsetTimeParser{}, err
	}
	return OffsetTimeParser{b: b, digits: digits, z: options.ZReading}, nil
}

// Parse reads text as [ParseOffsetTime] does, under the options. A text that is no time is refused
// with a [*SyntaxError] or a [*LimitError], and a time that an option refuses with a
// [*ConstraintError], by the first of FractionDigits, Min, ExclusiveMin, Max and ExclusiveMax that
// it breaks. The OffsetTime beside an error is the zero one.
func (p OffsetTimeParser) Parse(text string) (OffsetTime, error) {
	t, err := parseOffsetTime(text, p.z)
	if err != nil {
		return OffsetTime{}, err
	}
	if c, bad := p.Violation(t); bad {
		return OffsetTime{}, &ConstraintError{Constraint: c, Bound: -1}
	}
	return t, nil
}

// Valid reports whether [OffsetTimeParser.Parse] reads text. It allocates nothing, for a text that
// is refused as for one that is read.
func (p OffsetTimeParser) Valid(text string) bool {
	f, reason, _ := scanFields(text, kindTime)
	if reason != "" {
		return false
	}
	if fractionBroken(p.digits, f.nanosecond) {
		return false
	}
	_, bad := p.b.violation(utcOfDay(f.hour, f.minute, f.second, f.nanosecond, f.offset), compareInts)
	return !bad
}

// Violation answers the first of FractionDigits, Min, ExclusiveMin, Max and ExclusiveMax that the
// time breaks, and whether it breaks one. It allocates nothing.
func (p OffsetTimeParser) Violation(t OffsetTime) (Constraint, bool) {
	if fractionBroken(p.digits, int(t.nanosecond)) {
		return ConstraintFractionDigits, true
	}
	return p.b.violation(t.utcOfDay(), compareInts)
}

// ---- date-time ----

// DateTimeOptions holds the options of a [DateTimeParser]. An option is unset where it is nil. The
// bounds are instants, which [time.Time.Compare] orders: a bound's offset and its zone change
// nothing, and a monotonic clock reading that it holds is not read.
type DateTimeOptions struct {
	// ZReading says what "Z" means: [ZReadingRFC9557], the zero value, or [ZReadingRFC3339]. It
	// refuses no text and moves no bound.
	ZReading ZReading
	// FractionDigits admits a fraction that is a whole number of 10^-n seconds, n being 0 to 9.
	FractionDigits *int
	// Min admits the instant and the instants after it.
	Min *time.Time
	// ExclusiveMin admits the instants after it. It is not set beside Min.
	ExclusiveMin *time.Time
	// Max admits the instant and the instants before it.
	Max *time.Time
	// ExclusiveMax admits the instants before it. It is not set beside Max.
	ExclusiveMax *time.Time
}

// A DateTimeParser reads a date-time as [ParseDateTime] does, and holds the value to the options
// that made it. It changes nothing that a read uses, so any number of goroutines may use one. Its
// zero value is the one that [NewDateTimeParser] makes of no option, and the value beside the error
// of options that make no parser.
type DateTimeParser struct {
	b      bounds[instant]
	digits int8
	z      ZReading
}

func instantOf(t time.Time) instant { return instant{sec: t.Unix(), nsec: t.Nanosecond()} }

// NewDateTimeParser makes a parser of the options. It refuses options that admit no date-time, as
// [NewOffsetTimeParser] does, with the bounds in the order of the instant. The DateTimeParser
// beside an error is the zero one.
func NewDateTimeParser(options DateTimeOptions) (DateTimeParser, error) {
	if err := checkZReading(options.ZReading); err != nil {
		return DateTimeParser{}, err
	}
	digits, err := digitsOf(options.FractionDigits)
	if err != nil {
		return DateTimeParser{}, err
	}
	b, err := makeBounds(options.Min, options.ExclusiveMin, options.Max, options.ExclusiveMax,
		instantOf, compareInstants)
	if err != nil {
		return DateTimeParser{}, err
	}
	return DateTimeParser{b: b, digits: digits, z: options.ZReading}, nil
}

// Parse reads text as [ParseDateTime] does, under the options. A text that is no date-time is
// refused with a [*SyntaxError] or a [*LimitError], and a date-time that an option refuses with a
// [*ConstraintError], by the first of FractionDigits, Min, ExclusiveMin, Max and ExclusiveMax that
// it breaks. The time.Time beside an error is the zero one.
func (p DateTimeParser) Parse(text string) (time.Time, error) {
	f, reason, index := scanFields(text, kindDateTime)
	if reason != "" {
		return time.Time{}, refuse(reason, index, whatDateTime, false)
	}
	if c, bad := p.violation(f); bad {
		return time.Time{}, &ConstraintError{Constraint: c, Bound: -1}
	}
	return dateTimeOf(f, p.z), nil
}

// Valid reports whether [DateTimeParser.Parse] reads text. It allocates nothing, for a text that
// is refused as for one that is read.
func (p DateTimeParser) Valid(text string) bool {
	f, reason, _ := scanFields(text, kindDateTime)
	if reason != "" {
		return false
	}
	_, bad := p.violation(f)
	return !bad
}

func (p DateTimeParser) violation(f fields) (Constraint, bool) {
	if fractionBroken(p.digits, f.nanosecond) {
		return ConstraintFractionDigits, true
	}
	sec := daysFromCivil(int64(f.year), f.month, f.day)*86400 +
		int64(f.hour*3600+f.minute*60+f.second) - int64(f.offset)*60
	return p.b.violation(instant{sec: sec, nsec: f.nanosecond}, compareInstants)
}

// Violation answers the first of FractionDigits, Min, ExclusiveMin, Max and ExclusiveMax that the
// time.Time breaks, and whether it breaks one. A monotonic clock reading that it holds is not
// read, and it allocates nothing.
func (p DateTimeParser) Violation(t time.Time) (Constraint, bool) {
	if fractionBroken(p.digits, t.Nanosecond()) {
		return ConstraintFractionDigits, true
	}
	return p.b.violation(instantOf(t), compareInstants)
}

// ---- duration ----

// DurationOptions holds the options of a [DurationParser]. An option is unset where it is nil,
// since 0 is a value that a caller sets for each of them but MultipleOf.
type DurationOptions struct {
	// MinLength admits a text of at least this many code points, 0 or more. Unset admits any
	// length. A text of fewer octets than it is refused unread.
	MinLength *int
	// MaxLength admits a text of at most this many code points, 1 to 512. Unset is 64. A text of
	// more than four times it in octets is refused unread, and one between is counted.
	MaxLength *int
	// FractionDigits admits a fraction of a second that is a whole number of 10^-n seconds, n
	// being 0 to 9.
	FractionDigits *int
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
}

// A DurationParser reads a duration as [ParseDuration] does, and holds the text to a length and
// the value to the options that made it. It changes nothing that a read uses, so any number of
// goroutines may use one. Its zero value is the one that [NewDurationParser] makes of no option:
// any duration of at most 64 code points of text. It is the value beside the error of options that
// make no parser.
type DurationParser struct {
	least, most int // most is 0 where it is unset, which no caller can set.
	digits      int8
	b           bounds[int64]
	multiple    int64 // 0 where it is unset, which no caller can set.
}

// NewDurationParser makes a parser of the options. It refuses options that admit no text or no
// duration: a MinLength below 0, a MaxLength below 1 or above 512, a MinLength above the
// MaxLength, which is 64 where it is not set, a FractionDigits outside 0 to 9, a MultipleOf of 0
// or below, Min with ExclusiveMin, Max with ExclusiveMax, and a lower bound after the upper, or at
// it where either is exclusive. The DurationParser beside an error is the zero one.
func NewDurationParser(options DurationOptions) (DurationParser, error) {
	var p DurationParser
	var err error
	if p.least, p.most, err = lengths(options.MinLength, options.MaxLength); err != nil {
		return DurationParser{}, err
	}
	if p.digits, err = digitsOf(options.FractionDigits); err != nil {
		return DurationParser{}, err
	}
	if options.MultipleOf != nil {
		if *options.MultipleOf <= 0 {
			return DurationParser{}, fmt.Errorf("datetime: MultipleOf is %d nanoseconds, not above 0", int64(*options.MultipleOf))
		}
		// Every count is a multiple of 1, so that is stored as unset, as the default of a length
		// is.
		if p.multiple = int64(*options.MultipleOf); p.multiple == 1 {
			p.multiple = 0
		}
	}
	key := func(d time.Duration) int64 { return int64(d) }
	if p.b, err = makeBounds(options.Min, options.ExclusiveMin, options.Max, options.ExclusiveMax,
		key, compareInts); err != nil {
		return DurationParser{}, err
	}
	return p, nil
}

func (p DurationParser) violation(nanos int64, fraction int) (Constraint, bool) {
	if fractionBroken(p.digits, fraction) {
		return ConstraintFractionDigits, true
	}
	if c, bad := p.b.violation(nanos, compareInts); bad {
		return c, true
	}
	if p.multiple != 0 && nanos%p.multiple != 0 {
		return ConstraintMultipleOf, true
	}
	return "", false
}

// Parse reads text as [ParseDuration] does, under the options. A text whose length breaks one is
// refused first, for that, with a [*ConstraintError]: a text of more than four times MaxLength in
// octets, or of fewer octets than MinLength, is refused unread, and one between is counted. A text
// that is no duration is refused with a [*SyntaxError], or with a [*LimitError] where it is past
// one. A duration that an option refuses is refused with a [*ConstraintError], by the first of
// FractionDigits, Min, ExclusiveMin, Max, ExclusiveMax and MultipleOf that it breaks. The
// time.Duration beside an error is 0.
func (p DurationParser) Parse(text string) (time.Duration, error) { return parseDuration(text, p) }

// Valid reports whether [DurationParser.Parse] reads text. It allocates nothing, for a text that
// is refused as for one that is read.
func (p DurationParser) Valid(text string) bool {
	if _, _, bad := lengthBroken(p.least, p.most, text); bad {
		return false
	}
	nanos, reason, _ := scanDuration(text)
	if reason != "" {
		return false
	}
	_, bad := p.violation(nanos, fractionOf(nanos))
	return !bad
}

// Violation answers the first of FractionDigits, Min, ExclusiveMin, Max, ExclusiveMax and
// MultipleOf that the duration breaks, and whether it breaks one. It judges the value alone and
// never a length, which is the text's. It allocates nothing.
func (p DurationParser) Violation(d time.Duration) (Constraint, bool) {
	return p.violation(int64(d), fractionOf(int64(d)))
}

// ---- period ----

// PeriodOptions holds the options of a [PeriodParser]. An option is unset where it is nil.
type PeriodOptions struct {
	// MinLength admits a text of at least this many code points, 0 or more. Unset admits any
	// length. A text of fewer octets than it is refused unread.
	MinLength *int
	// MaxLength admits a text of at most this many code points, 1 to 512. Unset is 64. A text of
	// more than four times it in octets is refused unread, and one between is counted.
	MaxLength *int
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
}

// A PeriodParser reads a period as [ParsePeriod] does, and holds the text to a length and the value
// to the options that made it. It changes nothing that a read uses, so any number of goroutines may
// use one. Its zero value is the one that [NewPeriodParser] makes of no option: any period of at
// most 64 code points of text. It is the value beside the error of options that make no parser.
type PeriodParser struct {
	least, most int // most is 0 where it is unset, which no caller can set.
	b           bounds[int64]
	multiple    int64 // 0 where it is unset, which no caller can set.
}

func periodKey(p Period) int64 { return int64(p.months) }

// NewPeriodParser makes a parser of the options. It refuses options that admit no text or no
// period, as [NewDurationParser] does, with a MultipleOf of 0 months or fewer. The PeriodParser
// beside an error is the zero one.
func NewPeriodParser(options PeriodOptions) (PeriodParser, error) {
	var p PeriodParser
	var err error
	if p.least, p.most, err = lengths(options.MinLength, options.MaxLength); err != nil {
		return PeriodParser{}, err
	}
	if options.MultipleOf != nil {
		if options.MultipleOf.months <= 0 {
			return PeriodParser{}, fmt.Errorf("datetime: MultipleOf is %d months, not above 0", options.MultipleOf.months)
		}
		if p.multiple = int64(options.MultipleOf.months); p.multiple == 1 {
			p.multiple = 0
		}
	}
	if p.b, err = makeBounds(options.Min, options.ExclusiveMin, options.Max, options.ExclusiveMax,
		periodKey, compareInts); err != nil {
		return PeriodParser{}, err
	}
	return p, nil
}

func (p PeriodParser) violationOf(months int64) (Constraint, bool) {
	if c, bad := p.b.violation(months, compareInts); bad {
		return c, true
	}
	if p.multiple != 0 && months%p.multiple != 0 {
		return ConstraintMultipleOf, true
	}
	return "", false
}

func (p PeriodParser) violation(v Period) (Constraint, bool) { return p.violationOf(int64(v.months)) }

// Parse reads text as [ParsePeriod] does, under the options. A text whose length breaks one is
// refused first, for that, with a [*ConstraintError]: a text of more than four times MaxLength in
// octets, or of fewer octets than MinLength, is refused unread, and one between is counted. A text
// that is no period is refused with a [*SyntaxError], or with a [*LimitError] where its months are
// past a limit. A period that an option refuses is refused with a [*ConstraintError], by the first
// of Min, ExclusiveMin, Max, ExclusiveMax and MultipleOf that it breaks. The Period beside an error
// is the zero one.
func (p PeriodParser) Parse(text string) (Period, error) { return parsePeriod(text, p) }

// Valid reports whether [PeriodParser.Parse] reads text. It allocates nothing, for a text that is
// refused as for one that is read.
func (p PeriodParser) Valid(text string) bool {
	if _, _, bad := lengthBroken(p.least, p.most, text); bad {
		return false
	}
	months, reason, _ := scanPeriod(text)
	if reason != "" {
		return false
	}
	_, bad := p.violationOf(months)
	return !bad
}

// Violation answers the first of Min, ExclusiveMin, Max, ExclusiveMax and MultipleOf that the
// period breaks, and whether it breaks one. It judges the value alone and never a length, which is
// the text's. It allocates nothing.
func (p PeriodParser) Violation(v Period) (Constraint, bool) { return p.violation(v) }
