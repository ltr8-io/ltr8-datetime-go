package datetime

import "math"

// text is what a scan reads: a string, or the bytes that UnmarshalText is given, which are scanned
// where they are and never copied.
type text interface{ ~string | ~[]byte }

// fields are the numbers of a date, a time or a date-time that a scan found.
type fields struct {
	year       int // 0000 to 9999
	month, day int
	hour       int
	minute     int
	second     int
	nanosecond int
	offset     int  // minutes, east positive
	unknown    bool // The offset was -00:00, which is the unknown offset under both readings of Z.
	zulu       bool // The offset was Z or z, which is the unknown offset under rfc9557 alone.
}

// unknownUnder resolves the offset of a scan under a reading of Z: -00:00 is the unknown offset
// under both, Z and z under rfc9557 alone, and +00:00 under neither.
func (f fields) unknownUnder(z ZReading) bool { return f.unknown || f.zulu && z == ZReadingRFC9557 }

type kind uint8

const (
	kindDate kind = iota
	kindTime
	kindDateTime
)

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// digitsAt reads count digits from i. A text that ends first is refused for its end, a character
// that is no digit for the digit, each at its place.
func digitsAt[T text](s T, i, count int) (v int, reason Reason, at int) {
	for j := range count {
		if i+j >= len(s) {
			return 0, ReasonEnd, len(s)
		}
		c := s[i+j]
		if !isDigit(c) {
			return 0, ReasonDigit, i + j
		}
		v = v*10 + int(c-'0')
	}
	return v, "", 0
}

// literalAt wants the byte c at i.
func literalAt[T text](s T, i int, c byte) (Reason, int) {
	if i >= len(s) {
		return ReasonEnd, len(s)
	}
	if s[i] != c {
		return ReasonSeparator, i
	}
	return "", 0
}

// scanFields judges a date, a time or a date-time by the contract's order: the form from the left,
// the length of a fraction, then each field from the left. It allocates nothing, and reads no
// byte past the first fault. It answers the reason and the index of the fault, or an empty reason.
func scanFields[T text](s T, k kind) (f fields, reason Reason, index int) {
	n := len(s)
	var monthAt, dayAt, hourAt, minuteAt, secondAt, offsetHourAt, offsetMinuteAt int
	var offsetHours, offsetMinutes int
	i := 0
	var r Reason
	var at int
	if k != kindTime {
		if f.year, r, at = digitsAt(s, 0, 4); r != "" {
			return f, r, at
		}
		if r, at = literalAt(s, 4, '-'); r != "" {
			return f, r, at
		}
		monthAt = 5
		if f.month, r, at = digitsAt(s, 5, 2); r != "" {
			return f, r, at
		}
		if r, at = literalAt(s, 7, '-'); r != "" {
			return f, r, at
		}
		dayAt = 8
		if f.day, r, at = digitsAt(s, 8, 2); r != "" {
			return f, r, at
		}
		i = 10
		if k == kindDate {
			if n > i {
				return f, ReasonTrailing, i
			}
		} else {
			if n <= i {
				return f, ReasonEnd, n
			}
			if c := s[i]; c != 'T' && c != 't' {
				return f, ReasonSeparator, i
			}
			i++
		}
	}
	if k != kindDate {
		hourAt = i
		if f.hour, r, at = digitsAt(s, i, 2); r != "" {
			return f, r, at
		}
		if r, at = literalAt(s, i+2, ':'); r != "" {
			return f, r, at
		}
		minuteAt = i + 3
		if f.minute, r, at = digitsAt(s, i+3, 2); r != "" {
			return f, r, at
		}
		if r, at = literalAt(s, i+5, ':'); r != "" {
			return f, r, at
		}
		secondAt = i + 6
		if f.second, r, at = digitsAt(s, i+6, 2); r != "" {
			return f, r, at
		}
		i += 8
		if i >= n {
			return f, ReasonEnd, n
		}
		fractionAt, digits := 0, 0
		if s[i] == '.' {
			i++
			fractionAt = i
			for i < n && isDigit(s[i]) {
				if digits < 9 {
					f.nanosecond = f.nanosecond*10 + int(s[i]-'0')
				}
				digits++
				i++
			}
			if digits == 0 {
				if i >= n {
					return f, ReasonEnd, n
				}
				return f, ReasonDigit, i
			}
			for j := digits; j < 9; j++ {
				f.nanosecond *= 10
			}
			if i >= n {
				return f, ReasonEnd, n
			}
		}
		switch c := s[i]; c {
		case 'Z', 'z':
			f.zulu = true
			i++
		case '+', '-':
			i++
			offsetHourAt = i
			if offsetHours, r, at = digitsAt(s, i, 2); r != "" {
				return f, r, at
			}
			if r, at = literalAt(s, i+2, ':'); r != "" {
				return f, r, at
			}
			offsetMinuteAt = i + 3
			if offsetMinutes, r, at = digitsAt(s, i+3, 2); r != "" {
				return f, r, at
			}
			i += 5
			f.offset = offsetHours*60 + offsetMinutes
			if c == '-' {
				f.offset = -f.offset
				f.unknown = offsetHours == 0 && offsetMinutes == 0
			}
		default:
			return f, ReasonOffset, i
		}
		if i < n {
			return f, ReasonTrailing, i
		}
		if digits >= 10 {
			return f, reasonFractionLength, fractionAt + 9
		}
	}
	if k != kindTime {
		if f.month < 1 || f.month > 12 {
			return f, ReasonMonth, monthAt
		}
		if f.day < 1 || f.day > daysIn(int64(f.year), f.month) {
			return f, ReasonDay, dayAt
		}
	}
	if k != kindDate {
		switch {
		case f.hour > 23:
			return f, ReasonHour, hourAt
		case f.minute > 59:
			return f, ReasonMinute, minuteAt
		case f.second == 60:
			return f, ReasonLeapSecond, secondAt
		case f.second > 60:
			return f, ReasonSecond, secondAt
		}
		switch {
		case offsetHours > 23:
			return f, ReasonOffsetHour, offsetHourAt
		case offsetMinutes > 59:
			return f, ReasonOffsetMinute, offsetMinuteAt
		}
	}
	return f, "", 0
}

