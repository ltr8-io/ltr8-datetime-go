package datetime

import (
	"math"
	"strconv"
)

// A Reason is why a text is refused as a date, a time, a date-time, a duration or a period. The
// reasons are the same in every port of the library, and their text is the suite's. A later
// version may add one, so a switch over a Reason has a default.
//
// Where a text has several faults the reason is the first that the contract's order meets: the
// form from the left, then each field, and for a duration or a period the form. A text past a limit
// is refused as a [LimitError] and is no Reason: the length of a fraction, and a duration's or a
// period's magnitude.
type Reason string

const (
	// ReasonDigit: no digit where one belongs, a fraction's first digit among them. The index is
	// that character. Of a count of seconds it is the one reason: the first character that no
	// count holds there, a digit after a leading 0 and a digit past MaxDigits among them, or the
	// text's length where no digit has come.
	ReasonDigit Reason = "DIGIT"
	// ReasonSeparator: not the "-", ":" or "T" that the form has there. A "t" is read as a "T".
	// The index is that character.
	ReasonSeparator Reason = "SEPARATOR"
	// ReasonOffset: after the seconds or the fraction of a time, neither ".", "Z", "z", "+" nor
	// "-". The index is that character.
	ReasonOffset Reason = "OFFSET"
	// ReasonEnd: the text ends where the form goes on. The index is the text's length.
	ReasonEnd Reason = "END"
	// ReasonTrailing: a character after the form is complete. A duration is complete after its
	// "W" or its "S", and a period after its "M". The index is that character.
	ReasonTrailing Reason = "TRAILING"
	// ReasonMonth: a month outside 01 to 12. The index is its first digit.
	ReasonMonth Reason = "MONTH"
	// ReasonDay: a day outside 01 to the length of the month, in the proleptic Gregorian calendar,
	// whose year 0000 is a leap year. The index is its first digit.
	ReasonDay Reason = "DAY"
	// ReasonHour: an hour past 23. The index is its first digit.
	ReasonHour Reason = "HOUR"
	// ReasonMinute: a minute past 59. The index is its first digit.
	ReasonMinute Reason = "MINUTE"
	// ReasonSecond: a second past 60. The index is its first digit.
	ReasonSecond Reason = "SECOND"
	// ReasonLeapSecond: second 60, which RFC 3339 admits and this library refuses. The index is
	// its first digit.
	ReasonLeapSecond Reason = "LEAP_SECOND"
	// ReasonOffsetHour: an offset hour past 23. The index is its first digit.
	ReasonOffsetHour Reason = "OFFSET_HOUR"
	// ReasonOffsetMinute: an offset minute past 59. The index is its first digit.
	ReasonOffsetMinute Reason = "OFFSET_MINUTE"
	// ReasonDesignator: a character where a designator or the "P" belongs, a lower-case letter
	// among them; in a duration, after a day anything but "T", and after a fraction's digits
	// anything but "S"; in a period, a "T" after digits. The index is that character.
	ReasonDesignator Reason = "DESIGNATOR"
	// ReasonComponent: a component that the format does not hold: in a duration, "Y" or "M" after
	// the digits that follow the "P"; in a period, "W" or "D" after digits, or a "T" where a
	// component begins. The index is that character.
	ReasonComponent Reason = "COMPONENT"
	// ReasonOrder: a designator out of order or repeated. The index is that designator.
	ReasonOrder Reason = "ORDER"
	// ReasonEmpty: no component, as in "P", "-P", "PT" and "-PT". The index is the text's length.
	ReasonEmpty Reason = "EMPTY"
)

// The reasons of a text past a limit, which a scan answers as a reason and which [LimitError] holds
// as a [Limit]. They are no [Reason] that a caller sees.
const (
	reasonFractionLength Reason = "FRACTION_LENGTH"
	reasonMagnitude      Reason = "MAGNITUDE"
	reasonMonthsRange    Reason = "MONTHS_RANGE"
)

// The six things that a text is read as, which a message names.
const (
	whatDate         = "date"
	whatTime         = "time"
	whatDateTime     = "date-time"
	whatDuration     = "duration"
	whatPeriod       = "period"
	whatEpochSeconds = "count of seconds"
)

// A SyntaxError is the refusal of a text that is no date, time, date-time, duration, period or
// count of seconds of the library. It holds nothing of the text, and its message quotes none of it,
// so it is safe to log.
type SyntaxError struct {
	// Reason is why the text is refused.
	Reason Reason
	// Index counts bytes from the start of the text given, and the bytes before it are the text's,
	// whatever they are. Every text read is ASCII, so the first character beyond it is refused
	// where it stands, and the index is the same number of code points.
	Index int

	what string
}

