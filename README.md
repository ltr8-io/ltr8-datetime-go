# ltr8-datetime-go

`datetime` is a Go package that reads and writes a date, a time with its offset, a date-time, a
duration and a period, strictly, as [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339) and
[XML Schema 1.1 Part 2](https://www.w3.org/TR/xmlschema11-2/) have them, and a count of seconds from
the epoch. Each form has a format, which reads a text to a value and writes a value as its one
text, under options that hold a read of a duration, a period or a count to a length and a value to
bounds. It tells a caller why and where a text is
refused.

Each form is credited to the standard that has it:

| Form | From | Value |
|---|---|---|
| date | RFC 3339 section 5.6, `full-date` | a `Date` of this package |
| time with an offset | RFC 3339 section 5.6, `full-time` | an `OffsetTime` of this package |
| date-time | RFC 3339 section 5.6, `date-time` | a `time.Time` |
| duration | XML Schema 1.1 Part 2 section 3.4.27, `dayTimeDuration`, and the week of RFC 3339 Appendix A | a `time.Duration` |
| period | XML Schema 1.1 Part 2 section 3.4.26, `yearMonthDuration` | a `Period` of this package |
| count of seconds | POSIX.1-2024 XBD section 4.19, Seconds Since the Epoch, negative as RFC 9651 section 3.3.7 reads it | a `time.Time` in `UnknownOffset()`, and an `int64` |

The sign of a duration, its fraction and a component left out between two others (`PT1H1S`) are
XML Schema's, and RFC 3339 Appendix A has none of the three. The week, which stands alone (`P2W`),
is RFC 3339's, and XML Schema has none. What a trailing `Z` means is the reading of `Z`, an option
(A time with an offset; ltr8-io/ltr8-datetime#24).

It is the Go port of the ltr8-datetime project, one library in several languages, whose hub is
[ltr8-io/ltr8-datetime](https://github.com/ltr8-io/ltr8-datetime). This port's page is
https://ltr8.io/datetime/go, and the documentation of the ltr8 libraries is published at
https://ltr8.io.

```
go get ltr8.io/datetime@v1.0.0
```

This README is of `main`, which is not released: it reads and writes by formats, where 1.0.0 has
functions and parsers. From 1.0.0, below, gives the call on a format for each name of 1.0.0.

## What the library refuses that the standard admits

- **A leap second.** RFC 3339 section 5.7 admits a second of 60 at the end of a UTC day, and no
  `time.Time` holds one. `23:59:60Z` is refused as `LEAP_SECOND`, at the second. A second of 61 or
  more is refused as `SECOND`.
- **A fraction of ten digits or more.** RFC 3339's `time-secfrac` is one or more digits, and a
  nanosecond is nine. `10:00:00.1234567890Z` is refused as a `*LimitError` of `FRACTION_LENGTH`,
  even where the digit past the ninth is 0. A duration's fraction is held to nine digits as well.
- **A duration of more than 2^63 - 1 nanoseconds either side of zero**, since a `time.Duration`
  holds no more. `-9223372036854775808` nanoseconds is a `time.Duration` and has no text, which
  a write refuses.
- **A period of months outside -2^31 to 2^31 - 1**: a `Period` holds 32 bits.
- **A year or a month in a duration, and a day, a week or a time part in a period.** A duration
  holds no year or month, whose length is not exact, and a period holds no day. A week stands alone
  in a duration, as RFC 3339 Appendix A has it, and is refused beside another component.

## Use

The package's name is `datetime`, the last element of its import path:

```
import datetime "ltr8.io/datetime"
```

A **format** reads a text to a value and writes a value as its text, under the options it was made
of. There is one for each form: `DateFormat`, `TimeFormat`, `DateTimeFormat`,
`DurationFormat` and `PeriodFormat`, each used as a pointer. `StandardDate`, `StandardTime`,
`StandardDateTime`, `StandardDuration` and `StandardPeriod` are the formats of no option, and
`NewDateFormat` and its like make one of options, or refuse options that admit nothing. A format is
immutable and keeps nothing of what it reads or writes, so any number of goroutines share one. The
zero value of a format type is none that a caller made, and panics where it is used, naming its
constructor; `==` of two formats does not compile, since two made of different options may read
alike.

A read gives a value and an error, and beside an error the value is the zero one: the zero `Date`,
`OffsetTime` and `Period`, the zero `time.Time` and the duration 0. A text is a `string`, which
holds any octets, and an index counts octets. Every text read is ASCII, and the first character
beyond it is refused where it stands.

### The reads

Each read takes a whole `string`, a range of one, or a range of a `[]byte`:

| Read | Of a text | Of a range of a text | Of a range of octets | Answers |
|---|---|---|---|---|
| The value | `Parse(text)` | `ParseRange(text, from, to)` | `ParseBytes(octets, from, to)` | the value and an `error` |
| Quiet | `TryParse` | `TryParseRange` | `TryParseBytes` | the value and `false` where `Parse` refuses |
| The text as given | `ParseString` | `ParseStringRange` | `ParseStringBytes` | the text itself, judged as `Parse` judges it, and an `error` |
| Quiet | `TryParseString` | `TryParseStringRange` | `TryParseStringBytes` | the text and `false` where it refuses |
| The check | `Valid` | `ValidRange` | `ValidBytes` | whether `Parse` reads it |
| The count of a duration | `ParseNanoseconds` | `ParseNanosecondsRange` | `ParseNanosecondsBytes` | the `int64` that the `time.Duration` is, and `TryParseNanoseconds` and its two |
| The count of a period | `ParseMonths` | `ParseMonthsRange` | `ParseMonthsBytes` | the `int32` of months, and `TryParseMonths` and its two |
| A value function | `ParseDateValue(f, text, value)` | `ParseDateValueRange` | `ParseDateValueBytes` | the caller's value and an `error`, and `TryParseDateValue` and its two; and so for each format |

Every read of one format reads a text exactly where `Parse` does, and refuses it for the same reason
at the same index. **An index counts bytes from the start of the text given**, and not from `from`:
a range is read where it lies, so that an index is one into the caller's whole text. A read of
octets judges them where they are, with no copy. The quiet reads and the checks make no error and
call no refusal, and allocate nothing. A range out of order or past `len(text)` panics with the
library's message, before any octet is read, and a range of a `[]byte` is held to its `len` and not
its `cap`.

```go
// A range of a larger text is read where it lies, and an index counts from the text's start.
document := `{"due": "2026-02-30"}`
_, err := datetime.StandardDate.ParseRange(document, 9, 19)
fmt.Println(err)
_, ok := datetime.StandardDate.TryParseBytes([]byte(document), 9, 19)
fmt.Println(ok)
// Output:
// datetime: not a date: a day that the month does not have, at byte 17
// false
```

The reads by a value function are functions of the package, since a method of Go 1.26 cannot take a
type parameter. The function is handed the fields of the value read: a date's year, month and day; a
time's hour, minute, second, nanosecond, offset in minutes and whether it is the unknown offset
under the format's reading of `Z`; a date-time's date and then its time; a duration's nanoseconds;
a period's months. It is called once, after the whole text is judged, and never for a text refused.

```go
// A value function makes a caller's own value of the fields, once the text is judged.
type day struct {
	year         int64
	month, dayOf int
}
d, err := datetime.ParseDateValue(datetime.StandardDate, "2024-02-29",
	func(year int64, month, dayOf int) day { return day{year, month, dayOf} })
fmt.Println(d, err)
out, err := datetime.StandardDate.AppendFields(nil, d.year, d.month, d.dayOf)
fmt.Println(string(out), err)
// Output:
// {2024 2 29} <nil>
// 2024-02-29 <nil>
```

### The writes

Each write appends to a `[]byte` and answers the longer slice, or the slice as it was and an error:

| Write | Of | Check |
|---|---|---|
| `Append(dst, v)` | the value | `Writable(v)` |
| `AppendFields(dst, ...)` | a date's, a time's or a date-time's fields, as `NewDate` and `NewOffsetTime` take them | `WritableFields` |
| `AppendNanoseconds(dst, n)` | a duration's count | `WritableNanoseconds` |
| `AppendMonths(dst, m)` | a period's count | `WritableMonths` |
| `AppendString(dst, text)` | a text, as it is | `WritableString`, which is `Valid` |

**A value that a format reads it writes, and one that its read would refuse its write refuses
alike**, for the same constraint. A write judges a value that the form cannot spell first, then the
length of the text it would write, then the options in the order a read judges them. The one
exception is a bound on the text's spelling: a duration or a period read from a text led by zeros
is written as its one text, which may be shorter than `MinLength`, and the write refuses it for
that. `ParseString` and `AppendString` keep the text as it was given, and agree under every option.
Fields that make no value are the caller's fault: `AppendFields` refuses them with a `*RangeError`,
before anything else is judged and through no refusal. A refused write answers `dst` as it was and
writes nothing past its length.

```go
// The text as it was given is read and written as it is, under every option; the value is
// written as its one text.
text, err := datetime.StandardDuration.ParseString("P0001DT00H")
fmt.Println(text, err)
out, _ := datetime.StandardDuration.AppendString(nil, text)
d, _ := datetime.StandardDuration.Parse(text)
again, _ := datetime.StandardDuration.Append(nil, d)
fmt.Println(string(out), string(again))
// Output:
// P0001DT00H <nil>
// P0001DT00H PT24H
```

### A date

A `Date` is a calendar date of the proleptic Gregorian calendar: a year, which is an `int64` and
may be negative, a month 1 to 12 and a day. It holds no time zone, and none of its values changes.
The zero `Date` is `0000-01-01`, so that no `Date` is one that does not exist. `==` compares what
was written, and `Compare` is the order. `NewDate` makes one of fields and refuses fields that make
no date with a `*RangeError`; `DateOf` is the date of a `time.Time` in its own offset and refuses
nothing; `In` is the midnight that begins a date in a location.

```go
d, err := datetime.StandardDate.Parse("2026-05-17")
fmt.Println(d.Year(), d.Month(), d.Day(), err)

_, err = datetime.StandardDate.Parse("2026-02-30")
var refusal *datetime.SyntaxError
if errors.As(err, &refusal) {
	fmt.Println(refusal.Reason, refusal.Index)
}
// Output:
// 2026 5 17 <nil>
// DAY 8
```

The standard library has no type for a date: a `time.Time` is an instant.

The years of a `Date` are -292277022399 to 292277024626, those in which `In` gives a `time.Time`
whose `Date` method gives the date back and whose order is the date's. Past them the host's own
fields wrap, and `DateOf` of such a `time.Time` gives what `Date` gives. A year outside 0000 to 9999
is held and has no text: a write refuses it with a `*TextError` of `YEAR`, and `String`, which is
for printing, writes the year with a sign (`-0001-01-01`, `+10000-01-01`). The text of a date read
is that of the text.

### A time with an offset

An `OffsetTime` is an hour, a minute, a second, a fraction of a second to the nanosecond and an
offset in whole minutes from -23:59 to +23:59, **held as it was written**: `10:00:00+19:00` is not
turned into `15:00:00Z`, and `10:00:00Z` and `11:00:00+01:00` are two values, as are `Z` and
`+00:00` by default. `UnknownOffset` says that the offset is the unknown offset, below. `Compare` is
the order of the time of day at UTC, modulo a day, and calls such pairs level. The zero value is
`00:00:00` at a known offset of 0, which is written `00:00:00+00:00`.

```go
t, err := datetime.StandardTime.Parse("10:30:15.25+05:30")
fmt.Println(t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.OffsetMinutes(), err)

// A leap second is refused, which RFC 3339 admits.
_, err = datetime.StandardTime.Parse("23:59:60Z")
fmt.Println(err)
// Output:
// 10 30 15 250000000 330 <nil>
// datetime: not a time: a leap second, which this library refuses, at byte 6
```

#### What `Z` means

An offset is a known number of minutes, 0 included, or the **unknown offset**: the time is known in
UTC, and the offset to local time is not. RFC 3339 section 4.3 as first published gave the unknown
offset to `-00:00`, and said that `Z` and `+00:00` imply that UTC is the preferred reference.
RFC 9557 section 2.2 revises it: `Z` says that UTC is known and the local offset is not, and
`+00:00` alone says that UTC is the preferred reference. Almost every date-time in use ends in `Z`,
so the two texts read most of them differently, and the reading is an option, `ZReading`, of
`OffsetTimeOptions` and `DateTimeOptions`:

| Text | `ZReadingRFC9557`, the default | `ZReadingRFC3339` |
|---|---|---|
| `Z`, `z` | the unknown offset | a known 0 |
| `+00:00` | a known 0 | a known 0 |
| `-00:00` | the unknown offset | the unknown offset |

The zero value of the option is the default, so a caller who sets nothing, and `StandardTime`
and `StandardDateTime`, read as RFC 9557 does. The option refuses no text and moves no bound: the
instant, every order and every bound are the same under both. **A `Z` read by this library is the
unknown offset** by default, and `Z` and `+00:00` are two values.

A format writes by its own reading, since a value does not keep it. `String` of an `OffsetTime`
and `OffsetTime.MarshalText` write under the default, as the standard formats do. Under the default
the unknown offset is written `Z` and a known 0 is `+00:00`; under `ZReadingRFC3339` a known 0 is
written `Z` and the unknown offset `-00:00`. A text read and written by one format says what it
said: a text read under one reading and written under the other changes what it says.

### A date-time

A date-time is a `time.Time`, which holds an instant and a location, and the library reads it
strictly. A text with an offset of whole hours from -12 to +14 gets the location the standard
library makes for it, `+00:00` gets `time.UTC`, and no read gives `time.Local`. Another offset gets
a location of its own, which costs three allocations.

The unknown offset is held by a `time.Time` as its location, `UnknownOffset()`, which a caller
knows by its pointer. Under the default reading `Z`, `z` and `-00:00` are read at that location,
and a caller who tests `t.Location() == time.UTC` after a read of `Z` finds it false. It is a
function and not a variable, as `time.UTC` is a variable that a caller can assign to and this
cannot be. The `Location` it points to can still be overwritten through the pointer, as the one of
`time.UTC` can, and nothing here prevents it. Add, AddDate, Round and Truncate keep the location.
`UTC`, `Local` and `In`, and `time.Unix`, give another, and so does marshalling to JSON or binary:
the mark is lost, as the host's own methods lose it, and the offset of 0 that remains is a known 0,
written `+00:00`.

**A `time.Time` that a caller makes** is read by its location. One in `UnknownOffset()` is the
unknown offset. One in `time.UTC`, or in any other location of offset 0, names an offset and is a
known 0, so a caller's `time.Now().UTC()` is written `+00:00` by default. A `time.Time` that names
an offset other than 0 is that offset. A bare instant, with no offset to name, is made the unknown
offset by `t.In(datetime.UnknownOffset())`. The Go value holds the mark, so no writer asks the
caller which a zero offset is.

```go
t, err := datetime.StandardDateTime.Parse("1996-12-19T16:39:57-08:00")
_, offset := t.Zone()
fmt.Println(t.UTC().Format(time.RFC3339), offset, err)

// Z is the offset that is not known, as RFC 9557 reads it, and +00:00 is a known 0. The
// location tells them apart.
z, _ := datetime.StandardDateTime.Parse("2026-05-17T10:00:00Z")
plus, _ := datetime.StandardDateTime.Parse("2026-05-17T10:00:00+00:00")
fmt.Println(z.Location() == datetime.UnknownOffset(), plus.Location() == datetime.UnknownOffset(),
	z.Equal(plus))

// RFC 3339 as first published reads Z as a known 0, and a format takes that reading.
p, _ := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339})
old, _ := p.Parse("2026-05-17T10:00:00Z")
fmt.Println(old.Location() == time.UTC)
// Output:
// 1996-12-20T00:39:57Z -28800 <nil>
// true false true
// true
```

`Append` writes a `time.Time`, and refuses what the form cannot write instead of writing it as
`Format` does: a year outside 0000 to 9999 in the time's own offset, an offset of 24 hours or more,
and an offset that has seconds, as Monrovia's of 1960 has, each a `*TextError` of its reason. A
format of `ZReadingRFC3339` writes under that reading of `Z`.

```go
t := time.Date(2026, 5, 17, 10, 30, 0, 0, time.FixedZone("", 5*3600+1800))
out, err := datetime.StandardDateTime.Append([]byte("at "), t)
fmt.Println(string(out), err)

// A year that the form cannot write is refused, and is not written as the host does.
out, err = datetime.StandardDateTime.Append(nil, time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
fmt.Println(len(out), err)
// Output:
// at 2026-05-17T10:30:00+05:30 <nil>
// 0 datetime: the year is outside 0000 to 9999, which the form cannot write
```

A zero offset is written as the reading of `Z` says:

```go
// A Z is the unknown offset, and writes as a Z. +00:00 is a known 0, and writes as +00:00.
z, _ := datetime.StandardDateTime.Parse("2026-05-17T10:00:00Z")
out, _ := datetime.StandardDateTime.Append(nil, z)
fmt.Println(string(out))

// Under RFC 3339 as first published, the unknown offset is -00:00 and a known 0 is Z.
first, _ := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339})
out, _ = first.Append(nil, z)
fmt.Println(string(out))

// A caller's own time.Time in UTC names an offset, and is a known 0.
now := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
out, _ = datetime.StandardDateTime.Append(nil, now)
fmt.Println(string(out))

// A bare instant, with no offset to name, is the unknown offset by the location.
out, _ = datetime.StandardDateTime.Append(nil, now.In(datetime.UnknownOffset()))
fmt.Println(string(out))
// Output:
// 2026-05-17T10:00:00Z
// 2026-05-17T10:00:00-00:00
// 2026-05-17T10:00:00+00:00
// 2026-05-17T10:00:00Z
```

### A duration

A duration is a `time.Duration`: the text is a number of nanoseconds, with `D` as 24 hours and `W`
as 7 days, since no calendar is asked. A write is of hours, minutes and seconds and no day,
so that a consumer reads no day as a calendar day: 3 weeks are `PT504H`. Components that are zero
are left out, and zero is `PT0S`.

```go
d, err := datetime.StandardDuration.Parse("P1DT2H3M4.5S")
fmt.Println(d, err)

out, _ := datetime.StandardDuration.Append(nil, 90*time.Minute)
fmt.Println(string(out))

// The year and the month are not a number of nanoseconds, and a period holds them.
_, err = datetime.StandardDuration.Parse("P1Y")
fmt.Println(err)
// Output:
// 26h3m4.5s <nil>
// PT1H30M
// datetime: not a duration: a component that the format does not hold, at byte 2
```

### A period

A `Period` is a number of months, an `int32`: `P1Y6M` is 18. It has `Months`, `Compare`, `String`
and `NewPeriod`, and a format reads and writes its count, an `int32`, as well. A year is 12 months
and no other length. The zero value is `P0M`.

```go
p, err := datetime.StandardPeriod.Parse("P1Y6M")
fmt.Println(p.Months(), p, err)
// Output:
// 18 P1Y6M <nil>
```

### A count of seconds

`EpochSecondsFormat` reads a count of seconds from 1970-01-01T00:00:00Z, leap seconds not counted,
as POSIX counts them: "each and every day shall be accounted for by exactly 86400 seconds". POSIX
leaves a negative count undefined, and the format reads one as RFC 9651 section 3.3.7 does, a
delta before the epoch. Its text is an optional `-` and ASCII digits, `["-"] 1*DIGIT`, with no `+`,
no fraction, no exponent and no leading zero unless `AllowLeadingZeros` is set; `-0` is 0. It is
ltr8-io/ltr8-datetime#58's, for RFC 9651's Date, whose library is to read it through this one.

A read answers the instant, a `time.Time` in `UnknownOffset()`, since a count names no offset;
`ParseSeconds` and its forms answer the count, an `int64`; and `ParseString` the text as it was
given. `Append` writes a `time.Time`'s count whatever its location, and `AppendSeconds` a count:
`-` and the digits with no leading zero, as `strconv.FormatInt` writes them. A `time.Time` with a
fraction of a second is refused, not cut, with a `*TextError` of `TextReasonFraction`.

The count is held to the years 0000 to 9999 of the other formats, -62167219200 to 253402300799,
where no bound of a side is set, and `Min` and `Max` answer those bounds in force. A bound may be
set to -999999999999999 or 999999999999999, the fifteen digits of RFC 9651's Integer, and no
further, so a count of more digits than any bound reaches is refused for its bound, whatever its
digits, and never wraps. `MaxDigits` bounds the digits as written, leading zeros among them and the
sign not, as RFC 9651 section 4.2.4 counts an Integer's: a digit past it is refused for `DIGIT` at
its place, before the count is judged. A format of `AllowLeadingZeros`, `MaxDigits` 15 and the
widest bounds reads RFC 9651's Date after its `@`.

```go
t, err := datetime.StandardEpochSeconds.Parse("1779013800")
fmt.Println(t.UTC().Format(time.RFC3339), t.Location() == datetime.UnknownOffset(), err)
seconds, err := datetime.StandardEpochSeconds.ParseSeconds("-1")
fmt.Println(seconds, err)

// A count names no offset, so a date-time format writes its instant with the unknown offset.
out, _ := datetime.StandardDateTime.Append(nil, t)
fmt.Println(string(out))

// No leading zero is read unless a format allows it, and the years are 0000 to 9999.
_, err = datetime.StandardEpochSeconds.Parse("007")
fmt.Println(err)
_, err = datetime.StandardEpochSeconds.Parse("253402300800")
fmt.Println(err)
// Output:
// 2026-05-17T10:30:00Z true <nil>
// -1 <nil>
// 2026-05-17T10:30:00Z
// datetime: not a count of seconds: a character that no count holds there, at byte 1
// datetime: the value is after Max
```

```go
// RFC 9651's Date after its "@": leading zeros, at most fifteen digits, and the widest bounds.
sf, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{AllowLeadingZeros: true,
	MaxDigits: new(int64(15)), Min: new(int64(-999999999999999)), Max: new(int64(999999999999999))})
if err != nil {
	panic(err)
}
seconds, err := sf.ParseSeconds("0001659578233")
fmt.Println(seconds, err)
_, err = sf.ParseSeconds("1000000000000000")
fmt.Println(err)

// A count is written with no leading zero, and an instant with a fraction is refused, not cut.
out, err := sf.AppendSeconds(nil, seconds)
fmt.Println(string(out), err)
_, err = sf.Append(nil, time.UnixMilli(1500))
fmt.Println(err)
// Output:
// 1659578233 <nil>
// datetime: not a count of seconds: a character that no count holds there, at byte 15
// 1659578233 <nil>
// datetime: the instant has a fraction of a second, which a count of seconds cannot write
```

A count past the widest bound has a text, which no format writes, since a format writes only what
its read reads: `strconv.FormatInt` writes it. The suite states each such count refused for its
bound.

## What it refuses

A text that is no value gives a `*SyntaxError`, which `errors.As` and `errors.AsType` find. Its
`Reason` is the same in every port of the project, and its `Index` counts octets from the start of
the text given. A text that breaks two rules is refused for the first that the contract's order
meets.

| `Reason` | Where | What is wrong |
|---|---|---|
| `DIGIT` | all | a character that is no digit where one belongs; of a count of seconds, the one reason, a digit after a leading `0` and a digit past `MaxDigits` among them |
| `SEPARATOR` | date, time, date-time | not the `-`, `:` or `T` that belongs there (`T` and `t` both) |
| `OFFSET` | time, date-time | neither a fraction nor an offset where one belongs |
| `END` | all | the text ends where the form goes on |
| `TRAILING` | all | a character after the form is complete |
| `MONTH`, `DAY`, `HOUR`, `MINUTE`, `SECOND` | date, time, date-time | the field is outside its range, the day by the month and the year |
| `LEAP_SECOND` | time, date-time | a second of 60 |
| `OFFSET_HOUR`, `OFFSET_MINUTE` | time, date-time | an offset hour past 23 or minute past 59 |
| `DESIGNATOR` | duration, period | no designator where one belongs, or one that the format does not hold: `H` or `S` before the `T`, and `Y`, `D` or `W` after it |
| `COMPONENT` | duration, period | a component that the format holds in the other: a year or a month in a duration, a day, a week or a time part in a period |
| `ORDER` | duration, period | a designator out of order or repeated |
| `EMPTY` | duration, period | no component at all |

A text past a limit is refused as a `*LimitError`, which `errors.As` finds as well. Its `Limit` is
one of three, whose text is the suite's, its `Bound` is the limit's figure as an `int64`, and its
`Index` is a `*SyntaxError`'s:

| `Limit` | Where | What is past it | `Bound` |
|---|---|---|---|
| `LimitFractionLength`, `FRACTION_LENGTH` | time, date-time, duration | a fraction of ten digits or more | 9 digits |
| `LimitMagnitude`, `MAGNITUDE` | duration | more than 2^63 - 1 nanoseconds either side of zero | 2^63 - 1 |
| `LimitMonthsRange`, `MONTHS_RANGE` | period | months outside -2^31 to 2^31 - 1 | 2^31 - 1, or -2^31 of a negative period |

No option moves a limit: a caller who needs the value stores it another way, or reads it with
another reader. A `*ConstraintError` holds as `Bound` the figure of the option broken, where that
figure is a whole number: the `MinLength` or the `MaxLength` in code points, the `FractionDigits` of
a time, a date-time or a duration, and a count of seconds' `Min`, `ExclusiveMin`, `Max` or
`ExclusiveMax` as the caller gave it, or the default's, -62167219200 or 253402300799, where no bound
of that side is set. It is -1 for a bound held in the value's own type: a date's, a time's, a
date-time's, a duration's or a period's bounds and `MultipleOf`. Its `Count` is a length's alone,
and -1 for any other option. A `*SyntaxError`, a
`*ConstraintError` and a `*LimitError` are each a `ParserError`, an interface that these three alone
implement, so `errors.As` with a `ParserError` finds any refusal of a read of the six formats. A
`*TextError`, which a write gives, and a `*RangeError` are none of them, and a duration or a period
refused when it is written keeps its `MAGNITUDE`. A minor version may add a reason, or a kind of
refusal; a caller that matches every reason, or every kind, keeps a default arm.

The message of an error says what is wrong and where, and **quotes none of the text**. The error
holds no text and no value, so it is safe to log, and printing it with `%+v` or `%#v` shows none.
The library's error holds nothing but the reason or the option, and a caller who wants the value
reads the text with a format of no option on the value, and asks `Writable` of the format of the
options, or makes the error of its own (A refusal of the caller's). An empty text is `END` at 0, and
a duration or a period that is `P` alone is `EMPTY` at 1, as is a `PT` that no component follows.

`Valid` of a format answers whether a text is read, and allocates nothing, for a text refused as for
one read.

### A refusal of the caller's

A format's options hold a `ReadRefusal` and a `WriteRefusal`, interfaces whose methods make the
error a refused read or write returns. Where one is nil a refusal is the library's own error. A
typed nil pointer in one is no nil interface: it is the caller's value, and its methods are called
as Go calls those of a nil pointer, so that one that reads its receiver panics in the caller's
code. A
method is called only where a read or a write refuses, never by a quiet read or a check, and its
error is returned as it is; an error answered must not be nil, and a nil one panics, naming the
method. Each is handed the format that refused and why: a read's methods the very string the read
was given and the range read, and a read of octets a copy of the array up to the range's end, made
for the call alone; a write's methods text and never the value, the caller's own string or the text
the write would have appended. A write's `Length` is handed no text, and its `Unwritable` nothing of
the value.

| Method | Of | Handed, after the text and the format | The library's own error |
|---|---|---|---|
| `Syntax` | every format | the reason and the index | `*SyntaxError` |
| `Limit` | a time, a date-time, a duration, a period | the limit, its figure and the index | `*LimitError` |
| `Length` | a duration, a period, a count | the constraint, the count in code points and the bound | `*ConstraintError` with the bound |
| `MaxDigits` | a count | the figure of `MaxDigits` and the index of the first digit past it | `*SyntaxError` of `DIGIT` |
| `FractionDigits` | a time, a date-time, a duration | the figure of `FractionDigits` | `*ConstraintError` with the bound |
| `Bound` | every format | the constraint and the bound, of the value's type, a `MultipleOf` among them | `*ConstraintError`: of a count, with the bound; of the others, bound -1 |
| `Unwritable`, of a write | a date, a date-time, a duration, a count | the `TextReason` | `*TextError` |

A time and a period have no `Unwritable`, since every `OffsetTime` and every `Period` has a text.
A count has no `Limit`: a count past every bound is refused for its bound.

```go
// A caller's refusal is handed the text and makes the error of its own, which may quote it.
format, err := datetime.NewPeriodFormat(datetime.PeriodOptions{ReadRefusal: logged{}})
if err != nil {
	panic(err)
}
_, err = format.ParseRange("every=P1D;", 6, 9)
fmt.Println(err)
// Output:
// field "P1D": COMPONENT at 2
```


### Options, the length of a text and bounds

A format holds a read and a write to options: `NewDateFormat`, `NewTimeFormat`,
`NewDateTimeFormat`, `NewDurationFormat` and `NewPeriodFormat` make one, or refuse options that
admit nothing, with a `nil` format beside the error. An option is a pointer, and unset where it is
`nil`: a `0` is a number that a caller sets, and `new(int64(64))` writes one. A figure is an
`int64`. Each format answers the options in force by a method of each name, `MaxLength()` of the
default where it is unset, and `Min()` and its like with a `bool` of whether it is set.

| Option | Formats | Admits |
|---|---|---|
| `MinLength` | duration, period, count | a text of at least this many code points, 0 or more |
| `MaxLength` | duration, period, count | a text of at most this many code points, 1 to 512, 64 where unset |
| `AllowLeadingZeros` | count | a count led by zeros, `007` and `-00`; off, the digit after a leading `0` is refused for `DIGIT` |
| `MaxDigits` | count | a count of at most this many digits as written, 1 to 512; a digit past it is refused for `DIGIT` |
| `ZReading` | time, date-time | what `Z` means and how an offset of 0 is written: `ZReadingRFC9557`, the default, or `ZReadingRFC3339`; it refuses nothing |
| `FractionDigits` | time, date-time, duration | a fraction of at most this many digits, 0 to 9; trailing zeros do not count |
| `Min`, `ExclusiveMin`, `Max`, `ExclusiveMax` | all six | the value at or past a bound, or strictly past it; one of each side at most, and the lower bound not after the upper, and below it where either is exclusive; a count's, -999999999999999 to 999999999999999, and the years 0000 to 9999 of a side left unset, held to the other side as a bound set is |
| `MultipleOf` | duration, period | a magnitude that is a whole multiple of this, which is above 0 |

The order of a refusal is `FractionDigits`, `Min`, `ExclusiveMin`, `Max`, `ExclusiveMax`,
`MultipleOf`, after the length. A time is bounded by its time of day at UTC, modulo a day, and a
date-time by its instant, so that `10:00:00Z` and `11:00:00+01:00` are one bound. A date-time bound
is a `time.Time`; its monotonic clock reading, which a bound made by `time.Now` holds, is ignored.

A refusal by an option is a `*ConstraintError` whose `Constraint` is that option's name, by
default, and the write of the value refuses it for the same option.

```go
earliest, _ := datetime.NewDate(2026, 1, 1)
format, err := datetime.NewDateFormat(datetime.DateOptions{Min: &earliest})
if err != nil {
	panic(err)
}
_, err = format.Parse("2025-12-31")
fmt.Println(err)
d, err := format.Parse("2026-01-01")
fmt.Println(d, err)
// A value is written where it is read, and a value outside the bounds is refused alike.
before, _ := datetime.NewDate(2025, 12, 31)
fmt.Println(format.Writable(d), format.Writable(before))
// Output:
// datetime: the value is before Min
// 2026-01-01 <nil>
// true false
```

```go
// The default length is 64 code points. A caller raises it, up to 512, with one option.
text := "PT" + strings.Repeat("0", 100) + "5S"
_, err := datetime.StandardDuration.Parse(text)
fmt.Println(err)

wide, err := datetime.NewDurationFormat(datetime.DurationOptions{MaxLength: new(int64(512))})
if err != nil {
	panic(err)
}
d, err := wide.Parse(text)
fmt.Println(d, err)
// Output:
// datetime: the text is longer than MaxLength, 64 code points
// 5s <nil>
```

### The length of a text

| | Default | Upper bound |
|---|---|---|
| A duration, a period or a count of seconds | 64 code points | 512 code points |
| A date, a time, a date-time | none: the form is judged to its end | none |

A length is of the code points of the text as it is written: a character counts one however many
octets it takes, and so does each maximal subpart of octets that are no UTF-8. The count is
ltr8-unicode-units'. The standards bound none of these: the limits are the library's, by the rule
that the default covers the usual 80%, the next 18% takes a developer's explicit choice, and the
last 2% is work for a parser of one's own. A duration that is read has a text of at most 27 code
points when it is written, so a longer one is led by zeros. A caller raises the default to the upper
bound, 512 code points, with `MaxLength`, as the first example above does. **No text past the bound
is read, and none past the default without that choice.** The length is judged before any octet is
read where the text's length in bytes settles it, a text of more than four times the maximum in
bytes or of fewer bytes than the least, and read only as far as the count needs between: a text that
is too long is refused for its length with a `*ConstraintError`, whatever else is wrong with it.
The error's `Count` is the text's length in code points beside its `Bound`, of the text read or of
the text a write would have written, and -1 for any option that is no length: a read that makes
the error counts the text whole, and `Valid`, the quiet reads and the checks count no more than the
judgement needs.

**A write is held to the length as a read is**: a format writes a duration, a period or a count only
where its text is within `MinLength` and `MaxLength`, and no value has a text past the default.
`Period.String` writes what a value holds, and nothing about its length. A date, a time and a
date-time are read by their form and their form alone, and need no length, since a date is read to
its eleventh octet at the most. A time or a date-time reads to the end of its fraction, however long
(see Cost).

```go
// A fraction of three digits at the most, to the millisecond.
millis, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{FractionDigits: new(int64(3))})
if err != nil {
	panic(err)
}
fmt.Println(millis.Valid("2026-05-17T10:00:00.123Z"), millis.Valid("2026-05-17T10:00:00.1234Z"))
// Output:
// true false
```

### JSON and text

`Date`, `OffsetTime` and `Period` are an `encoding.TextMarshaler`, and each pointer an
`encoding.TextUnmarshaler`, so `encoding/json` writes one as a string and reads one from a string,
as a field, an element of a slice and a value of a map. A `Date` is also the key of a map.

- `MarshalText` gives the value's own text, as 1.0.0 did: it takes no format and no option and is
  held to no length, and it answers what 1.0.0 answered. A `Date` with a year outside 0000 to 9999
  has none, and is refused with a `*TextError`, as at 1.0.0, so a field that may hold one is a
  pointer or a `string`. `String` gives the same text, and a year outside them as `Date.String`
  says.
- `UnmarshalText` reads exactly as `StandardDate`, `StandardTime` and `StandardPeriod` do, as at
  1.0.0, under the default length, and answers what 1.0.0 answered. A text of more than 256 octets,
  the default's four times, is judged unread, and one of 65 to 256 counted as far as the judgement
  needs; a text refused for its length is then counted whole for the error's `Count`, so 1 MiB costs
  as its row in Cost says. It copies none of the octets and keeps nothing of them. A refusal is the
  same `*SyntaxError` or `*ConstraintError`, and leaves the receiver as it was. A caller who wants
  no count of a long text asks `TryParseBytes` or `ValidBytes` of the standard format first. No
  period that `MarshalText` writes is longer than 14 octets (`-P178956970Y8M`), so `UnmarshalText`
  reads every one back. A text of more than 64 code points, which a format with a raised `MaxLength`
  reads, is one of leading zeros, and a field that may hold one is a `string`.
- A JSON `null` is no text, and `encoding/json` leaves the field as it was without calling it.
- `encoding/json` turns a lone surrogate, and an octet that is no UTF-8, into U+FFFD before it
  gives the text over, and no text read holds that character, so the read refuses it.
- `encoding/json/v2`, from Go 1.27, answers otherwise in three places: `null` sets the field to the
  zero value; a lone surrogate or an octet that is no UTF-8 is refused by the package itself with a
  `*jsontext.SyntacticError`; and a refusal of the read comes inside a `*json.SemanticError`, so it
  is found with `errors.As` and not with a type assertion.

A `time.Time` and a `time.Duration` have the host's JSON, which is not this library's. A
`time.Time` is written and read by `Format` and `time.Parse`'s RFC 3339, which read what this
library refuses and refuse what it reads (What the standard library reads). **A `time.Duration` is
an integer of nanoseconds in `encoding/json` and has no JSON at all in `encoding/json/v2`**, which
refuses it both ways with "no default representation". A field that holds a duration as text
is a `string`, and a caller reads it with `StandardDuration.Parse`.

```go
type record struct {
	Born   datetime.Date   `json:"born"`
	Every  datetime.Period `json:"every"`
	Waking time.Time       `json:"waking"`
}
born, _ := datetime.NewDate(1990, 12, 31)
out, err := json.Marshal(record{Born: born, Every: datetime.NewPeriod(3),
	Waking: time.Date(2026, 5, 17, 6, 30, 0, 0, time.UTC)})
fmt.Println(string(out), err)

var back record
err = json.Unmarshal([]byte(`{"born":"2026-02-30"}`), &back)
fmt.Println(err)
// Output:
// {"born":"1990-12-31","every":"P3M","waking":"2026-05-17T06:30:00Z"} <nil>
// datetime: not a date: a day that the month does not have, at byte 8
```

### What the standard library reads

The standard library reads and writes some of these forms, and the library never hands a text to it.
Each claim is run by `host_test.go`, at Go 1.27.5, over the distinct texts of the hub's cases that
hold `input` and state no option: the 134 date-times read and the 405 refused, the 259 dates and the
423 refused, and the 84 durations and the 528 refused.

- `time.Parse(time.RFC3339Nano, text)` takes **9 of the 405 date-times that are refused**: a
  fraction of ten digits or more, a comma for the point, and an hour of one digit. It refuses **5
  of the 134 that are read**, which RFC 3339's note admits: a `t` or a `z`. A leap second it
  refuses, as this library does. It gives `time.Local` for an offset that is the machine's own,
  which this library never does. `time.Parse(time.DateOnly, text)` reads the 259 dates and refuses
  the 423.
- `time.Time.Format(time.RFC3339Nano)` writes `+00:00` as `Z`, in 3 of the 134 date-times read,
  writes a year outside 0000 to 9999, and writes an offset with seconds, which
  `StandardDateTime.Append` refuses.
- `time.ParseDuration` reads `1h30m`, `1.5s` and `5ns` and none of the 84 durations that this
  library reads. It takes 1 of the 528 refused texts, `1h30m`, which the suite holds on purpose.
  `time.Duration.String` writes `1h30m0s`.
- `==` of two `time.Time` compares the pointer of the location, so two reads of one text of an
  offset of `+05:45` are not equal, and two of `+01:00` are. `Equal` compares the instant. Use it.
- `database/sql`'s `Rows.Scan` takes a text into a `time.Duration` as a decimal number of
  nanoseconds, with a sign and leading zeros, and refuses `PT1H` and `1h30m`; it takes no text into
  a `time.Time`. `Date`, `OffsetTime` and `Period` have no `Scan`, so a caller scans a
  `string` and gives it to a format's `Parse`.

## From 1.0.0

Against 1.0.0 the functions and the parsers are gone, and each is a call on a format:

| 1.0.0 | Now |
|---|---|
| `ParseDate(text)`, `ValidDate(text)` | `StandardDate.Parse(text)`, `StandardDate.Valid(text)` |
| `ParseOffsetTime`, `ValidOffsetTime` | `StandardTime.Parse`, `StandardTime.Valid` |
| `ParseDateTime`, `ValidDateTime` | `StandardDateTime.Parse`, `StandardDateTime.Valid` |
| `ParseDuration`, `ValidDuration` | `StandardDuration.Parse`, `StandardDuration.Valid` |
| `ParsePeriod`, `ValidPeriod` | `StandardPeriod.Parse`, `StandardPeriod.Valid` |
| `NewDateParser(o)` and its like, `DateParser` | `NewDateFormat(o)` and its like, `*DateFormat` |
| `NewOffsetTimeParser(o)`, `OffsetTimeParser` | `NewTimeFormat(o)`, `*TimeFormat`: a format is named for the hub's name of what it reads |
| `p.Parse(text)`, `p.Valid(text)` of a parser | `f.Parse(text)`, `f.Valid(text)` of a format |
| `p.Violation(v)` | `f.Writable(v)`, and the constraint of `f.Append(nil, v)`'s `*ConstraintError` |
| `d.Text()` of a `Date` | `StandardDate.Append(nil, d)` |
| `t.TextAs(z)` of an `OffsetTime` | `Append` of a format made with `ZReading: z` |
| `DateTimeText(t)` | `StandardDateTime.Append(nil, t)` |
| `DateTimeTextAs(t, z)` | `Append` of a format made with `ZReading: z` |
| `DurationText(d)` | `StandardDuration.Append(nil, d)` |
| `MinLength: new(8)` of an option | `MinLength: new(int64(8))` |

The parser beside an error of options was the zero one, which admits every value; the format beside
one is `nil`. `ConstraintError.Bound` is an `int64`, and holds the figure of `FractionDigits` and of
a count's bound beside a length's, where 1.0.0's held a length's alone. A duration's or a period's
write is held to the format's length. No answer of a read changed: every text is read or refused as
1.0.0 read or refused it, for the same reason at the same index. The count of seconds is new.
`CHANGELOG.md` lists each change.

## Cost

Measured on an Apple M3 Max with Go 1.27.5, by `go test -run '^$' -bench .`. A benchmark checks the
answer it times before its clock starts, the reason of a refusal among them, and times the call
alone. The three rows of a text counted whole are the best of 15 runs, of a machine shared with
other work.

| Call | Text | Time | Allocations |
|---|---|---:|---|
| `StandardDate.Parse` | `2026-05-17` | 14 ns | none |
| `StandardTime.Parse` | `10:30:15.123456789+05:30`, 24 octets | 29 ns | none |
| `StandardDateTime.Parse` | 30 octets, `Z` | 39 ns | none |
| `StandardDateTime.Parse` | 35 octets, `+01:00` | 46 ns | none |
| `StandardDateTime.Parse` | 35 octets, `+05:30`: a location of its own | 80 ns | 160 B, 3 times |
| `StandardDuration.Parse` | `P1DT2H3M4.123456789S` | 32 ns | none |
| `Parse` of a duration, a period | 64 code points, the most that the default reads | 81 ns | none |
| `Valid` of a duration, a period | 64 code points, refused at the last | 76 ns | none |
| `StandardDuration.Valid` | a text of 65 to 256 octets of ASCII, past the length: counted in code points | 40 ns | none |
| `StandardDuration.Valid` | the dearest of them: 63 characters of four octets and `xyz`, 255 octets | 396 ns | none |
| `Valid` of a duration format of `MaxLength` 512 | 511 characters of four octets and `xyz`, 2,047 octets | 3.1 µs | none |
| `StandardDuration.Valid` | a text of more than 256 octets, any to 1 MiB, refused unread | 6 ns | none |
| `StandardPeriod.Parse` | 1 MiB of ASCII, refused for its length and counted whole for the error's `Count` | 0.20 ms | 32 B, once |
| `StandardPeriod.Parse` | 1 MiB of characters of two to four octets, `é€😀`, refused and counted whole | 0.71 ms | 32 B, once |
| `StandardPeriod.Parse` | 1 MiB of ill-formed octets, `0xFF`, refused and counted whole: the dearest | 3.2 ms | 32 B, once |
| `StandardTime.Valid` | a fraction of 1 KiB, refused | 0.59 µs | none |
| `Valid` of a time, a date-time | a fraction of 1 MiB, refused: the dearest text found | 0.58 ms | none |
| `Date.String` | | 14 ns | 16 B, once |
| `StandardDateTime.Append` | 35 octets, into a buffer with room | 49 ns | none |
| `StandardDateTime.Append` | 35 octets, to nil | 60 ns | 48 B, once |
| `StandardDuration.Append` | `PT26H3M4.123456789S`, into a buffer with room | 31 ns | none |
| `StandardEpochSeconds.Parse` | `1779013800` | 22 ns | none |
| `StandardEpochSeconds.AppendSeconds` | `1779013800`, into a buffer with room | 22 ns | none |
| `time.Parse(time.RFC3339Nano)` | 35 octets | 96 ns | 160 B, 3 times |

A refused date reads 11 octets at the most, and a refused duration or period 64, or up to 256 where
its length is past the default and not yet more than four times it, by `Valid` and the quiet reads;
`Parse` counts a text refused for its length whole for the error's `Count`, from about 0.2 ns an
octet of ASCII to about 3 ns an octet of ill-formed octets, each maximal subpart of which counts
one; a caller who takes long texts from a stranger and wants no count asks `TryParse` or `Valid`.
**A time and a date-time have no length to judge first, and the dearest text of them is a long
fraction:** the form is judged to its end before the length of the fraction is, since a fault of the
form is earlier in the contract's order, so `10:00:00.` and a million nines and a `Z` is read to its
last digit, for a refusal that costs 0.6 ns an octet, 0.58 ms for 1 MiB, and allocates nothing. A
caller who takes a time or a date-time from a stranger bounds the text it gives, as a caller of
`encoding/json` does by the size of the body.

A `Date` is 16 octets on a platform whose `int` has 64 bits and 12 on one that has 32, an
`OffsetTime` 12 and a `Period` 4. No value holds a pointer.

## Requirements

Go 1.26 or later, and one dependency, `ltr8.io/unicode-units`, of the same family, which counts a
text in code points. The package uses nothing else outside the standard library.

## Building

```sh
./scripts/fetch-references.sh    # the conformance suite the tests read, from the hub
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
go test -race -run 'TestAFormatIsSharedByGoroutines' .
GOARCH=386 go test ./...         # where an int has 32 bits; it runs on x86 alone
```

## Issues and contributions

Every port of the project answers the same questions, and the ports agree on `MAJOR.MINOR`, and the
patch is each port's own: every port at one `MAJOR.MINOR` gives the same answers, but for the
[differences the hub lists](https://github.com/ltr8-io/ltr8-datetime/blob/main/docs/differences.md).

A problem with this library, or with the project, is reported at the hub's
[issues](https://github.com/ltr8-io/ltr8-datetime/issues), whichever port it concerns. Pull requests
are not accepted here: the ports must answer alike, so a change is made by the project across every
port at once, from an issue at the hub, which a pull request to one port cannot do. The hub's
[CONTRIBUTING.md](https://github.com/ltr8-io/ltr8-datetime/blob/main/CONTRIBUTING.md) gives the
policy in full.

## Origin

This port is written from the hub's documents,
[`docs/surface.md`](https://github.com/ltr8-io/ltr8-datetime/blob/main/docs/surface.md) and
[`docs/differences.md`](https://github.com/ltr8-io/ltr8-datetime/blob/main/docs/differences.md),
its [conformance suite](https://github.com/ltr8-io/ltr8-datetime/tree/main/conformance/cases), and
the texts of the standards it reads: RFC 3339 sections 4.3, 5.6 and 5.7 and its Appendix A, RFC
9557 section 2.2, and XML Schema 1.1 Part 2 sections 3.3.6, 3.4.26 and 3.4.27 and its Appendix E.2.

## Licence

Copyright (c) 2026, [Litterat Pty Ltd](https://litterat.io).

Apache License 2.0; see [LICENSE](LICENSE).
