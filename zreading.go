package datetime

import "fmt"

// A ZReading says what a trailing "Z" means, in a time and a date-time, and how an offset of zero
// is written. RFC 3339 section 4.3 as first published says that "-00:00" is the offset of a time
// that is known in UTC and whose local offset is not known, and that "Z" and "+00:00" imply that
// UTC is the preferred reference. RFC 9557 section 2.2 revises it: "Z" says that UTC is known and
// the local offset is not, and "+00:00" alone says that UTC is the preferred reference. The two
// texts read "Z" differently, so the reading is an option of the parsers and of the writers
// ([OffsetTimeOptions], [DateTimeOptions], [OffsetTime.TextAs], [DateTimeTextAs]). The zero value
// is [ZReadingRFC9557], the default.
//
// The instant of a value, every order and every bound are the same under both readings, and no
// text is refused for one.
type ZReading uint8

const (
	// ZReadingRFC9557 is the default. "Z", "z" and "-00:00" are the unknown offset, and "+00:00" is
	// a known offset of 0. The unknown offset is written "Z" and a known 0 "+00:00".
	ZReadingRFC9557 ZReading = iota
	// ZReadingRFC3339 is RFC 3339 as first published. "Z", "z" and "+00:00" are a known offset of
	// 0, and "-00:00" is the unknown offset. A known 0 is written "Z" and the unknown offset
	// "-00:00".
	ZReadingRFC3339
)

// String names the reading as the contract does: "rfc9557" or "rfc3339".
func (z ZReading) String() string {
	switch z {
	case ZReadingRFC9557:
		return "rfc9557"
	case ZReadingRFC3339:
		return "rfc3339"
	}
	return fmt.Sprintf("ZReading(%d)", uint8(z))
}

// valid reports whether z is one of the two readings.
func (z ZReading) valid() bool { return z == ZReadingRFC9557 || z == ZReadingRFC3339 }

// checkZReading refuses a value that is neither reading, as the options of a parser are refused.
func checkZReading(z ZReading) error {
	if !z.valid() {
		return fmt.Errorf("datetime: ZReading is %d, neither ZReadingRFC9557 nor ZReadingRFC3339", uint8(z))
	}
	return nil
}
