// Package datetime reads and writes a date, a time with its offset, a date-time, a duration and a
// period, as RFC 3339 and XML Schema 1.1 Part 2 have them, and a count of seconds from the epoch.
//
// A date, a time and a date-time are RFC 3339 section 5.6's full-date, full-time and date-time. A
// duration is XML Schema's dayTimeDuration, with RFC 3339 Appendix A's week. A period is XML
// Schema's yearMonthDuration. Where the library refuses what the RFC admits, a leap second and a
// fraction of ten digits or more, its documentation says so.
//
// A date-time is a [time.Time] and a duration a [time.Duration], which hold what the standards do
// and are read strictly by this package. A date ([Date]), a time with its offset ([OffsetTime])
// and a period ([Period]) are types of the library, since the standard library has none that
// holds them as they were written.
//
// Each form has a format: [DateFormat], [TimeFormat], [DateTimeFormat], [DurationFormat],
// [PeriodFormat] and [EpochSecondsFormat]. A format is made of options by its constructor, such as
// [NewDurationFormat], and [StandardDate], [StandardTime], [StandardDateTime],
// [StandardDuration], [StandardPeriod] and [StandardEpochSeconds] are the formats of no option. A
// count of seconds is POSIX's, from 1970-01-01T00:00:00Z with no leap second, its text an optional
// "-" and digits, and is read to the [time.Time] of its instant in [UnknownOffset]
// (ltr8-io/ltr8-datetime#58). A format reads a whole text, a range of one, or a range of octets,
// with Parse, ParseRange and ParseBytes, and writes a value with Append. A read refuses a text that
// is none with a [*SyntaxError] that says why and where, with a [*LimitError] where it is past a
// limit, and with a [*ConstraintError] that names the option that a text or a value breaks. A write
// refuses a value that the form cannot spell with a [*TextError], and one that the options refuse
// as a read refuses it. A format made with a refusal of the caller's own returns the errors that
// the refusal makes instead.
//
// The offset that is not known, where UTC is known and the local offset is not, is held by a
// [time.Time] as its location, [UnknownOffset]. A trailing "Z" is that offset as RFC 9557 section
// 2.2 reads it, and a known 0 as RFC 3339 section 4.3 as first published reads it: [ZReading] is
// the option of the formats that chooses, and RFC 9557's is the default
// (ltr8-io/ltr8-datetime#24). The library never hands a text to the standard library's time.Parse,
// time.ParseDuration or Format, which read and write what the standards do not. The README names
// the differences.
//
// A text is a string, which holds any bytes, and an index counts bytes. One read serves a text and
// its octets: every text read is ASCII, and the first character beyond it is refused where it
// stands. A read of a range of a larger text judges the range alone, and an index counts from the
// start of the whole text.
//
// A duration's, a period's and a count's text is held to a length, 64 code points by default, which
// a format raises to 512 at most. The length is counted in code points, by ltr8-unicode-units, and
// is judged before any octet of the text is read where the text's length in bytes settles it. The
// refusal of a length, a [*ConstraintError], holds the text's length in code points beside the
// bound, so a read that makes one counts the text whole; Valid and the quiet reads do not.
//
// This is the Go port of ltr8-datetime, a library that answers alike in several languages:
// https://github.com/ltr8-io/ltr8-datetime.
package datetime