var syntaxMessages = map[Reason]string{
	ReasonDigit:        "no digit where one belongs",
	ReasonSeparator:    "not the separator that belongs there",
	ReasonOffset:       "neither a fraction nor an offset where one belongs",
	ReasonEnd:          "the text ends where the form goes on",
	ReasonTrailing:     "a character after the form is complete",
	ReasonMonth:        "a month outside 01 to 12",
	ReasonDay:          "a day that the month does not have",
	ReasonHour:         "an hour past 23",
	ReasonMinute:       "a minute past 59",
	ReasonSecond:       "a second past 60",
	ReasonLeapSecond:   "a leap second, which this library refuses",
	ReasonOffsetHour:   "an offset hour past 23",
	ReasonOffsetMinute: "an offset minute past 59",
	ReasonDesignator:   "no designator where one belongs",
	ReasonComponent:    "a component that the format does not hold",
	ReasonOrder:        "a designator out of order or repeated",
	ReasonEmpty:        "no component",
}

// Error says what is wrong and where, and quotes none of the text.
func (e *SyntaxError) Error() string {
	what, ok := syntaxMessages[e.Reason]
	switch {
	case e.Reason == "":
		what = "no reason"
	case !ok:
		what = string(e.Reason)
	}
	name := e.what
	if name == "" {
		name = "value"
	}
	if name == whatEpochSeconds && e.Reason == ReasonDigit {
		what = "a character that no count holds there"
	}
	return "datetime: not a " + name + ": " + what + ", at byte " + strconv.Itoa(e.Index)
}

// A Limit is a bound that no option moves, which a text is past: a caller must store the value
// another way, or read it with another reader. Its text is the suite's. A later version may add
// one, so a switch over a Limit has a default.
type Limit string

const (
	// LimitFractionLength: a fraction of ten digits or more, where a fraction holds nine at most,
	// which RFC 3339 and XML Schema admit and this library refuses. Of a time, a date-time and a
	// duration. The index is the tenth digit.
	LimitFractionLength Limit = "FRACTION_LENGTH"
	// LimitMagnitude: a duration of more than 2^63 - 1 nanoseconds either side of zero, which no
	// time.Duration holds. The index is the first digit of the component that carries the sum past
	// it.
	LimitMagnitude Limit = "MAGNITUDE"
	// LimitMonthsRange: a period of more than 2147483647 months, or of less than -2147483648. The
	// index is the first digit of the component that carries the sum past it.
	LimitMonthsRange Limit = "MONTHS_RANGE"
)

// A LimitError is the refusal of a text that is past a [Limit]. It holds nothing of the text, and
// its message quotes none of it, so it is safe to log: the limit, its figure and an index.
type LimitError struct {
	// Limit is the limit that the text is past.
	Limit Limit
	// Bound is the limit's figure: 9 digits for [LimitFractionLength], 2^63 - 1 nanoseconds for
	// [LimitMagnitude], and 2^31 - 1 months, or -2^31 where the period is negative, for
	// [LimitMonthsRange].
	Bound int64
	// Index counts bytes from the start of the text given, as [SyntaxError]'s does.
	Index int

	what string
}

// Error says which limit the text is past and where, and quotes none of the text.
func (e *LimitError) Error() string {
	name := e.what
	if name == "" {
		name = "value"
	}
	what := string(e.Limit)
	switch e.Limit {
	case LimitFractionLength:
		what = "a fraction of more than " + strconv.FormatInt(e.Bound, 10) + " digits"
	case LimitMagnitude:
		what = "more than 2^63 - 1 nanoseconds"
	case LimitMonthsRange:
		what = "more than 32 bits of months"
	}
	return "datetime: a " + name + " past a limit: " + what + ", at byte " + strconv.Itoa(e.Index)
}

// A ParserError is the library's own refusal of a read of any of the five formats, or of a write
// that a read would refuse too: a [*SyntaxError], a
// [*ConstraintError] or a [*LimitError], and no other type implements it. The refusal of writing a
// value, a [*TextError], and of making one from fields, a [*RangeError], are none. A caller finds
// any with errors.As and a pointer to a ParserError. A later version may add a kind of refusal, so
// a type switch over a ParserError has a default.
type ParserError interface {
	error
	parserError()
}

func (*SyntaxError) parserError()     {}
func (*ConstraintError) parserError() {}
func (*LimitError) parserError()      {}

