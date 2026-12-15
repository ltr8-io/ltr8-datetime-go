package datetime

import (
	"strconv"
	"time"
)

// The years that a Date holds are those in which a time.Time answers the date back: its Date method
// gives the year, the month and the day that were made, and the order of two is the order of their
// dates. The host keeps the seconds since the year -292277022399 in 64 bits, and past the years
// below it wraps, although Unix still fits. The years are the same in every offset of a day.
const (
	minYear = -292277022399
	maxYear = 292277024626
)

// A Date is a calendar date of the proleptic Gregorian calendar: a year of any sign within the
// range in which a time.Time answers the date back, a month and a day. It is RFC 3339 section 5.6's
// full-date, which writes the years 0000 to 9999. A Date past that range can exist: [DateOf] of a
// time.Time past it gives what the host gives, which [NewDate] refuses.
//
// The zero Date is 0000-01-01, so that no Date is one that does not exist. A Date holds no time
// zone, and none of its values changes. == compares what was written, and the order, which agrees
// with it, is [Date.Compare]. Year, month and day are held as one less than their value, so that
// the zero value is a date.
type Date struct {
	year  int64
	month uint8 // 0 to 11
	day   uint8 // 0 to 30
}

// NewDate makes the Date of a year, a month 1 to 12 and a day 1 to the length of the month. The
// year is within -292277022399 and 292277024626, the years in which [Date.In] gives a time.Time
// whose Date method gives the date back and whose order is the date's, and the calendar is the
// proleptic Gregorian one, whose year 0 is a leap year. Fields that make no date are refused with a
// [*RangeError] that names the first of them.
func NewDate(year int64, month, day int) (Date, error) {
	switch {
	case year < minYear || year > maxYear:
		return Date{}, &RangeError{Field: FieldYear}
	case month < 1 || month > 12:
		return Date{}, &RangeError{Field: FieldMonth}
	case day < 1 || day > daysIn(year, month):
		return Date{}, &RangeError{Field: FieldDay}
	}
	return Date{year: year, month: uint8(month - 1), day: uint8(day - 1)}, nil
}

// DateOf is the date of a time.Time in its own offset, which is not the date at UTC. It is the
// date that the Date method of the time.Time gives, and it refuses nothing. A time.Time whose year
// is past those of a Date is one in which the host's own fields have wrapped, and DateOf gives what
// the host gives, as an int does: on a platform whose int has 32 bits, that is a year of 32 bits.
func DateOf(t time.Time) Date {
	if year, month, day, _, _, _, _, _ := civilOf(t); minYear <= year && year <= maxYear {
		return Date{year: year, month: uint8(month - 1), day: uint8(day - 1)}
	}
	year, month, day := t.Date()
	return Date{year: int64(year), month: uint8(month - 1), day: uint8(day - 1)}
}

// civilOf is the fields of a time.Time in its own offset, in 64 bits: time.Time.Year answers an
// int, which wraps on a platform whose int has 32.
func civilOf(t time.Time) (year int64, month, day, hour, minute, second, nanosecond, offset int) {
	_, offset = t.Zone()
	unix := t.Unix()
	// Split before the offset is added, so that nothing wraps at the end of the range.
	days := floorDiv(unix, 86400)
	rest := int(floorMod(unix, 86400)) + offset
	switch {
	case rest < 0:
		days--
		rest += 86400
	case rest >= 86400:
		days++
		rest -= 86400
	}
	year, month, day = civilFromDays(days)
	return year, month, day, rest / 3600, rest % 3600 / 60, rest % 60, t.Nanosecond(), offset
}

// Year is the year, which is negative before year 0.
func (d Date) Year() int64 { return d.year }

// Month is the month, 1 to 12.
func (d Date) Month() int { return int(d.month) + 1 }

// Day is the day of the month, 1 to 31.
func (d Date) Day() int { return int(d.day) + 1 }

// Compare is -1 where d is before other, 0 where they are the same date and 1 where d is after.
func (d Date) Compare(other Date) int {
	switch {
	case d.year != other.year:
		if d.year < other.year {
			return -1
		}
		return 1
	case d.month != other.month:
		if d.month < other.month {
			return -1
		}
		return 1
	case d.day != other.day:
		if d.day < other.day {
			return -1
		}
		return 1
	}
	return 0
}

