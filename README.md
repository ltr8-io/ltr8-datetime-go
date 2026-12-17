# ltr8-datetime-go

`datetime` is a Go package that reads and writes a date, a time with its offset, a date-time, a
duration and a period, strictly, as [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339) and
[XML Schema 1.1 Part 2](https://www.w3.org/TR/xmlschema11-2/) have them. It tells a caller why and
where a text is refused, writes one text for a value, and holds a read of a duration or a period to
a length and a value to bounds.

Each form is credited to the standard that has it:

| Form | From | Value |
|---|---|---|
| date | RFC 3339 section 5.6, `full-date` | a `Date` of this package |
| time with an offset | RFC 3339 section 5.6, `full-time` | an `OffsetTime` of this package |
| date-time | RFC 3339 section 5.6, `date-time` | a `time.Time` |
| duration | XML Schema 1.1 Part 2 section 3.4.27, `dayTimeDuration`, and the week of RFC 3339 Appendix A | a `time.Duration` |
| period | XML Schema 1.1 Part 2 section 3.4.26, `yearMonthDuration` | a `Period` of this package |

The sign of a duration, its fraction and a component left out between two others (`PT1H1S`) are
XML Schema's, and RFC 3339 Appendix A has none of the three. The week, which stands alone (`P2W`),
is RFC 3339's, and XML Schema has none. What a trailing `Z` means is the reading of `Z`, an option
(A time with an offset; ltr8-io/ltr8-datetime#24).

It is the Go port of the ltr8-datetime project, one library in several languages, whose hub is
[ltr8-io/ltr8-datetime](https://github.com/ltr8-io/ltr8-datetime). This port's page is
https://ltr8.io/datetime/go/, and the documentation of the ltr8 libraries is published at
https://ltr8.io.

```
go get ltr8.io/datetime@v1.0.0
```

## What the library refuses that the standard admits

- **A leap second.** RFC 3339 section 5.7 admits a second of 60 at the end of a UTC day, and no
  `time.Time` holds one. `23:59:60Z` is refused as `LEAP_SECOND`, at the second. A second of 61 or
  more is refused as `SECOND`.
- **A fraction of ten digits or more.** RFC 3339's `time-secfrac` is one or more digits, and a
  nanosecond is nine. `10:00:00.1234567890Z` is refused as a `*LimitError` of `FRACTION_LENGTH`,
  even where the digit past the ninth is 0. A duration's fraction is held to nine digits as well.
- **A duration of more than 2^63 - 1 nanoseconds either side of zero**, since a `time.Duration`
  holds no more. `-9223372036854775808` nanoseconds is a `time.Duration` and has no text, which
  `DurationText` refuses.
- **A period of months outside -2^31 to 2^31 - 1**: a `Period` holds 32 bits.
- **A year or a month in a duration, and a day, a week or a time part in a period.** A duration
  holds no year or month, whose length is not exact, and a period holds no day. A week stands alone
  in a duration, as RFC 3339 Appendix A has it, and is refused beside another component.

## Use

The package's name is `datetime`, the last element of its import path:

```
import datetime "ltr8.io/datetime"
```

A read gives a value and an error, and beside an error the value is the zero one: the zero `Date`,
`OffsetTime` and `Period`, the zero `time.Time` and the duration 0. A text is a `string`, which
holds any octets, and an index counts octets. Every text read is ASCII, and the first character
beyond it is refused where it stands.

### A date

A `Date` is a calendar date of the proleptic Gregorian calendar: a year, which is an `int64` and
may be negative, a month 1 to 12 and a day. It holds no time zone, and none of its values changes.
The zero `Date` is `0000-01-01`, so that no `Date` is one that does not exist. `==` compares what
was written, and `Compare` is the order. `NewDate` makes one of fields and refuses fields that make
no date with a `*RangeError`; `DateOf` is the date of a `time.Time` in its own offset and refuses
nothing; `In` is the midnight that begins a date in a location.

```go
d, err := datetime.ParseDate("2026-05-17")
fmt.Println(d.Year(), d.Month(), d.Day(), err)

_, err = datetime.ParseDate("2026-02-30")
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
is held and has no text: `Text` refuses it with a `*TextError` of `YEAR`, and `String`, which is for
printing, writes the year with a sign (`-0001-01-01`, `+10000-01-01`). The text of a date read is
that of the text.

### A time with an offset

An `OffsetTime` is an hour, a minute, a second, a fraction of a second to the nanosecond and an
offset in whole minutes from -23:59 to +23:59, **held as it was written**: `10:00:00+19:00` is not
turned into `15:00:00Z`, and `10:00:00Z` and `11:00:00+01:00` are two values, as are `Z` and
`+00:00` by default. `UnknownOffset` says that the offset is the unknown offset, below. `Compare` is
the order of the time of day at UTC, modulo a day, and calls such pairs level. The zero value is
`00:00:00` at a known offset of 0, which is written `00:00:00+00:00`.

```go
t, err := datetime.ParseOffsetTime("10:30:15.25+05:30")
fmt.Println(t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.OffsetMinutes(), err)

// A leap second is refused, which RFC 3339 admits.
_, err = datetime.ParseOffsetTime("23:59:60Z")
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

The zero value of the option is the default, so a caller who sets nothing, and `ParseOffsetTime`
and `ParseDateTime`, read as RFC 9557 does. The option refuses no text and moves no bound: the
instant, every order and every bound are the same under both. **A `Z` read by this library is the
unknown offset** by default, and `Z` and `+00:00` are two values.

The writer takes the same option, since a value does not keep it. `String` of an `OffsetTime`,
`OffsetTime.MarshalText` and `DateTimeText` write under the default; `OffsetTime.TextAs` and
`DateTimeTextAs` take a `ZReading`. Under the default the unknown offset is written `Z` and a known
0 is `+00:00`; under `ZReadingRFC3339` a known 0 is written `Z` and the unknown offset `-00:00`. A
text read and written under one reading says what it said. Pass the parser's reading to the writer:
a text read under one reading and written under the other changes what it says.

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
t, err := datetime.ParseDateTime("1996-12-19T16:39:57-08:00")
_, offset := t.Zone()
fmt.Println(t.UTC().Format(time.RFC3339), offset, err)

// Z is the offset that is not known, as RFC 9557 reads it, and +00:00 is a known 0. The
// location tells them apart.
z, _ := datetime.ParseDateTime("2026-05-17T10:00:00Z")
plus, _ := datetime.ParseDateTime("2026-05-17T10:00:00+00:00")
fmt.Println(z.Location() == datetime.UnknownOffset(), plus.Location() == datetime.UnknownOffset(),
	z.Equal(plus))

// RFC 3339 as first published reads Z as a known 0, and a parser takes that reading.
p, _ := datetime.NewDateTimeParser(datetime.DateTimeOptions{ZReading: datetime.ZReadingRFC3339})
old, _ := p.Parse("2026-05-17T10:00:00Z")
fmt.Println(old.Location() == time.UTC)
// Output:
// 1996-12-20T00:39:57Z -28800 <nil>
// true false true
// true
```

`DateTimeText` writes a `time.Time`, and refuses what the form cannot write instead of writing it as
`Format` does: a year outside 0000 to 9999 in the time's own offset, an offset of 24 hours or more,
and an offset that has seconds, as Monrovia's of 1960 has. `DateTimeTextAs` writes under a reading
of `Z`.

```go
t := time.Date(2026, 5, 17, 10, 30, 0, 0, time.FixedZone("", 5*3600+1800))
text, err := datetime.DateTimeText(t)
fmt.Println(text, err)

// A year that the form cannot write is refused, and is not written as the host does.
_, err = datetime.DateTimeText(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC))
fmt.Println(err)
// Output:
// 2026-05-17T10:30:00+05:30 <nil>
// datetime: the year is outside 0000 to 9999, which the form cannot write
```

A zero offset is written as the reading of `Z` says:

```go
// A Z is the unknown offset, and writes as a Z. +00:00 is a known 0, and writes as +00:00.
z, _ := datetime.ParseDateTime("2026-05-17T10:00:00Z")
text, _ := datetime.DateTimeText(z)
fmt.Println(text)

// Under RFC 3339 as first published, the unknown offset is -00:00 and a known 0 is Z.
text, _ = datetime.DateTimeTextAs(z, datetime.ZReadingRFC3339)
fmt.Println(text)

// A caller's own time.Time in UTC names an offset, and is a known 0.
now := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
text, _ = datetime.DateTimeText(now)
fmt.Println(text)

// A bare instant, with no offset to name, is the unknown offset by the location.
text, _ = datetime.DateTimeText(now.In(datetime.UnknownOffset()))
fmt.Println(text)
// Output:
// 2026-05-17T10:00:00Z
// 2026-05-17T10:00:00-00:00
// 2026-05-17T10:00:00+00:00
// 2026-05-17T10:00:00Z
```

### A duration

A duration is a `time.Duration`: the text is a number of nanoseconds, with `D` as 24 hours and `W`
as 7 days, since no calendar is asked. `DurationText` writes hours, minutes and seconds and no day,
so that a consumer reads no day as a calendar day: 3 weeks are `PT504H`. Components that are zero
are left out, and zero is `PT0S`.

```go
d, err := datetime.ParseDuration("P1DT2H3M4.5S")
fmt.Println(d, err)

text, _ := datetime.DurationText(90 * time.Minute)
fmt.Println(text)

// The year and the month are not a number of nanoseconds, and a period holds them.
_, err = datetime.ParseDuration("P1Y")
fmt.Println(err)
// Output:
// 26h3m4.5s <nil>
// PT1H30M
// datetime: not a duration: a component that the format does not hold, at byte 2
```

### A period

A `Period` is a number of months, an `int32`: `P1Y6M` is 18. It has `Months`, `Compare`, `String`
and `NewPeriod`. A year is 12 months and no other length. The zero value is `P0M`.

```go
p, err := datetime.ParsePeriod("P1Y6M")
fmt.Println(p.Months(), p, err)
// Output:
// 18 P1Y6M <nil>
```

## What it refuses

A text that is no value gives a `*SyntaxError`, which `errors.As` and `errors.AsType` find. Its
`Reason` is the same in every port of the project, and its `Index` counts octets from the start of
the text given. A text that breaks two rules is refused for the first that the contract's order
meets.

| `Reason` | Where | What is wrong |
|---|---|---|
| `DIGIT` | all | a character that is no digit where one belongs |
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
another reader. A `*ConstraintError` holds the figure that a length was held to as `Bound`, the
`MinLength` or the `MaxLength` in code points, and -1 for any other option. A `*SyntaxError`, a
`*ConstraintError` and a `*LimitError` are each a `ParserError`, an interface that these three alone
implement, so `errors.As` with a `ParserError` finds any refusal of a read of the five formats. A
`*TextError`, which a write gives, and a `*RangeError` are none of them, and a duration or a period
refused when it is written keeps its `MAGNITUDE`. A minor version may add a reason, or a kind of
refusal; a caller that matches every reason, or every kind, keeps a default arm.

The message of an error says what is wrong and where, and **quotes none of the text**. The error
holds no text and no value, so it is safe to log, and printing it with `%+v` or `%#v` shows none.
The Java and TypeScript ports hand a caller the value of a refusal by an option; the Rust, as this
port, holds none, and this port's error holds nothing but the reason or the option, and a caller who
wants the value reads the text with no option on the value and asks `Violation` which option it
breaks. An empty text is `END` at 0, and a duration or a period that is `P` alone is `EMPTY` at 1,
as is a `PT` that no component follows.

`ValidDate`, `ValidOffsetTime`, `ValidDateTime`, `ValidDuration` and `ValidPeriod` answer whether a
text is read, and allocate nothing, for a text refused as for one read.

### Options, the length of a text and bounds

A parser holds a read to options: `NewDateParser`, `NewOffsetTimeParser`, `NewDateTimeParser`,
`NewDurationParser` and `NewPeriodParser` make one, or refuse options that admit nothing. An option
is a pointer, and unset where it is `nil`: a `0` is a number that a caller sets, and `new(64)`
writes one.

| Option | Formats | Admits |
|---|---|---|
| `MinLength` | duration, period | a text of at least this many code points, 0 or more |
| `MaxLength` | duration, period | a text of at most this many code points, 1 to 512, 64 where unset |
| `ZReading` | time, date-time | what `Z` means and how an offset of 0 is written: `ZReadingRFC9557`, the default, or `ZReadingRFC3339`; it refuses nothing |
| `FractionDigits` | time, date-time, duration | a fraction of at most this many digits, 0 to 9; trailing zeros do not count |
| `Min`, `ExclusiveMin`, `Max`, `ExclusiveMax` | all five | the value at or past a bound, or strictly past it; one of each side at most, and the lower bound not after the upper, and below it where either is exclusive |
| `MultipleOf` | duration, period | a magnitude that is a whole multiple of this, which is above 0 |

The order of a refusal is `FractionDigits`, `Min`, `ExclusiveMin`, `Max`, `ExclusiveMax`,
`MultipleOf`, after the length. A time is bounded by its time of day at UTC, modulo a day, and a
date-time by its instant, so that `10:00:00Z` and `11:00:00+01:00` are one bound. A date-time bound
is a `time.Time`; its monotonic clock reading, which a bound made by `time.Now` holds, is ignored.

**The parser beside an error of options is the zero parser**, which is also what the function of no
option uses: any value, and 64 code points for a duration or a period. A caller who ignores the
error has no option at all. A refusal by an option is a `*ConstraintError` whose `Constraint` is
that option's name, and the parser's `Violation` answers which option a value breaks.

```go
earliest, _ := datetime.NewDate(2026, 1, 1)
parser, err := datetime.NewDateParser(datetime.DateOptions{Min: &earliest})
if err != nil {
	panic(err)
}
_, err = parser.Parse("2025-12-31")
fmt.Println(err)
d, err := parser.Parse("2026-01-01")
fmt.Println(d, err)
// Output:
// datetime: the value is before Min
// 2026-01-01 <nil>
```

```go
// The default length is 64 code points. A caller raises it, up to 512, with one option.
text := "PT" + strings.Repeat("0", 100) + "5S"
_, err := datetime.ParseDuration(text)
fmt.Println(err)

parser, err := datetime.NewDurationParser(datetime.DurationOptions{MaxLength: new(512)})
if err != nil {
	panic(err)
}
d, err := parser.Parse(text)
fmt.Println(d, err)
// Output:
// datetime: the text is longer than MaxLength, 64 code points
// 5s <nil>
```

### The length of a text

| | Default | Upper bound |
|---|---|---|
| A duration or a period | 64 code points | 512 code points |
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

**A writer is not limited.** `DurationText` and `Period.String` write what a value holds, and
nothing about their length. A date, a time and a date-time are read by their form and their form
alone, and need no length, since a date is read to its eleventh octet at the most. A time or a
date-time reads to the end of its fraction, however long (see Cost).

```go
// A fraction of three digits at the most, to the millisecond.
parser, err := datetime.NewDateTimeParser(datetime.DateTimeOptions{FractionDigits: new(3)})
if err != nil {
	panic(err)
}
fmt.Println(parser.Valid("2026-05-17T10:00:00.123Z"), parser.Valid("2026-05-17T10:00:00.1234Z"))
// Output:
// true false
```

### JSON and text

`Date`, `OffsetTime` and `Period` are an `encoding.TextMarshaler`, and each pointer an
`encoding.TextUnmarshaler`, so `encoding/json` writes one as a string and reads one from a string,
as a field, an element of a slice and a value of a map. A `Date` is also the key of a map.

- `MarshalText` gives the text. A `Date` with a year outside 0000 to 9999 has none, and is refused
  with a `*TextError`, so a field that may hold one is a pointer or a `string`.
- `UnmarshalText` reads exactly as `ParseDate`, `ParseOffsetTime` and `ParsePeriod` do, under the
  default length. It refuses a text of more than 256 octets, the default's four times, without a
  read of it, counts one of 65 to 256, copies none and keeps nothing of the octets. A refusal is the
  same `*SyntaxError` or `*ConstraintError`, and leaves the receiver as it was. No period that
  `MarshalText` writes is longer than 14 octets (`-P178956970Y8M`), so `UnmarshalText` reads every
  one back. A text of more than 64 code points, which a parser with a raised `MaxLength` reads, is
  one of leading zeros, and a field that may hold one is a `string`.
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
is a `string`, and a caller reads it with `ParseDuration`.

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
  writes a year outside 0000 to 9999, and writes an offset with seconds, which `DateTimeText`
  refuses.
- `time.ParseDuration` reads `1h30m`, `1.5s` and `5ns` and none of the 84 durations that this
  library reads. It takes 1 of the 528 refused texts, `1h30m`, which the suite holds on purpose.
  `time.Duration.String` writes `1h30m0s`.
- `==` of two `time.Time` compares the pointer of the location, so two reads of one text of an
  offset of `+05:45` are not equal, and two of `+01:00` are. `Equal` compares the instant. Use it.
- `database/sql`'s `Rows.Scan` takes a text into a `time.Duration` as a decimal number of
  nanoseconds, with a sign and leading zeros, and refuses `PT1H` and `1h30m`; it takes no text into
  a `time.Time`. `Date`, `OffsetTime` and `Period` have no `Scan`, so a caller scans a
  `string` and gives it to a `Parse`.

## Cost

Measured on an Apple M3 Max with Go 1.27.5, by `go test -run '^$' -bench .`. A benchmark checks the
answer it times before its clock starts, the reason of a refusal among them, and times the call
alone.

| Call | Text | Time | Allocations |
|---|---|---:|---|
| `ParseDate` | `2026-05-17` | 12 ns | none |
| `ParseOffsetTime` | `10:30:15.123456789+05:30`, 24 octets | 25 ns | none |
| `ParseDateTime` | 30 octets, `Z` | 36 ns | none |
| `ParseDateTime` | 35 octets, `+01:00` | 42 ns | none |
| `ParseDateTime` | 35 octets, `+05:30`: a location of its own | 77 ns | 160 B, 3 times |
| `ParseDuration` | `P1DT2H3M4.123456789S` | 29 ns | none |
| `ParseDuration`, `ParsePeriod` | 64 code points, the most that the default reads | 81 ns | none |
| `ValidDuration`, `ValidPeriod` | 64 code points, refused at the last | 74 ns | none |
| `ValidDuration` | a text of 65 to 256 octets of ASCII, past the length: counted in code points | 39 ns | none |
| `ValidDuration` | the dearest of them: 63 characters of four octets and `xyz`, 255 octets | 394 ns | none |
| `ValidDuration` | the same at `MaxLength` 512: 511 characters of four octets and `xyz`, 2,047 octets | 3.1 µs | none |
| `ValidDuration` | a text of more than 256 octets, any to 1 MiB, refused unread | 5 ns | none |
| `ValidOffsetTime` | a fraction of 1 KiB, refused | 0.59 us | none |
| `ValidOffsetTime`, `ValidDateTime` | a fraction of 1 MiB, refused: the dearest text found | 0.58 ms | none |
| `Date.String` | | 15 ns | 16 B, once |
| `DateTimeText` | | 40 ns | 48 B, once |
| `time.Parse(time.RFC3339Nano)` | 35 octets | 100 ns | 160 B, 3 times |

A refused date reads 11 octets at the most, and a refused duration or period 64, or up to 256 where
its length is past the default and not yet more than four times it. **A time and a
date-time have no length to judge first, and the dearest text of them is a long fraction:** the form
is judged to its end before the length of the fraction is, since a fault of the form is earlier in
the contract's order, so `10:00:00.` and a million nines and a `Z` is read to its last digit, for a
refusal that costs 0.6 ns an octet, 0.58 ms for 1 MiB, and allocates nothing. A caller who takes a
time or a date-time from a stranger bounds the text it gives, as a caller of `encoding/json` does by
the size of the body.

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

## Licence

Copyright (c) 2026, [Litterat Pty Ltd](https://litterat.io).

Apache License 2.0; see [LICENSE](LICENSE).
