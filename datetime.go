package datetime

import "time"

// unknownOffset is the location of a time.Time whose offset is the unknown offset. It is
// held where no caller rebinds it, which is why the library exports a function and not a variable.
var unknownOffset = time.FixedZone("-00:00", 0)

// UnknownOffset is the location of a time.Time whose offset is the unknown offset: UTC is known and
// the offset to local time is not. RFC 9557 section 2.2 says that "Z" is that, and RFC 3339 section
// 4.3 as first published says that "-00:00" is. [DateTimeFormat.Parse] gives it for "Z", "z" and
// "-00:00" under the default [ZReading], and for "-00:00" alone under [ZReadingRFC3339].
// [DateTimeFormat.Append] writes "Z" for it under the default and "-00:00" under [ZReadingRFC3339].
// A time.Time is known to have it by the pointer: t.Location() == UnknownOffset(). Its name is
// "-00:00" and its offset is 0, and a location that this function did not give is no such location,
// whatever its name. time.UTC and every other location of offset 0 name an offset: they are a known
// 0, written "+00:00" under the default and "Z" under [ZReadingRFC3339], so a caller's
// time.Now().UTC() is written "+00:00" by default. A bare instant that a caller holds, with no
// offset to name, is made the unknown offset by giving it this location: t.In(UnknownOffset()).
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