// Unit sizes, in nanoseconds.
const (
	nsPerSecond = 1_000_000_000
	nsPerMinute = 60 * nsPerSecond
	nsPerHour   = 60 * nsPerMinute
	nsPerDay    = 24 * nsPerHour
	nsPerWeek   = 7 * nsPerDay
)

// digitRun reads the digits that begin at i: where they end, and their value, which is the
// greatest uint64 where it does not fit, since nothing the library holds is so large.
func digitRun[T text](s T, i int) (v uint64, end int) {
	end = i
	for end < len(s) && isDigit(s[end]) {
		d := uint64(s[end] - '0')
		if v > (math.MaxUint64-d)/10 {
			v = math.MaxUint64
		} else if v != math.MaxUint64 {
			v = v*10 + d
		}
		end++
	}
	return v, end
}

// A magnitude is a sum of components that is kept to a limit, and the place of the first component
// that carries it past.
type magnitude struct {
	limit uint64
	total uint64
	over  int // The first digit of the component that carried the sum past the limit, or -1.
}

// add adds v units of size unit and extra, which came with them, as a component whose first digit
// is at at. Nothing is added after the limit is passed.
func (m *magnitude) add(v, unit, extra uint64, at int) {
	if m.over >= 0 {
		return
	}
	if extra > m.limit-m.total || v > (m.limit-m.total-extra)/unit {
		m.over = at
		return
	}
	m.total += v*unit + extra
}

