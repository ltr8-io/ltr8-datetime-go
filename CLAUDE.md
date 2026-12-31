# ltr8-datetime-go - dates, times and durations

A Go package, `datetime`, that reads RFC 3339's full-date, full-time and date-time, XML Schema 1.1
Part 2's dayTimeDuration and yearMonthDuration, and a count of seconds from the epoch, strictly, and
writes one text for each, by a format of each form, which holds a read and a write of a duration, a
period or a count to a length and every value to bounds.

`calendar.go` is the civil calendar in 64 bits. `scan.go` judges a text by the contract's order and
answers a reason and an index, and allocates nothing. `date.go`, `offsettime.go`, `period.go`
and `datetime.go` hold the values, `write.go` the texts, `options.go` what the formats share,
`dateformat.go`, `timeformat.go`, `datetimeformat.go`, `durationformat.go`,
`periodformat.go` and `epochsecondsformat.go` each format's options, refusals and writes, the last
its scan too, and `errors.go` the library's own
refusals. `reads.go` is the fifteen reads of each format and its value functions, written by a
script that is not kept here: a read of one format is the read of another but for its names, and
an edit of one is made to each. It has one dependency, ltr8-unicode-units,
which counts a length in code points: a text is a `string`, and the package never hands a read to
the host's `time.Parse`, `time.ParseDuration` or `Format` (`README.md`, What the standard library
reads).

`README.md` is the account a consumer reads.

