package datetime

// A Period is a number of calendar months, as XML Schema 1.1 Part 2 section 3.4.26 writes a
// yearMonthDuration: a year is twelve months. It is a count of 32 bits, so that the range is the
// range that every language holds, and a Period has no days: a number of months is not an exact
// length of time. Its text is "P1Y6M", and -18 months are "-P1Y6M".
//
// The zero Period is P0M. None of its values changes, and == compares the months, so that P12M
// and P1Y are equal, being the one value.
type Period struct {
	months int32
}

// NewPeriod makes the Period of a number of months, which is negative before zero.
func NewPeriod(months int32) Period { return Period{months: months} }

// Months is the number of months, with the sign.
func (p Period) Months() int32 { return p.months }

// Compare is -1 where p is a shorter period than other, 0 where they are the same and 1 where p is
// longer, by the signed months.
func (p Period) Compare(other Period) int {
	switch {
	case p.months < other.months:
		return -1
	case p.months > other.months:
		return 1
	}
	return 0
}

// String is the period as XML Schema 1.1 Part 2 Appendix E.2's duYearMonthCanonicalFragmentMap
// writes it, in years and months: the years carry every twelve months, a component that is zero
// is left out, and zero is P0M.
func (p Period) String() string {
	var buf [24]byte
	return string(appendPeriod(buf[:0], p.months))
}

// MarshalText writes the period as [Period.String] does, so that encoding/json writes a Period as
// a string. Every Period has a text, the zero one among them.
func (p Period) MarshalText() ([]byte, error) {
	var buf [24]byte
	return append([]byte(nil), appendPeriod(buf[:0], p.months)...), nil
}

// UnmarshalText reads a period as [ParsePeriod] does, to its default length of 64 code points,
// which is judged before any octet is read where the length in bytes settles it. A refusal leaves
// the Period as it was. encoding/json hands it the text after it has replaced a lone surrogate or
// an octet that is no UTF-8 with U+FFFD, which is refused as any character beyond ASCII is. No
// period that [Period.MarshalText] writes is longer than 14 octets, "-P178956970Y8M", so every one
// is read again. A longer text, which a parser reads to 512 code points, is a text of leading
// zeros, and a field that may hold one is a string.
func (p *Period) UnmarshalText(octets []byte) error {
	v, err := parsePeriod(octets, PeriodParser{})
	if err != nil {
		return err
	}
	*p = v
	return nil
}

func parsePeriod[T text](s T, p PeriodParser) (Period, error) {
	if refusal := lengthRefusal(p.least, p.most, s); refusal != nil {
		return Period{}, refusal
	}
	months, reason, index := scanPeriod(s)
	if reason != "" {
		return Period{}, refuse(reason, index, whatPeriod, len(s) > 0 && s[0] == '-')
	}
	v := Period{months: int32(months)}
	if c, bad := p.violation(v); bad {
		return Period{}, &ConstraintError{Constraint: c, Bound: -1}
	}
	return v, nil
}

// ParsePeriod reads a period as XML Schema 1.1 Part 2 section 3.4.26 writes a yearMonthDuration:
// an optional "-", "P", then digits and "Y", digits and "M", or both in that order. Days, weeks and
// a time part, which are an exact length or a calendar's, are refused: [ParseDuration] reads
// those. The sign is XML Schema's.
//
// A period of more than 2147483647 months, or of less than -2147483648, is refused. A text of more
// than 64 code points is refused for its length, before any octet of it is read where its length
// in bytes settles it: a period of more digits than that is led by zeros. [NewPeriodParser] raises
// the limit to 512.
//
// A refusal is a [*SyntaxError], a [*LimitError] for months past 2^31 - 1 either side of zero, or a
// [*ConstraintError], and the Period beside it is the zero one.
func ParsePeriod(text string) (Period, error) { return PeriodParser{}.Parse(text) }

// ValidPeriod reports whether [ParsePeriod] reads text. It allocates nothing, for a text that is
// refused as for one that is read.
func ValidPeriod(text string) bool { return PeriodParser{}.Valid(text) }
