// Package datetime reads and writes a date, a time with its offset, a date-time, a duration and a
// period, as RFC 3339 and XML Schema 1.1 Part 2 have them.
//
// A date, a time and a date-time are RFC 3339 section 5.6's full-date, full-time and date-time. A
// duration is XML Schema's dayTimeDuration, with RFC 3339 Appendix A's week. A period is XML
// Schema's yearMonthDuration. Where the library refuses what the RFC admits, a leap second and a
// fraction of ten digits or more, its documentation says so.
//
// A date-time is a [time.Time] and a duration a [time.Duration], which hold what the standards do
// and are read strictly by this package. A date ([Date]), a time with its offset ([OffsetTime])
// and a period ([Period]) are types of the library, since the standard library has none that
// holds them as they were written. [ParseDate], [ParseOffsetTime], [ParseDateTime],
// [ParseDuration] and [ParsePeriod] read a text and refuse one that is none with a [*SyntaxError]
// that says why and where, or with a [*LimitError] where it is past a limit. A parser made of
// options, such as [NewDurationParser], holds a read to a length and a value to bounds, and refuses
// with a [*ConstraintError] that names the option.
// [Date.Text], [OffsetTime.String], [DateTimeText], [DurationText] and [Period.String] write, and
// [OffsetTime.TextAs] and [DateTimeTextAs] write under a [ZReading].
//
// The offset that is not known, where UTC is known and the local offset is not, is held by a
// [time.Time] as its location, [UnknownOffset]. A trailing "Z" is that offset as RFC 9557 section
// 2.2 reads it, and a known 0 as RFC 3339 section 4.3 as first published reads it: [ZReading] is
// the option of the parsers and the writers that chooses, and RFC 9557's is the default
// (ltr8-io/ltr8-datetime#24). The library never hands a text to the standard library's time.Parse,
// time.ParseDuration or Format, which read and write what the standards do not. The README names
// the differences.
//
// A text is a string, which holds any bytes, and an index counts bytes. One read serves a text and
// its octets: every text read is ASCII, and the first character beyond it is refused where it
// stands. A read of part of a larger text is a read of a slice of it, and an index counts from
// the slice's start.
//
// A duration's and a period's text is held to a length, 64 code points by default, which a parser
// raises to 512 at most. The length is counted in code points, by ltr8-unicode-units, and is
// judged before any octet of the text is read where the text's length in bytes settles it.
//
// This is the Go port of ltr8-datetime, a library that answers alike in several languages:
// https://github.com/ltr8-io/ltr8-datetime.
package datetime