This repository is the Go port of the ltr8-datetime project, one library in several languages,
managed from its hub, `../ltr8-datetime`
([ltr8-io/ltr8-datetime](https://github.com/ltr8-io/ltr8-datetime)). The hub holds what every port
shares:

- the issues, for every port: this repository takes none and keeps no list of outstanding work;
- `conformance/` - the suite that says the ports agree;
- `docs/surface.md` - each question's name in each language;
- `docs/differences.md` - the differences that are deliberate;
- `docs/releasing.md` - the rules every release keeps.

Five rules are the project's:

- **No port is the reference.** Where two ports differ is settled by RFC 3339 and XML Schema 1.1
  Part 2, and never by what another port answers. What the hub does not answer is asked there.
- **The value's type is the host's, where it has one.** A date-time is a `time.Time` and a duration
  a `time.Duration`. A date, a time with its offset and a period have no type in the standard
  library that holds them, so the package defines `Date`, `OffsetTime` and `Period`.
- **A read refuses with a typed error** that carries a stable reason and an index, or the option
  broken. They are the contract between ports; the message is this port's own.
- **A change starts from an issue at the hub**, which a commit and a pull request name as
  `Refs ltr8-io/ltr8-datetime#N` and never close: an issue that names ports is closed at the hub,
  when its fix is released in every port it names. No issue is opened here, and no pull request is
  taken from outside the project (`CONTRIBUTING.md`): a change is made in every port at once.
- **The `MAJOR.MINOR` is the project's**, the same in every port, and the patch is this port's own.
  No file of the build holds this module's version: a Go module's version is its tag, and the
  owner agrees one first.

## Build

**This list is the CI job, in order** (`.github/workflows/ci.yml`).

```bash
./scripts/fetch-references.sh      # the hub's suite and its tools, at the pinned commit
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go test ./...
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
go test -race -run 'TestAFormatIsSharedByGoroutines' .    # one format, many goroutines
GOARCH=386 go test ./...           # where an int has 32 bits; it runs on x86 alone
```

CI runs the job on Go 1.26.0, the oldest `go.mod` admits, named `Go 1.26`, and on the newest 1.27,
named `Go 1.27`. `GOTOOLCHAIN=go1.26.0 go test ./...` runs another Go than the one installed.
`GOARCH=386 go test` does not run on darwin: there, `GOOS=linux GOARCH=386 go vet .` and
`go test -c` check that the tests compile, and the run is CI's.
`go test -run '^$' -bench .` times a read of each shape, and the dearest text found, a fraction of a
million digits. A row checks the answer of what it times before the clock, so that no row times
another answer. The call alone is in the clock.

The suite is pinned by its commit in `scripts/fetch-references.sh`, which writes it to the
checkout's `PIN`, and moving it is a change like any other. **A suite that is not fetched fails the
tests**, and is never skipped. The reader's plants run the hub's own tool on `python3`, or on the
Python that `LTR8_HUB_TOOLS_PYTHON` names, of 3.13 or later; a tool that fails fails the test.
`LTR8_HUB_DATETIME` names another checkout of the hub, so that this port is tested on a change to
the suite before the pin moves. A text that the fuzzing finds at fault is written to
`testdata/fuzz/`, and is committed with the fix.

## A change

All work goes through a pull request: a branch off `main`, a pull request against `main`, and
nothing committed to `main` directly. A commit to a branch waits for nothing. A pull request of
code is assessed by an agent that did not write it. The manager merges it.

Before a pull request, run these and report the results:

1. **The CI job, every step and in its order** (Build), on both versions of Go. Count the cases the
   suite's reader ran, and those it skipped.
2. **A rule that an invariant names is broken, and its test is seen to fail.** A fix's test fails
   without the fix. A break that no test catches is looked at twice: the compiler takes out a loop
   whose result is not used. Breaks are planted in a copy, in a directory named for this port.
3. **Comments in every edited file say why, never what** (Conventions).
4. **`README.md`, `CHANGELOG.md` and the invariants below say what the library now does.** A figure
   of the README is measured again after the last change to the code.
5. **A change to the surface is a change to the hub's `docs/surface.md` too**, and a difference
   from the other ports is an entry of its `docs/differences.md`.

A commit ends with `Refs ltr8-io/ltr8-datetime#N`, where the hub has an issue, then the co-author
line. CI is matched to the head commit: `gh run list --commit "$(git rev-parse HEAD)"`.

## Releasing

A release waits for the owner's word. **A tag `vX.Y.Z` is the release**: there is no registry to
hold it for a review, and Go's module proxy keeps for good the first copy it is asked for. So no tag
is made here before that word. A Go port is tagged with a minor or major version only when every
port of the project is ready, and with a patch when it is ready itself.

1. A pull request gives `CHANGELOG.md`'s `## Unreleased` section its version and day, and takes from
   the README that nothing is released, with the `go get ltr8.io/datetime@v<version>` line in its
   place. No file of the build changes. What is wrong in it cannot be mended after the tag, the day
   among it.
2. That pull request is merged, and CI is green for its merge commit on `main`, matched by SHA
   (`gh run list --commit <sha>`).
3. On the owner's word, that commit is tagged `v<version>`, and pushing the tag is the owner's own
   act. A tag is never moved or used again: the proxy and `sum.golang.org` keep what they are given.
4. After the tag, the proxy is asked once, which lists the version and brings it to pkg.go.dev:
   `GOPROXY=proxy.golang.org go list -m ltr8.io/datetime@v<version>`.

`docs/port-setup.md` of ltr8-io-standards, under Go, Release, lists the rest: why there is no
`release.yml`, and how a bad version is retracted.

## Conventions

- Go 1.26.0 and one dependency, ltr8-unicode-units, of the family, for the tests too. No `unsafe`
  but in `guard_test.go` and the shared reader of `hubsuite/`, which knows a string by its memory,
  and no `reflect` outside the tests.
- **A comment says why, never what.** Present tense, current contract: no dates, no "used to", no
  "no longer". An edit deletes the comments it makes untrue. A doc comment of the public surface is
  the one place a comment says what.
- A behaviour is pinned by a test that asserts results exactly, and a message is compared whole.
- No test reads a clock: a rule that a read looks no further than a place is held by a text that
  faults where it is read. A time is measured by a benchmark, with the call alone in the clock.
- No literal control, BOM, NEL, LS or PS character in source or tests: an escape.
- Prose wraps at 100 columns, tables and URLs apart. `gofmt` wraps no line, so the length of a
  comment is held by `TestLinesAreWithin100Columns`.
- The least is public (`TestThePublicSurface`): a function can be added after 1.0.0 and not
  removed.
- Every sum on an instant, an offset, a duration or a period is done where it cannot wrap, at both
  ends and on 32 bits: the calendar is `int64`, `time.Time.Year` is never asked, and a duration's
  magnitude is a saturating `uint64`.

## Invariants

Each is easy to break silently; the test that holds it is named.

- **Every case of the hub's suite runs and passes**, but the 27 of a lone surrogate, the 5 values of
  a duration past 2^63 - 1 nanoseconds and the 3 of a period past 32 bits of months, which the types
  cannot hold (`TestTheSuitePasses`). The port declares that it lacks `lone_surrogates`, `MAGNITUDE`
  and `MONTHS_RANGE`; the one value that a `time.Duration` holds past the range, -2^63, is asked by
  `TestDurationText`, and the texts that read past either range are cases that run. The suite is
  asked by the reader of case format version 3 in `hubsuite/`, of package `hubsuite_test`, of tests
  alone. Its `adapter_test.go` is the one file of it that names this library: it states the library
  as the reader asks it, and the figures of the run at the pin, each entry point's questions
  exactly. Every other file of `hubsuite/` is the same in every Go port of the family, and names no
  library (`TestTheSharedFilesNameNoLibrary`). Each case is asked of every read in each of its
  forms, a string, a range of one among octets of no UTF-8 and among characters the format reads,
  and octets whole, among others, with room past them and cut at their end; of the format of its
  options, of the standard one where it has none, and of one made with the reader's caller
  refusals; of `AppendString`; and an accepted value of every write, into a destination with room
  and into a full one. The line states every figure (`TestTheLineStatesEveryFigure`). The figures
  are those a count of the case files makes (`TestTheFiguresAreCountedFromTheCases`), and a run is
  held to them exactly (`TestTheFiguresOfTheAdapterAreHeld`). The suite is at its pin, and a
  checkout at another commit or of none is a fault, never a skip; a git checkout is held by its
  HEAD and its status (`TestACheckoutAtAnotherCommitOrNoneIsAFault`,
  `TestAGitCheckoutIsHeldByItsCommitAndItsStatus`, `TestTheEnvironmentNamesACheckoutHeldToThePin`,
  `TestTheScriptFetchesThePin`, `TestNoTestIsSkipped`). The shared `TestMain` refuses a `-run` or
  a `-skip` that leaves out `TestTheSuitePasses`, and `-short`, so that one test is run beside it,
  as `go test -run 'TestTheSuitePasses|TestName' ./hubsuite/`
  (`TestASelectionThatLeavesOutTheSuiteIsRefused`). An allowed difference is judged both ways
  (`TestAnAllowedDifferenceIsJudgedBothWays`).
- **The reader fails what is wrong.** Each plant of the hub's own tool, of an answer, of a layout
  and of a write, fails it by the hold its note names (`TestEachPlantOfTheHubFailsByItsHold`), and
  so does each table of the README it reads, planted (`TestEachTableOfTheReadmeIsHeldBothWays`).
  Each entry point planted wrong, or left out, fails its case, and so does the library's refusal in
  place of the reader's caller refusal (`TestEachEntryPlantedWrongFails`,
  `TestEachEntryLeftOutFails`, `TestALibraryRefusalInPlaceOfACallersFails`). The reader's own tests
  ask a made-up library of `hubsuite/madeup_test.go` through a made-up hub, and plant a fault of
  each hold in it: an answer, a refusal held whole, nothing of the input in a refusal of a read or a
  write, a caller's refusal handed what the shape names, a spelling out of bounds and its read back,
  ranges and octets as Go has them, checks that agree, and a difference
  (`TestTheMadeUpSuitePasses`, `TestEachFaultOfTheLibraryFailsByItsHold`,
  `TestEveryPlantIsOfTheLibrary`, `TestAWritersReasonGivenAsALimitIsHeldByName`,
  `TestTheEntriesOfTheMadeUpLibraryAreHeld`, `TestTheMadeUpFiguresAreCountedFromTheCases`,
  `TestEachTableOfTheMadeUpReadmeIsHeldBothWays`, `TestTheListingIsHeldToTheReadmeBothWays`,
  `TestAMadeUpCheckoutAtAnotherCommitIsAFault`, `TestAMadeUpDifferenceIsHeldBothWays`,
  `TestEachExportIsAskedOrSetAside`, `TestWhatIsNotHeldIsListed`,
  `TestARefusalOfAnotherPackageIsAFault`, `TestTheSurroundingsOfARangeAreHeld`,
  `TestAQuestionTheShapeDoesNotAskIsAFault`, `TestEachArgumentTheShapeNamesIsHanded`,
  `TestAWriteThatIsAFunctionIsNamedForIt`, `TestARefusalThatWrapsIsHeldToWhatTheAdapterStates`,
  `TestACaseSkippedByTwoDeclarationsIsCountedOnce`,
  `TestAnAnswerPlantedOnASkippedCaseIsPlantedAgain`, `TestTheFormsOfAReadAreHeld`,
  `TestABoundHandedIsHeldThoughTheAdapterReadsItNot`, `TestTheFigureOfAnOptionIsHeld`,
  `TestContinuesAreHeldToCharactersTheFormatReads`, `TestAWriteWithNoSpellingIsListed`,
  `TestAFigureOfNoNameAskedIsAFault`, `TestOctetsAreCountedByMaximalSubparts`,
  `TestThePartsHiddenAreHeldOfAReadThatIsAFunction`, `TestAStringOfBase16IsReadAsOctets`,
  `TestAWriteThatIsAFunctionAnswersAText`, `TestTheProseOfTheLengthsIsHeldOfMaxLengthAlone`,
  `TestTheCountedFiguresHoldEachName`, `TestEachPartOfARefusalAndAValueIsHeld`,
  `TestALengthRowWithAnOptionHoldsTheCasesThatSetIt`,
  `TestALimitOfTwoEndsHoldsATextToTheEndItBreaks`, `TestTwoMapsOfJSONAreTheSameOnlyByEveryKey`,
  `TestALengthOfNeitherEndIsBrokenByAnyOtherCount`,
  `TestThePartnerOfACaseIsOfItsFormatOptionsAndBound`, `TestTheRefusalACaseAsksIsOfItsKind`,
  `TestTheSmallRulesOfAPortsRefusal`, `TestTheWordsOfARefusalAreHeldInEachForm`,
  `TestATextIsAlteredOnlyPastTheIndex`, `TestACapabilityIsKnownByEachThatNamesIt`,
  `TestTheFigureOfABoundIsOfItsOptionAndItsRow`,
  `TestARefusalInsideAnotherIsOfTheLibraryToADepth`, `TestTheToolsNoteOfNoPlantIsNoPlant`,
  `TestAWriteDeclinesOnlyForTheCauseStated`,
  `TestAWriteThatIsAFunctionTakesTheFormatOnlyWhereItsFirstParameterDoes`,
  `TestTheNotesAreOneLineOfEachKind`, `TestAConstraintInForceByARuleIsStated`,
  `TestAMemberOfATypeOfSeveralFormatsIsStatedOnce`, `TestACaseAskedInNoRangeIsListed`,
  `TestAnAnswerIsComparedByItsType`, `TestOneTypeMayBeTheRefusalOfSeveralKinds`,
  `TestAFigureOfSeveralValuesIsHeldByEach`, `TestAFigureOfTheReadmeIsReadWithItsUnit`,
  `TestTheDigitBoundOfAWriteIsHeld`, `TestARunIsJudgedByMovingItAndByTheWordsOfOtherCases`,
  `TestARunOfTheTextAWriteWouldWriteIsListed`, `TestARunOfAnOctetsCaseIsMovedInTheOctets`,
  `TestAFormatOfNoHiddenPartsIsListed`, `TestAReadWhoseReceiverTakesNoCallerIsStated`,
  `TestAFormIsNamedByItsFunction`, `TestAVariadicFunctionIsCalled`,
  `TestARefusalOfOptionsAtAStepIsStated`, `TestAWritersReasonGivenAsASyntaxRefusalIsStated`,
  `TestTheCaseOfAPlantThatNamesAFaultMayFail`, `TestACopyKeepsTheModeOfEachFile`,
  `TestEachWritePlantOfTheHubFailsTheMadeUpReaderByItsHold`, `TestARowOfNoIndexIsNoPlantOfAnIndex`,
  `TestAnEntryUnderNoOptionIsHeldToTheStandardFormat`,
  `TestAnAccessorOfFieldsIsCountedAndASetAsideNamesATest`). Each check of the suite's files and of
  its README, and each statement of the adapter, planted wrong in the made-up hub, is found
  (`TestEachFaultOfTheMadeUpSuiteIsFound`, `TestEachStatementOfTheMadeUpAdapterIsHeld`).
  `suite_test.go` reads the suite's texts for
  `host_test.go` and `independent_test.go`, and judges no case.
- **A text is read strictly, by this package**, by RFC 3339, XML Schema and the contract's order,
  and never by the host's reads. It is held to a second reading apart from the library: regular
  expressions of the ABNF and the lexical forms, and big integers for the values. Every date of
  ten thousand years with every month and day a text can hold, every time of a day with every
  offset, every text of up to six characters of the span alphabet, random texts, each valid text
  with each character replaced, every byte in each place, the suite's own texts, and `FuzzRead` ask
  both, and the number read is asserted (`TestEveryDate`, `TestEveryTime`, `TestEveryShortSpan`,
  `TestRandomTexts`, `TestTheSecondReadingAgreesWithTheSuite`, `FuzzRead`). A count is held to a
  second reading of its own, of big integers, over every text of five characters of its alphabet
  and random ones, under each reading of leading zeros and bounds on the digits; every count to the
  widest bound is written as strconv writes it and read back, a count past it is refused for its
  bound and never wraps, and its messages quote nothing (`TestACountAgainstASecondReading`,
  `TestEveryCountIsWrittenAndReadAgain`, `TestACountsRefusalsQuoteNothing`).
- **The refusal is the first fault in the contract's order**, the form before the fields: a date of
  any length is judged at its eleventh octet, a time at the end of its fraction. An index counts
  octets (`TestTheSuitePasses`, the families `first-fault` and `choice-fraction-length`;
  `TestAFaultIsReadAtItsOwnIndexAlone`). Every reason has a text (`TestEveryReasonHasAText`).
- **The length counts code points as the text is written**, a character of any width and each
  maximal subpart of octets that are no UTF-8 one each, by ltr8-unicode-units
  (`TestTheLengthIsInCodePoints`, `FuzzRead`, `TestTheIndependentCountOfCodePoints`). A refusal for
  a length says which option and its limit in code points, in an unexported field that only `Error`
  reads (`TestALengthRefusalStatesTheUnitAndTheLimit`). It is judged first, from the length in bytes
  alone where that settles it, a text of more than four times the maximum or of fewer bytes than the
  least, and read only between. The test maps memory that faults for every byte of such a text, so a
  scan before the judgement or a count that reads it is a failed test and no crash, of the quiet
  reads and the checks (`TestNoTextThatTheLengthRefusesIsRead`,
  `TestTheGuardedTextFaultsWhereItIsRead`). The library's own refusal of a length counts the text
  whole, since its `Count` is the text's length in code points beside its `Bound`, of a read, a
  range, octets and a write alike, a character beyond U+FFFF one, and a Count of -1 on every other
  constraint (`TestALengthRefusalHoldsTheCount`). It is built for
  darwin and linux, and holds `unsafe`, which no other file may.
- **A constraint's refusal holds the option's figure as its `Bound`**, where the figure is a whole
  number: a length's, `FractionDigits`, and a count of seconds' bound, the default's where no bound
  of that side is set; and -1 for a bound held in the value's own type. It is so of a read and of a
  write, and a caller's refusal is handed the same figure
  (`TestAConstraintRefusalsBoundIsTheOptionsFigure`).
- **A refusal holds nothing of the text and nothing of the value**: no field, no message, no
  `%+v` or `%#v` (`TestErrorsHoldNoText`).
- **The default is 64 code points and the upper bound 512**, for a duration and a period, and one
  code point more is refused (`TestTheDefaultAndTheUpperBound`). A `MinLength` alone raises no
  maximum, and a 0 is a number that a caller sets (`TestAZeroIsSet`). Each accessor answers the
  option in force, so a format made of them reads alike (`TestTheAccessorsAnswerTheOptions`).
- **Options that admit nothing make no format**, each message compared whole and each rule broken
  alone. The format beside the error is nil (`TestOptions`, `TestTheFormatBesideARefusalIsNil`). A
  format keeps none of the caller's pointers (`TestNothingOfTheCallerIsKept`) and compares a bound
  by its wall clock (`TestAMonotonicReadingIsIgnored`). The zero format panics, naming its
  constructor, and `==` of two does not compile (`TestTheZeroFormatPanics`); a range out of order
  or past `len(text)` panics with the library's message before any octet is read, a range of a
  `[]byte` within its `cap` and past its `len` among them, of every octet entry point, and an index
  counts from the start of the text (`TestARangeOutOfTheTextPanics`,
  `TestARangePastLenPanicsThoughWithinCap`).
- **A caller's refusal is handed what the shape says, and its error is returned as it is**: a read's
  the very text and the range, a read of octets a copy of the array to the range's end, a write's
  text and never the value, a write's `Length` no text and `Unwritable` nothing of the value; one
  that answers nil panics (`TestAReadRefusalIsHandedTheTextAndTheFormat`,
  `TestAWriteRefusalIsHandedTextAndNotTheValue`, `TestARefusalThatAnswersNilPanics`). A refusal
  that is a typed nil pointer is the caller's, and is called as Go calls one
  (`TestARefusalOfATypedNilPointerIsCalled`).
- **What a format reads it writes, and `ParseString` and `AppendString` agree under every option**;
  a length is the one bound that refuses the write of a value read (`TestTheSuitePasses`,
  `TestAStringIsWrittenAsItIsRead`). A serializer binds each host type to one read and one write by
  signature alone (`tie/tie_test.go`, `TestAFieldBindsByShape`,
  `TestACallersTypeBindsThroughTheValueFunction`). What the options admit, and the order of a
  refusal, is in `TestWhatTheOptionsAdmit`.
- **`UnknownOffset` is a function that answers one `*time.Location`, known by its pointer**, so no
  caller assigns to it. Each `time.Time` method that keeps it or loses it is run
  (`TestTheUnknownOffsetAndWhatTheHostDoesWithIt`, `TestTheKindOfEachName`). Each read gives the
  location its offset makes (`TestTheLocationOfEachRead`).
- **A `Z` is the unknown offset by default, and the reading is an option** (`ZReading`, of the
  formats of a time and a date-time, which read and write by it), as the hub's contract has it
  (ltr8-io/ltr8-datetime#24). `Z`, `z` and `-00:00` are the unknown offset and `+00:00` a known 0
  under `ZReadingRFC9557`, the zero value; under `ZReadingRFC3339` `Z` is a known 0. A `ZReading`
  that is neither is refused by the constructors of the formats
  (`TestAZReadingThatIsNeitherIsRefused`, `TestAZReadingThatIsNeitherIsRefusedByTheWriter`,
  `TestZReadingNames`). Each spelling is read under each reading and the standard formats read the
  default (`TestEachReadingOfEachSpelling`); the reading moves no bound and no refusal
  (`TestTheReadingMovesNoBoundAndNoRefusal`). The standard formats write under the default, and a
  format of either reading writes under it (`TestThePlainWritersWriteUnderRFC9557`), and a text read
  and written under one reading gives back its meaning (`TestARoundTripUnderEachReading`). A
  `time.Time` is the unknown offset by its location alone, so no writer asks the caller what a zero
  offset is (`TestTheConstructionRuleOfAHostValue`, `TestNewOffsetTimeTakesTheMark`).
- **A value is immutable and holds none of the text it was read from**, the zero value is a value,
  and `==` compares what was written (`TestValuesAreImmutableAndHashAlike`, `TestTheZeroValues`,
  `TestTheTypesHaveNoExportedField`, `TestTheSizeOfAValue`). The order is `Compare`
  (`TestOrder`).
- **A date in a year in which a `time.Time` does not answer the date back is not made**, and the
  calendar is 64 bits: `In` is `time.Date` for a year an `int` holds, and the offset at the
  instant for one it does not, never a shift by cycles, which a zone's local mean time breaks.
  `DateOf` refuses nothing and gives what `Date` gives. The calendar of the tests agrees with the
  host's where the host is right (`TestNewDate`, `TestNewOffsetTime`, `TestDateOf`, `TestDateIn`,
  `TestDateOrderMatchesTime`, `TestInByOffsetsIsTimeDate`,
  `TestInByOffsetsAtATransition`,
  `TestTheCalendarOfTheTestsAgreesWithTheHosts`, `TestCivilOfAtBothEndsOfTheRange`,
  `TestTwoDateTimesFurtherApartThan64BitsOfNanoseconds`).
- **A `time.Time` is written only where the form can write it**: a year, an offset of 24 hours or
  more and an offset of seconds are each refused with a reason, at both ends of the range, and
  `-2^63` nanoseconds has no text, refused for `MAGNITUDE` before any length (`TestDateTimeText`,
  `TestDateTimeTextOfNow`, `TestDurationText`, `TestString`, `TestMagnitudeComesBeforeTheLengths`).
  Each `Writable…` admits exactly what its `Append…` writes under `MinLength` and `MaxLength`
  (`TestEachWritableAgreesWithItsWrite`). A writer's reason comes before every option
  (`TestAWritersReasonComesBeforeTheOptions`). A text read whose value's own text breaks a length
  is read, its write refused for that length, and written by the format with the length lifted
  (`TestASpellingOutOfBoundsIsWrittenWhenLifted`).
- **What a caller hands a write is not trusted.** Every write and check of the six formats, of a
  zero value, the extremes of each host type, a `time.Time` of any offset or fraction, a count of
  any `int64`, fields that make no value and a text that is no UTF-8, neither panics nor writes
  where its check says it does not; a refused write answers `dst` as given, its length, contents
  and array, and writes nothing past its length; what is written keeps what `dst` held and reads
  back as the value; and so of generated values on both sides of every judgement
  (`TestAWriteOfAnyValueNeverPanics`, `TestAWriteCheckAgreesOverGeneratedValues`). A read of octets
  keeps no reference into the array (`TestAReadOfOctetsKeepsNoReference`). An index counts the
  octets of the whole text, past a character beyond U+FFFF and an octet that is no UTF-8 before the
  range (`TestAnIndexCountsTheOctetsOfTheWholeText`). One format shared by many goroutines answers
  what one alone answers, and `go test -race` passes it (`TestAFormatIsSharedByGoroutines`).
- **`MarshalText` and `UnmarshalText` are the JSON of a `Date`, an `OffsetTime` and a `Period`**:
  the text; an error for a year that has none; a read to the default length, judged before the
  octets are copied; the receiver left as it was by a refusal; nothing kept of the octets; and
  U+FFFD, which `encoding/json` makes of a lone surrogate or an octet that is no UTF-8, refused
  (`TestJSONOfAField`, `TestJSONOfAMapValue`, `TestJSONOfTheZeroValue`, `TestJSONNull`,
  `TestUnmarshalTextRefusalsLeaveTheReceiver`, `TestUnmarshalTextReadsToTheDefault`,
  `TestNoPeriodIsWrittenLongerThanItIsRead`,
  `TestUnmarshalTextReadsInPlace`, `TestUnmarshalTextKeepsNothing`, `TestJSONOfWhatIsNoUnicode`,
  `TestUnmarshalTextOfANonString`). `encoding/json/v2`, from Go 1.27, answers otherwise in three
  places, and refuses a `time.Duration` (`TestJSONV2`, `TestJSONV2OfTheHostsTypes`).
- **A read allocates only what it answers.** `Valid` allocates nothing, with the bytes counted
  beside the calls, for a text of each reason and each constraint (`TestValidAllocatesNothing`,
  `TestValidOfAParserAllocatesNothing`), and nor does a check of a write, of a value, its fields,
  fields that make none, or a text (`TestAWriteCheckAllocatesNothing`); a read allocates nothing
  but the location of an offset that is not a whole hour from -12 to +14, and a refusal its error;
  a write into a destination with room allocates nothing, and one to nil once
  (`TestWhatAReadAllocates`, `TestTheBytesOfAnOddOffset`). No array of a function is large enough
  to be `//go:noinline`: the largest, a buffer of 40 octets, is on the stack.
- **A message is compared whole**, and quotes none of the text (`TestMessages`,
  `TestConstraintMessages`). A refusal is the `*SyntaxError`, `*ConstraintError`, `*TextError` or
  `*RangeError` itself, never wrapped (`TestErrorsAreFoundByType`).
- **The reasons and the constraints are named as the suite names them**
  (`TestTheNamesAreTheSuites`). A text past a limit is a `*LimitError`, which holds the limit and
  its figure (`TestTheLimitsAreTheSuites`). Every refusal of a read is a `ParserError`, and a
  `*ConstraintError` holds its length's bound (`TestParserErrorAndBound`).
- **What the README says of the host's reads is run**, each claim by a test, and the counts over
  the suite are asserted (`TestWhatTimeParseReads`, `TestWhatFormatWrites`,
  `TestWhatParseDurationReads`, `TestWhatTheHostsJSONReadsAndWrites`, `TestEqualityOfTimes`,
  `TestWhatRowsScanReads`).
- **What is written is read again** (`TestWhatIsWrittenIsReadAgain`, `FuzzRead`).
- **The public surface is the list in `surface_test.go`, and each name is documented**
  (`TestThePublicSurface`), by kind as well (`TestTheKindOfEachName`). The hub's `docs/surface.md`
  lists 1.0.0's names, and a change to the surface is a change to it too. **The one dependency is
  ltr8-unicode-units** (`TestNoDependency`).
- **The README's examples are the example tests** (`TestReadmeExamplesAreRun`). Its Origin names
  the hub's documents, its suite and the standards, and no other port
  (`TestTheOriginNamesTheHubAndNoPort`).
- **No literal control character, and no prose line past 100 columns**
  (`TestNoLiteralControlCharacters`, `TestLinesAreWithin100Columns`). Every test that this file
  names exists (`TestEveryTestThatClaudeMdNamesExists`).
