# Changelog

What each version of `ltr8.io/datetime` changed. Its `MAJOR.MINOR` is the project's, the same in
every port; its patch is this port's own.

## 1.1.0 - YYYY-MM-DD

The functions and the parsers become formats, one for each form, which read and write a value under
one set of options, for ltr8-io/ltr8-io-standards#99, and a sixth format reads and writes a count
of seconds from the epoch, for ltr8-io/ltr8-datetime#58. The suite's pin moves to
ltr8-io/ltr8-datetime at `0f21483`, which adds the count's cases and is written to version 3 of the
case format. Against 1.0.0 it removes released names; each break is listed here.

What a caller of 1.0.0 loses:

- `ParseDate`, `ValidDate`, `ParseOffsetTime`, `ValidOffsetTime`, `ParseDateTime`,
  `ValidDateTime`, `ParseDuration`, `ValidDuration`, `ParsePeriod` and `ValidPeriod`.
- `NewDateParser`, `NewOffsetTimeParser`, `NewDateTimeParser`, `NewDurationParser` and
  `NewPeriodParser`, and `DateParser`, `OffsetTimeParser`, `DateTimeParser`, `DurationParser` and
  `PeriodParser` with their `Parse`, `Valid` and `Violation`.
- `Date.Text`, `OffsetTime.TextAs`, `DateTimeText`, `DateTimeTextAs` and `DurationText`.

What it gains:

- `DateFormat`, `TimeFormat`, `DateTimeFormat`, `DurationFormat` and `PeriodFormat`, each used as a
  pointer: an immutable value that reads a text to the value and writes the value, made by
  `NewDateFormat` and its like from the options of 1.0.0's names, which gain `ReadRefusal` and
  `WriteRefusal`. Each is named for the hub's name of what it reads: the time's is `TimeFormat`,
  made by `NewTimeFormat` from `OffsetTimeOptions`, and answers an `OffsetTime`. `StandardDate`,
  `StandardTime`, `StandardDateTime`, `StandardDuration` and `StandardPeriod` are the formats of no
  option. A method of each option's name answers what holds in a format, the defaults among it. The
  zero format panics where it is used, and `==` of two does not compile.
- The reads of each, of a `string`, a range of one and a range of a `[]byte`: `Parse`,
  `ParseRange` and `ParseBytes`; `TryParse` and its two, which answer `false` and make no error
  where the read refuses; `ParseString` and its two, which answer the text as given, judged as
  `Parse` judges it, and `TryParseString` and its two; and `Valid`, `ValidRange` and `ValidBytes`.
  A duration's format reads its count, `ParseNanoseconds`, and a period's its months,
  `ParseMonths`, each in the same six forms. An index of a range counts from the start of the text
  given. A read of octets judges them where they are. A range out of order or past `len(text)`
  panics with the library's message before any octet is read, a range of a `[]byte` within its
  `cap` among them.
- `ParseDateValue`, `ParseTimeValue`, `ParseDateTimeValue`, `ParseDurationValue` and
  `ParsePeriodValue`, each with its `Range` and `Bytes` and a `TryParse` of each: a read that hands
  the fields of the value to a function of the caller's, called once the text is judged.
- The writes of each, which append to a `[]byte`: `Append` of the value; `AppendFields` of a date's,
  a time's or a date-time's fields, `AppendNanoseconds` of a duration's count and `AppendMonths` of
  a period's; and `AppendString` of a text as it is; with `Writable`, `WritableFields`,
  `WritableNanoseconds`, `WritableMonths` and `WritableString`. A value that a format reads it
  writes, and one that its read would refuse its write refuses alike, for the same constraint; a
  length bound is the one exception. Fields that make no value are refused with a `*RangeError`. A
  refused write answers the destination as it was.
- `DateReadRefusal`, `DateWriteRefusal` and their like for each format, interfaces whose methods
  make the error a refused read or write returns, each handed the format: a read's the very string
  the read was given and its range, a read of octets a copy of the array up to the range's end, and
  a write's the text and never the value, a write's `Length` no text, and `Unwritable` nothing of
  the value. A nil one is the library's errors. A refusal that answers a nil error panics.

- `EpochSecondsFormat`, made by `NewEpochSecondsFormat` from `EpochSecondsOptions`, and
  `StandardEpochSeconds`: a count of seconds from 1970-01-01T00:00:00Z, leap seconds not counted,
  read from `["-"] 1*DIGIT` to the `time.Time` of its instant in `UnknownOffset()`, by `Parse` and
  its forms, to the `int64` count by `ParseSeconds` and its forms, and to the text as given by
  `ParseString`, with `ParseEpochSecondsValue` and its forms; and written by `Append` of a
  `time.Time`, `AppendSeconds` of a count and `AppendString`, with `Writable`, `WritableSeconds` and
  `WritableString`. Its options are `AllowLeadingZeros`, off unless set; `MinLength` and
  `MaxLength`, 0 and 64 unless set and 512 at most; `MaxDigits`, unset unless given and 1 to 512,
  which holds a count's text to that many digits as written, leading zeros among them and the sign
  not; and `Min`, `ExclusiveMin`, `Max` and `ExclusiveMax`, each an `*int64`, which are the years
  0000 to 9999 where no bound of a side is set, and may be set to ±999,999,999,999,999 and no
  further. A text not of the form, and a digit past `MaxDigits`, are refused with a `*SyntaxError`
  of `ReasonDigit`; a length or a count the options refuse with a `*ConstraintError`. A `time.Time`
  with a fraction of a second is refused, through `EpochSecondsWriteRefusal.Unwritable`, by default
  with a `*TextError` of the new `TextReasonFraction`. `EpochSecondsReadRefusal` and
  `EpochSecondsWriteRefusal` add `MaxDigits`, handed its figure and the index of the first digit
  past it.
