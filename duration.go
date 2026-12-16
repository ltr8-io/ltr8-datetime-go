package datetime

import "time"

// DurationText is the duration as XML Schema 1.1 Part 2 writes a dayTimeDuration, in hours,
// minutes and seconds: the hours carry every day and week, so that 3 weeks are PT504H and no
// consumer reads a day as 24 hours where the calendar says otherwise; components that are zero
// are left out, and zero is PT0S. The fraction of the seconds has the fewest digits that state it.
//
// A time.Duration holds -2^63 nanoseconds, which is one past the library's range of 2^63 - 1 either
// side of zero. Its text is refused with a [*TextError] of [TextReasonMagnitude]. Its negation is
// itself and its Abs is 2^63 - 1, so this function judges it before it takes either. No read of
// the library gives it.
func DurationText(d time.Duration) (string, error) {
	if d == -1<<63 {
		return "", &TextError{Reason: TextReasonMagnitude}
	}
	var buf [27]byte
	return string(appendDuration(buf[:0], int64(d))), nil
}

// ParseDuration reads a duration as XML Schema 1.1 Part 2 section 3.4.27 writes a
// dayTimeDuration, with RFC 3339 Appendix A's dur-week besides: an optional "-", "P", then digits
// and "W" alone, or digits and "D" with or without a time part, or the time part alone: "T" and
// one or more of digits and "H", "M" and "S", in that order, the seconds alone with a "." and one
// or more digits. The sign, the fraction and a component left out between two others (PT1H1S) are
// XML Schema's, and RFC 3339 Appendix A has none of the three. The week, which stands alone, is
// RFC 3339's and XML Schema has none. Years and months, which are not an exact length, are
// refused: [ParsePeriod] reads them. "PT.5S" and "PT1.S" are refused as section 3.3.6.2's
// expression refuses them. "P1DT" and "PT" are refused as both standards refuse them.
//
// What the RFC and the schema admit and this library refuses is a fraction of ten digits or more,
// and a duration of more than 2^63 - 1 nanoseconds either side of zero, which no time.Duration
// holds. A text of more than 64 code points is refused for its length, before any octet of it is
// read where its length in bytes settles it: a duration of more digits than that is led by zeros,
// since none that is read has a text of more than 27 code points. [NewDurationParser] raises the
// limit to 512.
//
// A refusal is a [*SyntaxError], a [*LimitError] for a fraction of ten digits or more or a duration
// past 2^63 - 1 nanoseconds, or a [*ConstraintError], and the time.Duration beside it is 0. The
// standard library's time.ParseDuration reads other texts, such as 1h30m0s, and none of these.
func ParseDuration(text string) (time.Duration, error) { return DurationParser{}.Parse(text) }

// ValidDuration reports whether [ParseDuration] reads text. It allocates nothing, for a text that
// is refused as for one that is read.
func ValidDuration(text string) bool { return DurationParser{}.Valid(text) }

func parseDuration[T text](s T, p DurationParser) (time.Duration, error) {
	if refusal := lengthRefusal(p.least, p.most, s); refusal != nil {
		return 0, refusal
	}
	nanos, reason, index := scanDuration(s)
	if reason != "" {
		return 0, refuse(reason, index, whatDuration, false)
	}
	if c, bad := p.violation(nanos, fractionOf(nanos)); bad {
		return 0, &ConstraintError{Constraint: c, Bound: -1}
	}
	return time.Duration(nanos), nil
}

// fractionOf is the nanoseconds of the fraction of a second in a count of them.
func fractionOf(nanos int64) int { return int(nanos % nsPerSecond) }
