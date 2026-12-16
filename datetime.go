package datetime

import "time"

// unknownOffset is the location of a time.Time that was written with the offset "-00:00". It is
// held where no caller rebinds it, which is why the library exports a function and not a variable.
var unknownOffset = time.FixedZone("-00:00", 0)

// UnknownOffset is the location of a time.Time whose text has the offset "-00:00", which RFC 3339
// as it was first published (section 4.3) gives the meaning that UTC is known and the local offset
// is not. RFC 9557 section 2.2 replaces that text, so that "Z" means the local offset is not
// known; the hub's issue ltr8-io/ltr8-datetime#24 holds how the ports answer. [ParseDateTime]
// gives it for such a text, and [DateTimeText] writes "-00:00" for it. A time.Time is known to
// have it by the pointer: t.Location() == UnknownOffset(). Its name is "-00:00" and its offset
// is 0, and a location that this function did not give is no such location, whatever its name.
//
// It is a function and not a variable, so that no caller can rebind the name. Every call answers
// the one pointer. The Location it points to is a value that a caller can overwrite through the
// pointer, as the one of time.UTC can be, and nothing here can prevent it: after
// *UnknownOffset() = *time.FixedZone("x", 3600), a read of "-00:00" has the offset 3600 and still
// writes "-00:00".
//
// Add, AddDate, Round and Truncate of the time.Time keep the location. UTC, Local and In give
// another, and so do marshalling to JSON and binary, and so does time.Unix: the mark is lost.
func UnknownOffset() *time.Location { return unknownOffset }

// location is the location of an offset in minutes. It is time.UTC for a known 0, as every other
// time.Time that is UTC has, and time.FixedZone for the rest: that gives one location for every
// whole hour from -12 to +14 and makes a new one for each other offset. It never gives time.Local.
func location(offset int, unknown bool) *time.Location {
	switch {
	case unknown:
		return unknownOffset
	case offset == 0:
		return time.UTC
	}
	return time.FixedZone("", offset*60)
}

func dateTimeOf(f fields) time.Time {
	return time.Date(f.year, time.Month(f.month), f.day, f.hour, f.minute, f.second, f.nanosecond,
		location(f.offset, f.unknown))
}

func parseDateTime[T text](s T) (time.Time, error) {
	f, reason, index := scanFields(s, kindDateTime)
	if reason != "" {
		return time.Time{}, refuse(reason, index, whatDateTime, false)
	}
	return dateTimeOf(f), nil
}

// ParseDateTime reads a date-time as RFC 3339 section 5.6 writes one: a full-date, "T" or "t", and
// a full-time as [ParseOffsetTime] reads it, so that a leap second and a fraction of ten digits or
// more are refused, which the RFC admits. A refusal is a [*SyntaxError], or a [*LimitError] for a
// fraction of ten digits or more, and the time.Time beside it is the zero one.
//
// The time.Time has the offset as it was written: time.UTC for "Z", "z" and "+00:00",
// [UnknownOffset] for "-00:00", and time.FixedZone of the offset for every other, which is never
// time.Local. The offset is not folded into UTC, and the year may be 0000, which the host holds.
// Compare two with [time.Time.Equal], [time.Time.Compare] or [time.Time.Before], and never with
// ==, which compares the pointer of the location as well as the instant: time.FixedZone gives one
// pointer for each whole hour from -12 to +14 and a new one for any other offset, so == of the
// same text read twice is true of "+01:00" and false of "+05:45". time.Time.Sub stops at 292
// years and time.Time.UnixNano is wrong outside 1678 to 2262, so no date-time of the library is
// compared by either.
//
// The text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them. A character beyond ASCII is refused where it stands.
func ParseDateTime(text string) (time.Time, error) { return parseDateTime(text) }

// ValidDateTime reports whether [ParseDateTime] reads text. It allocates nothing, for a text that
// is refused as for one that is read.
func ValidDateTime(text string) bool {
	_, reason, _ := scanFields(text, kindDateTime)
	return reason == ""
}

// DateTimeText is the date-time as RFC 3339 section 5.6 writes one, with "T" and "Z" in upper case
// and the fraction in the fewest digits that state it, none for zero. The offset is the one of the
// time.Time at its instant: "-00:00" where its location is [UnknownOffset], "Z" for a known zero
// and the offset as it is otherwise.
//
// A time.Time holds what the form cannot write, and none of it is written in silence, as the
// host's Format writes it. A year outside 0000 to 9999, that of the time.Time in its own offset and
// not at UTC, is refused with a [*TextError] of [TextReasonYear]; an offset of 24 hours or more
// with [TextReasonOffsetRange]; and an offset of whole minutes and some seconds, as Monrovia's of
// 1960 is, with [TextReasonOffsetSeconds]. A time.Time that breaks more than one is refused for the
// first in that order.
func DateTimeText(t time.Time) (string, error) {
	year, month, day, hour, minute, second, nanosecond, offset := civilOf(t)
	switch {
	case year < 0 || year > 9999:
		return "", &TextError{Reason: TextReasonYear}
	case offset <= -86400 || offset >= 86400:
		return "", &TextError{Reason: TextReasonOffsetRange}
	case offset%60 != 0:
		return "", &TextError{Reason: TextReasonOffsetSeconds}
	}
	var buf [35]byte
	b := appendDate(buf[:0], int(year), month, day)
	b = append(b, 'T')
	b = appendTime(b, hour, minute, second, nanosecond, offset/60, t.Location() == unknownOffset)
	return string(b), nil
}
