# Changelog

What each version of `ltr8.io/datetime` changed. Its `MAJOR.MINOR` is the project's, the same in
every port; its patch is this port's own.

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
