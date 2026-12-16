package datetime

// An OffsetTime is a time of day with its offset from UTC, as RFC 3339 section 5.6 writes a
// full-time: hour, minute and second, a fraction of a second to the nanosecond, and an offset that
// is whole minutes from -23:59 to +23:59, which is held as it was written. 10:00:00+19:00 is not
// read as 15:00:00Z. The standard library has no type for it.
//
// An offset is a known number of minutes, 0 included, or the unknown offset: the time is known in
// UTC and the offset to local time is not. [OffsetTime.UnknownOffset] says which, and the offset is
// then 0. What a "Z" means is the reading of Z ([ZReading]): the default is RFC 9557 section 2.2's,
// under which "Z", "z" and "-00:00" are the unknown offset and "+00:00" is a known 0, and RFC 3339
// section 4.3 as first published is the other, under which "Z" and "+00:00" are a known 0.
//
// The zero OffsetTime is 00:00:00 at a known offset of 0, which is written 00:00:00+00:00. None of
// its values changes. == compares the fields as they were read, and 10:00:00+00:00 and
// 11:00:00+01:00, which are one time of day at UTC, are two values, as are 10:00:00Z and
// 10:00:00+00:00 under the default. The order is [OffsetTime.Compare], which calls such a pair
// level.
type OffsetTime struct {
	nanosecond uint32
	offset     int16 // Minutes, east positive.
	hour       uint8
	minute     uint8
	second     uint8
	unknown    bool
}

// NewOffsetTime makes the OffsetTime of an hour 0 to 23, a minute 0 to 59, a second 0 to 59, a
// nanosecond 0 to 999,999,999 and an offset in minutes from -1439 to 1439. A leap second, 60, is
// refused, as the library refuses it. unknownOffset is the unknown offset, and the offset must then
// be 0; it is the caller's to say for an offset of 0, and no default is chosen. A field that is
// outside what it can be is refused with a [*RangeError] that names the first of them.
func NewOffsetTime(hour, minute, second, nanosecond, offsetMinutes int, unknownOffset bool) (OffsetTime, error) {
	switch {
	case hour < 0 || hour > 23:
		return OffsetTime{}, &RangeError{Field: FieldHour}
	case minute < 0 || minute > 59:
		return OffsetTime{}, &RangeError{Field: FieldMinute}
	case second < 0 || second > 59:
		return OffsetTime{}, &RangeError{Field: FieldSecond}
	case nanosecond < 0 || nanosecond > 999_999_999:
		return OffsetTime{}, &RangeError{Field: FieldNanosecond}
	case offsetMinutes < -1439 || offsetMinutes > 1439:
		return OffsetTime{}, &RangeError{Field: FieldOffsetMinutes}
	case unknownOffset && offsetMinutes != 0:
		return OffsetTime{}, &RangeError{Field: FieldUnknownOffset}
	}
	return OffsetTime{hour: uint8(hour), minute: uint8(minute), second: uint8(second),
		nanosecond: uint32(nanosecond), offset: int16(offsetMinutes), unknown: unknownOffset}, nil
}

// Hour is the hour, 0 to 23.
func (t OffsetTime) Hour() int { return int(t.hour) }

// Minute is the minute, 0 to 59.
func (t OffsetTime) Minute() int { return int(t.minute) }

// Second is the second, 0 to 59.
func (t OffsetTime) Second() int { return int(t.second) }

// Nanosecond is the fraction of the second in nanoseconds, 0 to 999,999,999.
func (t OffsetTime) Nanosecond() int { return int(t.nanosecond) }

// OffsetMinutes is the offset as it was written, in minutes, east positive, from -1439 to 1439.
// It is 0 for "Z", "z", "+00:00" and "-00:00", and for the unknown offset.
func (t OffsetTime) OffsetMinutes() int { return int(t.offset) }

// UnknownOffset reports whether the offset is the unknown offset: UTC is known and the offset to
// local time is not. A "Z" read under the default [ZReading] is one.
func (t OffsetTime) UnknownOffset() bool { return t.unknown }

// utcOfDay is the time of day at UTC in nanoseconds: the offset as written taken from it, modulo a
// day. The unknown offset is 0.
func (t OffsetTime) utcOfDay() int64 {
	return utcOfDay(int(t.hour), int(t.minute), int(t.second), int(t.nanosecond), int(t.offset))
}

func utcOfDay(hour, minute, second, nanosecond, offset int) int64 {
	local := (int64(hour)*3600+int64(minute)*60+int64(second))*nsPerSecond + int64(nanosecond)
	return floorMod(local-int64(offset)*nsPerMinute, nsPerDay)
}

