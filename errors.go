package datetime

import "strconv"

// A Reason is why a text is refused as a date, a time, a date-time, a duration or a period. The
// reasons are the same in every port of the library, and their text is the suite's. A later
// version may add one, so a switch over a Reason has a default.
//
// Where a text has several faults the reason is the first that the contract's order meets: the
// form from the left, then the length of a fraction, then each field, and for a duration or a
// period the form, then the length of a fraction, then the magnitude.
type Reason string

const (
	// ReasonDigit: no digit where one belongs, a fraction's first digit among them. The index is
	// that character.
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
	// ReasonFractionLength: a fraction of ten digits or more, which RFC 3339 and XML Schema admit
	// and this library refuses. The index is the tenth digit.
	ReasonFractionLength Reason = "FRACTION_LENGTH"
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
	// ReasonMagnitude: a duration of more than 2^63 - 1 nanoseconds either side of zero, which no
	// time.Duration holds. The index is the first digit of the component that carries the sum past
	// it.
	ReasonMagnitude Reason = "MAGNITUDE"
	// ReasonMonthsRange: a period of more than 2147483647 months, or of less than -2147483648. The
	// index is the first digit of the component that carries the sum past it.
	ReasonMonthsRange Reason = "MONTHS_RANGE"
)

// The five things that a text is read as, which a message names.
const (
	whatDate     = "date"
	whatTime     = "time"
	whatDateTime = "date-time"
	whatDuration = "duration"
	whatPeriod   = "period"
)

// A ParseError is the refusal of a text that is no date, time, date-time, duration or period of
// the library. It holds nothing of the text, and its message quotes none of it, so it is safe to
// log.
type ParseError struct {
	// Reason is why the text is refused.
	Reason Reason
	// Index counts bytes from the start of the text given, and the bytes before it are the text's,
	// whatever they are. Every text read is ASCII, so the first character beyond it is refused
	// where it stands, and the index is the same number of code points.
	Index int

	what string
}

var syntaxMessages = map[Reason]string{
	ReasonDigit:          "no digit where one belongs",
	ReasonSeparator:      "not the separator that belongs there",
	ReasonOffset:         "neither a fraction nor an offset where one belongs",
	ReasonEnd:            "the text ends where the form goes on",
	ReasonTrailing:       "a character after the form is complete",
	ReasonFractionLength: "a fraction of ten digits or more",
	ReasonMonth:          "a month outside 01 to 12",
	ReasonDay:            "a day that the month does not have",
	ReasonHour:           "an hour past 23",
	ReasonMinute:         "a minute past 59",
	ReasonSecond:         "a second past 60",
	ReasonLeapSecond:     "a leap second, which this library refuses",
	ReasonOffsetHour:     "an offset hour past 23",
	ReasonOffsetMinute:   "an offset minute past 59",
	ReasonDesignator:     "no designator where one belongs",
	ReasonComponent:      "a component that the format does not hold",
	ReasonOrder:          "a designator out of order or repeated",
	ReasonEmpty:          "no component",
	ReasonMagnitude:      "more than 2^63 - 1 nanoseconds",
	ReasonMonthsRange:    "more than 32 bits of months",
}

// Error says what is wrong and where, and quotes none of the text.
func (e *ParseError) Error() string {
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
	return "datetime: not a " + name + ": " + what + ", at byte " + strconv.Itoa(e.Index)
}

// A Constraint is an option that a text or a value breaks. Its text is the name of the option's
// field in the options of the parser. A later version may add one, so a switch over a Constraint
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

// A ConstraintError is the refusal of a text, or of a value read from one, by an option. The
// refusal of a length is of the text, judged before the text is read as a duration or a period, so
// the text may be of the format or not. A text of more than four times the maximum in octets, or of
// fewer octets than the least, is refused unread, and one between is counted in code points. The
// error holds nothing of the text and no value, so it is safe to log: a caller who wants the value
// that an option refused reads the text with no option on the value, and asks the parser's
// Violation which option it breaks.
type ConstraintError struct {
	// Constraint is the option that is broken.
	Constraint Constraint

	// limit is the MinLength or the MaxLength a text broke, which is the caller's own argument,
	// and 0 for any other option. Only Error reads it.
	limit int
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
	if e.limit > 0 {
		message += ", " + strconv.Itoa(e.limit) + " code points"
	}
	return message
}
