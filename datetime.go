package datetime

import "time"

// unknownOffset is the location of a time.Time whose offset is the unknown offset. It is
// held where no caller rebinds it, which is why the library exports a function and not a variable.
var unknownOffset = time.FixedZone("-00:00", 0)

// UnknownOffset is the location of a time.Time whose offset is the unknown offset: UTC is known and
// the offset to local time is not. RFC 9557 section 2.2 says that "Z" is that, and RFC 3339 section
// 4.3 as first published says that "-00:00" is. [ParseDateTime] gives it for "Z", "z" and "-00:00"
// under the default [ZReading], and for "-00:00" alone under [ZReadingRFC3339]. [DateTimeText]
// writes "Z" for it under the default and "-00:00" under [ZReadingRFC3339]. A time.Time is known to
// have it by the pointer: t.Location() == UnknownOffset(). Its name is "-00:00" and its offset is
// 0, and a location that this function did not give is no such location, whatever its name.
// time.UTC and every other location of offset 0 name an offset: they are a known 0, written
// "+00:00" under the default and "Z" under [ZReadingRFC3339], so a caller's time.Now().UTC() is
// written "+00:00" by default. A bare instant that a caller holds, with no offset to name, is made
// the unknown offset by giving it this location: t.In(UnknownOffset()).
//
// It is a function and not a variable, so that no caller can rebind the name. Every call answers
// the one pointer. The Location it points to is a value that a caller can overwrite through the
// pointer, as the one of time.UTC can be, and nothing here can prevent it: after *UnknownOffset() =
// *time.FixedZone("x", 3600), a read of "-00:00" has the offset 3600 and still writes "-00:00".
//
// Add, AddDate, Round and Truncate of the time.Time keep the location. UTC, Local and In give
// another, and so do marshalling to JSON and binary, and so does time.Unix: the mark is lost, and
// the offset of 0 that remains is a known 0.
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

func dateTimeOf(f fields, z ZReading) time.Time {
	return time.Date(f.year, time.Month(f.month), f.day, f.hour, f.minute, f.second, f.nanosecond,
		location(f.offset, f.unknownUnder(z)))
}

func parseDateTime[T text](s T, z ZReading) (time.Time, error) {
	f, reason, index := scanFields(s, kindDateTime)
	if reason != "" {
		return time.Time{}, refuse(reason, index, whatDateTime, false)
	}
	return dateTimeOf(f, z), nil
}

// ParseDateTime reads a date-time as RFC 3339 section 5.6 writes one: a full-date, "T" or "t", and
// a full-time as [ParseOffsetTime] reads it, so that a leap second and a fraction of ten digits or
// more are refused, which the RFC admits. A refusal is a [*SyntaxError], or a [*LimitError] for a
// fraction of ten digits or more, and the time.Time beside it is the zero one.
//
// It reads under the default [ZReading], RFC 9557's. The time.Time has the offset as it was
// written: [UnknownOffset] for "Z", "z" and "-00:00", time.UTC for "+00:00", and time.FixedZone of
// the offset for every other, which is never time.Local. A caller who tests t.Location() ==
// time.UTC after a read of "Z" finds it false. [DateTimeParser] takes the other reading. The offset
// is not folded into UTC, and the year may be 0000, which the host holds. Compare two with
// [time.Time.Equal], [time.Time.Compare] or [time.Time.Before], and never with ==, which compares
// the pointer of the location as well as the instant: time.FixedZone gives one pointer for each
// whole hour from -12 to +14 and a new one for any other offset, so == of the same text read twice
// is true of "+01:00" and false of "+05:45". time.Time.Sub stops at 292 years and
// time.Time.UnixNano is wrong outside 1678 to 2262, so no date-time of the library is compared by
// either.
//
// The text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them. A character beyond ASCII is refused where it stands.
func ParseDateTime(text string) (time.Time, error) { return parseDateTime(text, ZReadingRFC9557) }

// ValidDateTime reports whether [ParseDateTime] reads text. It allocates nothing, for a text that
// is refused as for one that is read.
func ValidDateTime(text string) bool {
	_, reason, _ := scanFields(text, kindDateTime)
	return reason == ""
}

// DateTimeText is the date-time as RFC 3339 section 5.6 writes one, with "T" and "Z" in upper case
// and the fraction in the fewest digits that state it, none for zero, under the default
// [ZReading]. The offset is the one of the time.Time at its instant: "Z" where its location is
// [UnknownOffset], "+00:00" for a known zero (time.UTC among them) and the offset as it is
// otherwise. [DateTimeTextAs] writes under another reading.
//
// A time.Time holds what the form cannot write, and none of it is written in silence, as the
// host's Format writes it. A year outside 0000 to 9999, that of the time.Time in its own offset and
// not at UTC, is refused with a [*TextError] of [TextReasonYear]; an offset of 24 hours or more
// with [TextReasonOffsetRange]; and an offset of whole minutes and some seconds, as Monrovia's of
// 1960 is, with [TextReasonOffsetSeconds]. A time.Time that breaks more than one is refused for the
// first in that order.
func DateTimeText(t time.Time) (string, error) { return DateTimeTextAs(t, ZReadingRFC9557) }

// DateTimeTextAs is [DateTimeText] under the reading of Z that it is given: under
// [ZReadingRFC3339] a known zero is "Z" and the unknown offset "-00:00". Pass the reading that the
// date-time was read under, so that its text says what it said. A reading that is neither is
// refused with an error, as the constructors of the parsers refuse it.
func DateTimeTextAs(t time.Time, z ZReading) (string, error) {
	if err := checkZReading(z); err != nil {
		return "", err
	}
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
	b = appendTime(b, hour, minute, second, nanosecond, offset/60, t.Location() == unknownOffset, z)
	return string(b), nil
}
