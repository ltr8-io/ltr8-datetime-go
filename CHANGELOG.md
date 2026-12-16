# Changelog

What each version of `ltr8.io/datetime` changed. Its `MAJOR.MINOR` is the project's, the same in
every port; its patch is this port's own.

## Unreleased

- Changed: **a `Z` is now read as the unknown offset, and `Z` and `+00:00` are two values.** RFC
  9557 section 2.2 revises RFC 3339 section 4.3, and the library follows it by default. `Z`, `z` and
  `-00:00` are the unknown offset, which a `time.Time` holds as the location `UnknownOffset()`, and
  `+00:00` is a known 0, which is `time.UTC`. A caller who tests `t.Location() == time.UTC` after a
  read of `Z` now finds it false, and `OffsetTime.UnknownOffset()` is true for a `Z`. Almost every
  date-time in use ends in `Z`, so almost every value read now holds the unknown offset. The
  instant, every order and every bound are unchanged. The text written changes with it: the
  unknown offset is written `Z` and a known 0 `+00:00`, so a caller's `time.Now().UTC()` is written
  `+00:00` by default, where it was `Z`, and the zero `OffsetTime` is written `00:00:00+00:00`. A
  `time.Time` is read by its location: `UnknownOffset()` is the unknown offset, `time.UTC` and any
  other location of offset 0 are a known 0, and a bare instant is made the unknown offset by
  `t.In(UnknownOffset())`. (`Refs ltr8-io/ltr8-datetime#24`)
- Added: `ZReading`, with `ZReadingRFC9557` (the zero value, the default) and `ZReadingRFC3339`,
  an option of `OffsetTimeOptions` and `DateTimeOptions`. Under `ZReadingRFC3339`, `Z`, `z` and
  `+00:00` are a known 0 and `-00:00` is the unknown offset, as RFC 3339 first published has it.
  The option refuses no text and moves no bound. `OffsetTime.TextAs` and `DateTimeTextAs` write
  under a `ZReading`: under `ZReadingRFC3339` a known 0 is written `Z` and the unknown offset
  `-00:00`. `OffsetTime.String`, `OffsetTime.MarshalText` and `DateTimeText` write under the
  default. The conformance suite is pinned to the hub's commit fdc663a, of 5,364 cases.
  (`Refs ltr8-io/ltr8-datetime#24`)
- Changed: a text past a limit is refused as a `*LimitError`, which holds the `Limit`, its `Bound`
  as an `int64` and its `Index`. `FRACTION_LENGTH`, `MAGNITUDE` and `MONTHS_RANGE` are the `Limit`s
  `LimitFractionLength`, `LimitMagnitude` and `LimitMonthsRange`, and no longer a `Reason`:
  `ReasonFractionLength`, `ReasonMagnitude` and `ReasonMonthsRange` are gone. A switch over the
  kinds of refusal keeps a default arm. A refusal when a duration or a period is written keeps its
  `TextReasonMagnitude`. (`Refs ltr8-io/ltr8-datetime#43`)
- Changed: `*ParseError` is `*SyntaxError`, for all five formats. `ParserError` is an interface that
  `*SyntaxError`, `*ConstraintError` and `*LimitError` alone implement, the target of `errors.As`
  for any. `*ConstraintError` gains `Bound`, the `MinLength` or `MaxLength` a text was held to in
  code points, and -1 for any other option. The conformance suite is pinned to the hub's `main` of
  2026-12-16, whose README lists the three limits. (`Refs ltr8-io/ltr8-datetime#43`)
- Added: the first implementation of dates, times and durations for Go (`Refs
  ltr8-io/ltr8-datetime#19`). The package `datetime` reads RFC 3339's full-date, full-time and
  date-time and XML Schema 1.1 Part 2's day-time and year-month durations, strictly, and writes
  one text for each. A date is a `Date`, a time with its offset an `OffsetTime`, a date-time a
  `time.Time`, a duration a `time.Duration` and a period a `Period`. A text that is none is
  refused with a reason and an index, and the error holds nothing of the text. The library refuses
  a leap second and a fraction of ten digits or more, which RFC 3339 admits. The offset `-00:00`
  is the location `UnknownOffset()`. A parser holds a read of a duration or a period to a length,
  64 octets by default and 512 at most, and every value to bounds, a fraction of some digits and a
  multiple. `Date`, `OffsetTime` and `Period` write and read as text, so `encoding/json` gives
  them as strings.
- Changed: a duration's and a period's length limits, `MinLength` and `MaxLength`, count code
  points of the text and no longer octets (`Refs ltr8-io/ltr8-datetime#30`). The defaults, 64, and
  the upper bound, 512, are the same. A character of any width counts one, and so does each
  maximal subpart of octets that are no UTF-8. A text of more than four times the maximum in
  octets, or of fewer octets than the least, is still refused without a read of it; one between
  is read as far as the count needs. The module requires `ltr8.io/unicode-units`, which counts the
  length; it had no dependency. A refusal holds nothing of the text, as before, and a test now
  holds that for the refusals of a length and of octets that are no UTF-8.