// Compare orders two times by their time of day at UTC, the offset taken from each and the result
// modulo a day. It is -1, 0 or 1, and 0 for two that are level and need not be equal: 10:00:00Z and
// 11:00:00+01:00, or Z and +00:00 under the default. 01:00:00+02:00 is 23:00:00Z of the day before,
// and is after 22:30:00Z.
func (t OffsetTime) Compare(other OffsetTime) int {
	a, b := t.utcOfDay(), other.utcOfDay()
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// String is the time as RFC 3339 section 5.6 writes a full-time, under the default [ZReading]: the
// fraction has the fewest digits that state it and none for zero, the unknown offset is "Z", a
// known zero is "+00:00", and every other offset is written as it was.
func (t OffsetTime) String() string { return t.TextAs(ZReadingRFC9557) }

// TextAs is the time as [OffsetTime.String] writes it, with the offset of zero written as the
// reading says: under [ZReadingRFC3339] a known zero is "Z" and the unknown offset "-00:00". Pass
// the reading that the time was read under, so that its text says what it said. A reading that is
// neither is written as the default.
func (t OffsetTime) TextAs(z ZReading) string {
	var buf [24]byte
	return string(appendTime(buf[:0], int(t.hour), int(t.minute), int(t.second), int(t.nanosecond),
		int(t.offset), t.unknown, z))
}

// MarshalText writes the time as [OffsetTime.String] does, so that encoding/json writes an
// OffsetTime as a string. Every OffsetTime has a text, the zero one among them.
func (t OffsetTime) MarshalText() ([]byte, error) {
	var buf [24]byte
	return append([]byte(nil), appendTime(buf[:0], int(t.hour), int(t.minute), int(t.second),
		int(t.nanosecond), int(t.offset), t.unknown, ZReadingRFC9557)...), nil
}

// UnmarshalText reads a time as [ParseOffsetTime] does, under the default [ZReading]. It judges the
// octets where they are, and never copies them. A refusal leaves the OffsetTime as it was.
// encoding/json hands it the text after it has replaced a lone surrogate or an octet that is no
// UTF-8 with U+FFFD, which is refused as any character beyond ASCII is.
func (t *OffsetTime) UnmarshalText(octets []byte) error {
	v, err := parseOffsetTime(octets, ZReadingRFC9557)
	if err != nil {
		return err
	}
	*t = v
	return nil
}

func offsetTimeOf(f fields, z ZReading) OffsetTime {
	return OffsetTime{hour: uint8(f.hour), minute: uint8(f.minute), second: uint8(f.second),
		nanosecond: uint32(f.nanosecond), offset: int16(f.offset), unknown: f.unknownUnder(z)}
}

func parseOffsetTime[T text](s T, z ZReading) (OffsetTime, error) {
	f, reason, index := scanFields(s, kindTime)
	if reason != "" {
		return OffsetTime{}, refuse(reason, index, whatTime, false)
	}
	return offsetTimeOf(f, z), nil
}

// ParseOffsetTime reads a time as RFC 3339 section 5.6 writes a full-time: hour, minute and second
// in two digits each, ":" between them, a "." and one or more digits for a fraction, and an offset:
// "Z" or "z", or "+" or "-" and an hour and a minute in two digits each, with a ":". The offset
// reaches 23:59. It reads under the default [ZReading]: "Z", "z" and "-00:00" are the unknown
// offset and "+00:00" a known 0. [OffsetTimeParser] takes the other. A fraction has at most nine
// digits, and a leap second, 60, is refused: both are admitted by the RFC and refused by the
// library. A refusal is a [*SyntaxError], or a [*LimitError] for a fraction of ten digits or more,
// and the OffsetTime beside it is the zero one, which is a time and not the sign of an error.
//
// The text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them. A character beyond ASCII is refused where it stands. A text is read as far as its first
// fault, and no fault is further than the end of the digits of a fraction: a text of 24 octets or
// fewer costs that, and a fraction of many digits costs a step for each.
func ParseOffsetTime(text string) (OffsetTime, error) {
	return parseOffsetTime(text, ZReadingRFC9557)
}

// ValidOffsetTime reports whether [ParseOffsetTime] reads text. It allocates nothing, for a text
// that is refused as for one that is read.
func ValidOffsetTime(text string) bool {
	_, reason, _ := scanFields(text, kindTime)
	return reason == ""
}