- `ConstraintError.Count`, before `Bound`: the length in code points of the text refused for
  `MinLength` or `MaxLength`, of the text read or of the text a write would have written, and -1
  for every other constraint. A read that refuses a text for its length counts it
  whole to make the error; `Valid`, the quiet reads and the checks count no more than the judgement
  needs.

What it must change:

- Each removed call becomes a call on a format, and the README's table, From 1.0.0, gives the one
  for each. `new(64)` of an option becomes `new(int64(64))`: `MinLength`, `MaxLength` and
  `FractionDigits` are each an `*int64`, and were an `*int`. The format beside an error of
  `NewDateFormat` and its like is nil, where the parser beside one was the zero one.
- `ConstraintError.Bound` is an `int64`, and was an `int`. The error is 32 bytes, and was 24. A
  text far past the maximum, which 1.0.0's reads refused unread, is counted whole for the error's
  `Count`, from about 0.2 ms for 1 MiB of ASCII to about 3 ms for 1 MiB of ill-formed octets, the
  dearest; a caller that reads such texts and wants no count uses `TryParse` or `Valid`. So is a
  text given to `UnmarshalText`.
- A format's write of a duration or a period is held to the format's `MinLength` and `MaxLength`,
  as its read is, and its write of any value to the format's bounds, `FractionDigits` and
  `MultipleOf`: a write refuses for the option what a read would refuse.
- `ConstraintError.Bound` is the figure of the option broken wherever that figure is a whole
  number, of a read and of a write, and was 1.0.0's figure of a length alone, -1 of any other
  option. It answers the `FractionDigits` of a time, a date-time and a duration refused for it, and
  of a count of seconds refused for `Min`, `ExclusiveMin`, `Max` or `ExclusiveMax` the bound's count
  of seconds as the option gives it, or -62167219200 or 253402300799 where no bound of that side is
  set: the figure its caller's refusal is handed. A bound held in the value's own type, of a date, a
  time, a date-time, a duration or a period, `MultipleOf` among them, is -1 as it was. A caller that
  told a length from another constraint by a `Bound` of -1 tests `Constraint`, or `Count`, which is
  a length's alone. No type changes.
- Two formats of the same reading are two values, where two parsers of the same reading were `==`.
- A switch over a `TextReason` meets `TextReasonFraction`, which a write of a count alone gives.

No answer of a read changed: every text of the five formats is read or refused as 1.0.0 read or
refused it, for the same reason at the same index, and every value written by a standard format is
written as 1.0.0 wrote it, or refused for the same reason.

## 1.0.0 - 2026-12-17

The first release. It implements the project's contract at its first version, and passes the
hub's conformance suite of 5,364 cases in 26 files, but for the cases of the three capabilities it
declares lacking: `lone_surrogates`, `MAGNITUDE` and `MONTHS_RANGE` (`Refs
ltr8-io/ltr8-datetime#19`).

- Added: the package `datetime`, which reads RFC 3339's full-date, full-time and date-time and XML
  Schema 1.1 Part 2's day-time and year-month durations, strictly, and writes one text for each. A
  date is a `Date`, a time with its offset an `OffsetTime`, a date-time a `time.Time`, a duration a
  `time.Duration` and a period a `Period`. A text is a `string`, which holds any bytes, and an index
  counts bytes. The library refuses a leap second, which RFC 3339 admits. `Date`, `OffsetTime` and
  `Period` write and read as text, so `encoding/json` gives them as strings.
- Added: the reading of `Z`, `ZReading`, an option of `OffsetTimeOptions` and `DateTimeOptions`
  (`Refs ltr8-io/ltr8-datetime#24`). Under `ZReadingRFC9557`, the zero value and the default, `Z`,
  `z` and `-00:00` are the unknown offset and `+00:00` is a known 0, as RFC 9557 section 2.2 has
  it; under `ZReadingRFC3339`, `Z`, `z` and `+00:00` are a known 0 and `-00:00` is the unknown
  offset, as RFC 3339 first had it. A `time.Time` holds the unknown offset as the location
  `UnknownOffset()`, and a known 0 as `time.UTC`, so a caller who tests `t.Location() == time.UTC`
  after a read of `Z` finds it false, and a caller's `time.Now().UTC()` is written `+00:00` by
  default. `OffsetTime.TextAs` and `DateTimeTextAs` write under a `ZReading`; `OffsetTime.String`,
  `OffsetTime.MarshalText` and `DateTimeText` write under the default. The option refuses no text
  and moves no bound.
- Added: parsers made from options, `NewDateParser` and its like, which hold a read to bounds, a
  fraction of some digits and a multiple, and a duration's or a period's text to a length,
  `MinLength` and `MaxLength`, in code points, 64 by default and 512 at most. A character of any
  width counts one, and so does each maximal subpart of octets that are no UTF-8. `Violation` names
  the option a value breaks.
- Added: three kinds of refusal, each a `ParserError`, the target of `errors.As`
  (`Refs ltr8-io/ltr8-datetime#43`). A `*SyntaxError` holds a `Reason` and an `Index`; a
  `*ConstraintError` holds a `Constraint` and `Bound`, the `MinLength` or `MaxLength` a text was
  held to in code points, and -1 for any other option; a `*LimitError` holds a `Limit`
  (`LimitFractionLength`, `LimitMagnitude` or `LimitMonthsRange`), its `Bound` as an `int64` and its
  `Index`. A writer's refusal is a `*TextError`. A refusal holds nothing of the text, so it can be
  logged. A later minor version may add a kind, a reason, a constraint or a limit, so a switch over
  any of them keeps a default arm.

The module requires `ltr8.io/unicode-units`, of the same family, which counts the length, and
nothing else.