// In is the midnight that begins the date in a location, as time.Date gives it: where a change of
// daylight saving time skips midnight, the time that time.Date documents. It panics for a nil
// location, as time.Date does.
func (d Date) In(location *time.Location) time.Time {
	if location == nil {
		panic("datetime: Date.In of a nil location")
	}
	if int64(int(d.year)) == d.year {
		return time.Date(int(d.year), time.Month(d.Month()), d.Day(), 0, 0, 0, 0, location)
	}
	return d.inByOffsets(location)
}

// inByOffsets is time.Date for a year that an int does not hold. It does what time.Date does with
// the seconds: it takes the offset that the zone has at the midnight as if it were UTC, and the
// offset at the instant that gives, and uses the second. The calendar does not repeat for a zone,
// which keeps its local mean time before its first rule, so no year is moved by cycles.
func (d Date) inByOffsets(location *time.Location) time.Time {
	local := daysFromCivil(d.year, d.Month(), d.Day()) * 86400
	offsetAt := func(unix int64) int64 {
		_, offset := time.Unix(unix, 0).In(location).Zone()
		return int64(offset)
	}
	unix := local
	if offset := offsetAt(local); offset != 0 {
		unix = local - offsetAt(local-offset)
	}
	return time.Unix(unix, 0).In(location)
}

// Text is the date as RFC 3339 section 5.6 writes a full-date, YYYY-MM-DD. A year outside 0000 to
// 9999 has no text, and is refused with a [*TextError] of [TextReasonYear].
func (d Date) Text() (string, error) {
	if d.year < 0 || d.year > 9999 {
		return "", &TextError{Reason: TextReasonYear}
	}
	var buf [10]byte
	return string(appendDate(buf[:0], int(d.year), d.Month(), d.Day())), nil
}

// String is the text of the date where it has one. Another is the year with a sign and at least
// four digits, as ISO 8601's expanded form writes it, which is no RFC 3339 text: "-0005-01-01" and
// "+10000-01-01".
func (d Date) String() string {
	if s, err := d.Text(); err == nil {
		return s
	}
	var buf [40]byte
	b := buf[:0]
	year := d.year
	if year < 0 {
		b = append(b, '-')
	} else {
		b = append(b, '+')
	}
	digits := strconv.AppendUint(nil, magnitude64(year), 10)
	for i := len(digits); i < 4; i++ {
		b = append(b, '0')
	}
	b = append(b, digits...)
	b = append(b, '-')
	b = append2(b, d.Month())
	b = append(b, '-')
	b = append2(b, d.Day())
	return string(b)
}

func magnitude64(v int64) uint64 {
	if v < 0 {
		return -uint64(v)
	}
	return uint64(v)
}

// MarshalText writes the date as [Date.Text] does, so that encoding/json writes a Date as a
// string. A year outside 0000 to 9999 is refused with a [*TextError].
func (d Date) MarshalText() ([]byte, error) {
	if d.year < 0 || d.year > 9999 {
		return nil, &TextError{Reason: TextReasonYear}
	}
	return appendDate(make([]byte, 0, 10), int(d.year), d.Month(), d.Day()), nil
}

// UnmarshalText reads a date as [ParseDate] does. It judges the octets where they are, and never
// copies them. A refusal leaves the Date as it was. encoding/json hands it the text after it has
// replaced a lone surrogate or an octet that is no UTF-8 with U+FFFD, which is refused as any
// character beyond ASCII is.
func (d *Date) UnmarshalText(octets []byte) error {
	v, err := parseDate(octets)
	if err != nil {
		return err
	}
	*d = v
	return nil
}

func parseDate[T text](s T) (Date, error) {
	f, reason, index := scanFields(s, kindDate)
	if reason != "" {
		return Date{}, &ParseError{Reason: reason, Index: index, what: whatDate}
	}
	return Date{year: int64(f.year), month: uint8(f.month - 1), day: uint8(f.day - 1)}, nil
}

// ParseDate reads a date as RFC 3339 section 5.6 writes a full-date: four digits, "-", two digits,
// "-", two digits, with the day that the month has in the proleptic Gregorian calendar, whose year
// 0000 is a leap year. A refusal is a [*ParseError] and the Date beside it is the zero one.
//
// The text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them. A character beyond ASCII is refused where it stands. No more than 10 octets are read,
// whatever the length of the text.
func ParseDate(text string) (Date, error) { return parseDate(text) }

// ValidDate reports whether [ParseDate] reads text. It allocates nothing, for a text that is
// refused as for one that is read.
func ValidDate(text string) bool {
	_, reason, _ := scanFields(text, kindDate)
	return reason == ""
}
