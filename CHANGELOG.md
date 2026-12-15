# Changelog

What each version of `ltr8-datetime-go` changed. The versions are the project's, the same in every
port.

## Unreleased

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