// refuse is the refusal of a text that a scan refused with a reason: a [LimitError] where the
// reason is one of a limit, and a [SyntaxError] else. negative says that a period's text is.
func refuse(reason Reason, index int, what string, negative bool) error {
	switch reason {
	case reasonFractionLength:
		return &LimitError{Limit: LimitFractionLength, Bound: 9, Index: index, what: what}
	case reasonMagnitude:
		return &LimitError{Limit: LimitMagnitude, Bound: math.MaxInt64, Index: index, what: what}
	case reasonMonthsRange:
		bound := int64(math.MaxInt32)
		if negative {
			bound = math.MinInt32
		}
		return &LimitError{Limit: LimitMonthsRange, Bound: bound, Index: index, what: what}
	}
	return &SyntaxError{Reason: reason, Index: index, what: what}
}

// A Constraint is an option that a text or a value breaks. Its text is the name of the option's
// field in the options of the format. A later version may add one, so a switch over a Constraint
// has a default.
type Constraint string

const (
	// ConstraintMinLength: the text of a duration or a period holds fewer code points than
	// MinLength.
	ConstraintMinLength Constraint = "MinLength"
	// ConstraintMaxLength: the text of a duration or a period holds more code points than
	// MaxLength, or than 64 where MaxLength is not set.
	ConstraintMaxLength Constraint = "MaxLength"
	// ConstraintFractionDigits: the fraction of seconds is not a whole number of 10^-n seconds.
	ConstraintFractionDigits Constraint = "FractionDigits"
	// ConstraintMin: the value is before Min.
	ConstraintMin Constraint = "Min"
	// ConstraintExclusiveMin: the value is not after ExclusiveMin.
	ConstraintExclusiveMin Constraint = "ExclusiveMin"
	// ConstraintMax: the value is after Max.
	ConstraintMax Constraint = "Max"
	// ConstraintExclusiveMax: the value is not before ExclusiveMax.
	ConstraintExclusiveMax Constraint = "ExclusiveMax"
	// ConstraintMultipleOf: the magnitude of the duration or the period is not a whole multiple of
	// MultipleOf.
	ConstraintMultipleOf Constraint = "MultipleOf"
)

// A ConstraintError is the refusal of a text, or of a value read from one or to be written, by an
// option. The refusal of a length is of the text, judged before the text is read as a duration or a
// period, so the text may be of the format or not. A text of more than four times the maximum in
// octets, or of fewer octets than the least, is judged unread, and one between is counted in code
// points as far as the judgement needs. The error holds nothing of the text but its length, Count,
// for which a text refused for its length is counted whole, and no value, so it is safe to log: a
// caller who wants the value that an option refused reads the text with a format of no option on
// the value, or makes the format's refusal its own.
type ConstraintError struct {
	// Constraint is the option that is broken.
	Constraint Constraint

	// Count is the length in code points of the text that broke MinLength or MaxLength: of the
	// text read, or of the text a write would have written. It is -1 for any other option. A text
	// refused for its length is counted whole to make the error. A caller that builds the error
	// sets Count, since Go's zero value is 0, and -1 means none.
	Count int64

	// Bound is the figure of the option that was broken, where that figure is a whole number: the
	// MinLength or the MaxLength in code points, the default's where MaxLength is unset; the
	// FractionDigits of a time, a date-time or a duration; and the Min, ExclusiveMin, Max or
	// ExclusiveMax of an [EpochSecondsFormat], a count of seconds as the caller gave it, at an
	// exclusive bound too, or the default's, -62167219200 or 253402300799, where no bound of that
	// side is set. It is -1 for a bound held in the value's own type, a date's, a time's, a
	// date-time's, a duration's or a period's Min, ExclusiveMin, Max, ExclusiveMax or MultipleOf,
	// which a caller reads back from the format. It is the option's figure and nothing of the text
	// or the value. A caller that builds the error sets Bound, since Go's zero value is 0, and -1
	// means none.
	Bound int64
}

// Error names the option that is broken.
func (e *ConstraintError) Error() string {
	switch e.Constraint {
	case ConstraintMinLength:
		return e.lengthMessage("shorter", "MinLength")
	case ConstraintMaxLength:
		return e.lengthMessage("longer", "MaxLength")
	case ConstraintFractionDigits:
		return "datetime: the fraction is not a whole number of units of 10^-n seconds, n being FractionDigits"
	case ConstraintMin:
		return "datetime: the value is before Min"
	case ConstraintExclusiveMin:
		return "datetime: the value is not after ExclusiveMin"
	case ConstraintMax:
		return "datetime: the value is after Max"
	case ConstraintExclusiveMax:
		return "datetime: the value is not before ExclusiveMax"
	case ConstraintMultipleOf:
		return "datetime: the magnitude is not a whole multiple of MultipleOf"
	}
	return "datetime: the text breaks " + string(e.Constraint)
}