// scanDuration judges a duration: an optional "-", "P", then digits and "W" alone, or digits and
// "D", or neither, then "T" and one or more of digits and "H", "M" and "S" in that order, the
// seconds alone with "." and digits. It answers a signed count of nanoseconds, in 63 bits.
func scanDuration[T text](s T) (nanos int64, reason Reason, index int) {
	n := len(s)
	i := 0
	negative := false
	if n > 0 && s[0] == '-' {
		negative, i = true, 1
	}
	if i >= n {
		return 0, ReasonEnd, n
	}
	if s[i] != 'P' {
		return 0, ReasonDesignator, i
	}
	i++
	if i >= n {
		return 0, ReasonEmpty, n
	}
	m := magnitude{limit: math.MaxInt64, over: -1}
	days := false
	if s[i] != 'T' {
		start := i
		v, j := digitRun(s, i)
		if j == i {
			return 0, ReasonDigit, i
		}
		if j >= n {
			return 0, ReasonEnd, n
		}
		switch c := s[j]; c {
		case 'W':
			m.add(v, nsPerWeek, 0, start)
			if j+1 < n {
				return 0, ReasonTrailing, j + 1
			}
			return finishDuration(&m, negative)
		case 'D':
			m.add(v, nsPerDay, 0, start)
			days = true
			i = j + 1
			if i >= n {
				return finishDuration(&m, negative)
			}
			if s[i] != 'T' {
				return 0, ReasonDesignator, i
			}
		case 'Y', 'M':
			return 0, ReasonComponent, j
		default:
			return 0, ReasonDesignator, j
		}
	}
	// s[i] is the "T".
	i++
	if i >= n {
		if days {
			return 0, ReasonEnd, n
		}
		return 0, ReasonEmpty, n
	}
	last := 0 // 1 after hours, 2 after minutes.
	fractionAt, digits := 0, 0
	for {
		start := i
		v, j := digitRun(s, i)
		if j == i {
			return 0, ReasonDigit, i
		}
		if j >= n {
			return 0, ReasonEnd, n
		}
		c := s[j]
		var frac uint64
		if c == '.' {
			k := j + 1
			fractionAt = k
			for k < n && isDigit(s[k]) {
				if digits < 9 {
					frac = frac*10 + uint64(s[k]-'0')
				}
				digits++
				k++
			}
			if digits == 0 {
				if k >= n {
					return 0, ReasonEnd, n
				}
				return 0, ReasonDigit, k
			}
			for d := digits; d < 9; d++ {
				frac *= 10
			}
			if k >= n {
				return 0, ReasonEnd, n
			}
			if s[k] != 'S' {
				return 0, ReasonDesignator, k
			}
			j, c = k, 'S'
		}
		switch c {
		case 'H':
			if last >= 1 {
				return 0, ReasonOrder, j
			}
			m.add(v, nsPerHour, 0, start)
			last = 1
		case 'M':
			if last >= 2 {
				return 0, ReasonOrder, j
			}
			m.add(v, nsPerMinute, 0, start)
			last = 2
		case 'S':
			m.add(v, nsPerSecond, frac, start)
			if j+1 < n {
				return 0, ReasonTrailing, j + 1
			}
			if digits >= 10 {
				return 0, reasonFractionLength, fractionAt + 9
			}
			return finishDuration(&m, negative)
		default:
			return 0, ReasonDesignator, j
		}
		i = j + 1
		if i >= n {
			return finishDuration(&m, negative)
		}
	}
}

func finishDuration(m *magnitude, negative bool) (int64, Reason, int) {
	if m.over >= 0 {
		return 0, reasonMagnitude, m.over
	}
	if negative {
		return -int64(m.total), "", 0
	}
	return int64(m.total), "", 0
}

// scanPeriod judges a period: an optional "-", "P", then digits and "Y", digits and "M", or both
// in that order. It answers a signed count of months, in 32 bits.
func scanPeriod[T text](s T) (months int64, reason Reason, index int) {
	n := len(s)
	i := 0
	negative := false
	if n > 0 && s[0] == '-' {
		negative, i = true, 1
	}
	if i >= n {
		return 0, ReasonEnd, n
	}
	if s[i] != 'P' {
		return 0, ReasonDesignator, i
	}
	i++
	if i >= n {
		return 0, ReasonEmpty, n
	}
	limit := uint64(math.MaxInt32)
	if negative {
		limit++
	}
	m := magnitude{limit: limit, over: -1}
	start := i
	v, j := digitRun(s, i)
	if j == i {
		if s[i] == 'T' {
			return 0, ReasonComponent, i
		}
		return 0, ReasonDigit, i
	}
	if j >= n {
		return 0, ReasonEnd, n
	}
	switch c := s[j]; c {
	case 'M':
		m.add(v, 1, 0, start)
		if j+1 < n {
			return 0, ReasonTrailing, j + 1
		}
		return finishPeriod(&m, negative)
	case 'Y':
		m.add(v, 12, 0, start)
		i = j + 1
		if i >= n {
			return finishPeriod(&m, negative)
		}
		start = i
		v, j = digitRun(s, i)
		if j == i {
			if s[i] == 'T' {
				return 0, ReasonComponent, i
			}
			return 0, ReasonDigit, i
		}
		if j >= n {
			return 0, ReasonEnd, n
		}
		switch c := s[j]; c {
		case 'M':
			m.add(v, 1, 0, start)
			if j+1 < n {
				return 0, ReasonTrailing, j + 1
			}
			return finishPeriod(&m, negative)
		case 'Y':
			return 0, ReasonOrder, j
		case 'W', 'D':
			return 0, ReasonComponent, j
		default:
			return 0, ReasonDesignator, j
		}
	case 'W', 'D':
		return 0, ReasonComponent, j
	default:
		return 0, ReasonDesignator, j
	}
}

func finishPeriod(m *magnitude, negative bool) (int64, Reason, int) {
	if m.over >= 0 {
		return 0, reasonMonthsRange, m.over
	}
	if negative {
		return -int64(m.total), "", 0
	}
	return int64(m.total), "", 0
}