// A TextReason is why a value has no text in the form of RFC 3339 or of XML Schema. A later
// version may add one, so a switch over a TextReason has a default.
type TextReason string

const (
	// TextReasonYear: a year outside 0000 to 9999, which the form cannot write.
	TextReasonYear TextReason = "YEAR"
	// TextReasonOffsetSeconds: an offset that is whole minutes and some seconds, as Monrovia's of
	// 1960 is, which the form cannot write.
	TextReasonOffsetSeconds TextReason = "OFFSET_SECONDS"
	// TextReasonOffsetRange: an offset of 24 hours or more, which the form cannot write.
	TextReasonOffsetRange TextReason = "OFFSET_RANGE"
	// TextReasonMagnitude: a duration of -2^63 nanoseconds, the one that a time.Duration holds
	// past the library's range of 2^63 - 1 either side of zero.
	TextReasonMagnitude TextReason = "MAGNITUDE"
	// TextReasonFraction: a time.Time with a fraction of a second, which a count of seconds cannot
	// write, and which an [EpochSecondsFormat] refuses rather than cut.
	TextReasonFraction TextReason = "FRACTION"
)

// A TextError is the refusal to write a value as text. A year is that of the value in its own
// offset. Where a time.Time breaks more than one rule, the reason is the first of TextReasonYear,
// TextReasonOffsetRange and TextReasonOffsetSeconds.
type TextError struct {
	// Reason is why the value has no text.
	Reason TextReason
}

// Error says why the value has no text.
func (e *TextError) Error() string {
	switch e.Reason {
	case TextReasonYear:
		return "datetime: the year is outside 0000 to 9999, which the form cannot write"
	case TextReasonOffsetSeconds:
		return "datetime: the offset holds seconds, which the form cannot write"
	case TextReasonOffsetRange:
		return "datetime: the offset is 24 hours or more, which the form cannot write"
	case TextReasonMagnitude:
		return "datetime: the duration is -2^63 nanoseconds, past the range of 2^63 - 1 either side of zero"
	case TextReasonFraction:
		return "datetime: the instant has a fraction of a second, which a count of seconds cannot write"
	}
	return "datetime: the value has no text: " + string(e.Reason)
}

// A Field names a field of a value that is made of numbers. Each is spelled as the parameter of the
// function that makes the value is.
type Field string

const (
	// FieldYear is the year of [NewDate].
	FieldYear Field = "year"
	// FieldMonth is the month of [NewDate].
	FieldMonth Field = "month"
	// FieldDay is the day of [NewDate].
	FieldDay Field = "day"
	// FieldHour is the hour of [NewOffsetTime].
	FieldHour Field = "hour"
	// FieldMinute is the minute of [NewOffsetTime].
	FieldMinute Field = "minute"
	// FieldSecond is the second of [NewOffsetTime].
	FieldSecond Field = "second"
	// FieldNanosecond is the nanosecond of [NewOffsetTime].
	FieldNanosecond Field = "nanosecond"
	// FieldOffsetMinutes is the offsetMinutes of [NewOffsetTime].
	FieldOffsetMinutes Field = "offsetMinutes"
	// FieldUnknownOffset is the unknownOffset of [NewOffsetTime]: true with an offset that is not
	// 0.
	FieldUnknownOffset Field = "unknownOffset"
)

// A RangeError is the refusal to make a value of fields that make none: a day that the month does
// not have, an hour of 24, an offset past 23:59, or an unknown offset that is not 0.
type RangeError struct {
	// Field names the first field that is wrong.
	Field Field
}

// Error names the field, and quotes none of the numbers.
func (e *RangeError) Error() string {
	return "datetime: the " + string(e.Field) + " is outside what it can be"
}

// lengthMessage says which limit of length the text broke, and the limit in code points, which is
// the caller's own argument or the default. An error made without one says the option alone.
func (e *ConstraintError) lengthMessage(than, option string) string {
	message := "datetime: the text is " + than + " than " + option
	if e.Bound >= 0 {
		message += ", " + strconv.FormatInt(e.Bound, 10) + " code points"
	}
	return message
}
