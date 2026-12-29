package datetime_test

// The suite's cases as the port's own tests read them: host_test.go and independent_test.go read
// the texts of the hub's cases through readSuite (suite_test.go), and cap_test.go makes values by
// the functions below. The hub's suite is asked of the library by the shared reader in hubsuite/.

import (
	"slices"
	"strings"
	"time"

	datetime "ltr8.io/datetime"
)

const hubName = "ltr8-datetime"
const hubVariable = "LTR8_HUB_DATETIME"

var (
	dateTimeReasons = []string{"DIGIT", "SEPARATOR", "OFFSET", "END", "TRAILING", "FRACTION_LENGTH", "MONTH", "DAY", "HOUR",
		"MINUTE", "SECOND", "LEAP_SECOND", "OFFSET_HOUR", "OFFSET_MINUTE"}
	spanReasons = []string{"DIGIT", "DESIGNATOR", "COMPONENT", "ORDER", "END", "TRAILING", "EMPTY"}
	bounds      = []string{"min", "exclusive_min", "max", "exclusive_max"}
)

// withNames is the names that a list is made of, and then those added.
func withNames(list []string, more ...string) []string { return append(slices.Clone(list), more...) }

var formats = map[string]suiteFormat{
	"date": {
		options:     bounds,
		reasons:     dateTimeReasons,
		constraints: bounds,
		indexed:     true,
		writes:      true,
	},
	"time": {
		options:     withNames(bounds, "fraction_digits", "z_reading"),
		reasons:     dateTimeReasons,
		constraints: withNames(bounds, "fraction_digits"),
		indexed:     true,
		writes:      true,
	},
	"date-time": {
		options:     withNames(bounds, "fraction_digits", "z_reading"),
		reasons:     dateTimeReasons,
		constraints: withNames(bounds, "fraction_digits"),
		indexed:     true,
		writes:      true,
	},
	"duration": {
		options:     withNames(bounds, "min_length", "max_length", "fraction_digits", "multiple_of"),
		reasons:     withNames(spanReasons, "FRACTION_LENGTH", "MAGNITUDE"),
		constraints: withNames(bounds, "min_length", "max_length", "fraction_digits", "multiple_of"),
		defaults:    []string{"max_length"},
		indexed:     true,
		writes:      true,
	},
	"period": {
		options:     withNames(bounds, "min_length", "max_length", "multiple_of"),
		reasons:     withNames(spanReasons, "MONTHS_RANGE"),
		constraints: withNames(bounds, "min_length", "max_length", "multiple_of"),
		defaults:    []string{"max_length"},
		indexed:     true,
		writes:      true,
	},
	"epoch-seconds": {
		options:     withNames(bounds, "min_length", "max_length", "allow_leading_zeros", "max_digits"),
		reasons:     []string{"DIGIT"},
		constraints: withNames(bounds, "min_length", "max_length"),
		defaults:    []string{"max_length", "min", "max"},
		indexed:     true,
		writes:      true,
	},
}

func locationOf(offsetMinutes int, unknown bool) *time.Location {
	switch {
	case unknown:
		return datetime.UnknownOffset()
	case offsetMinutes == 0:
		return time.UTC
	}
	return time.FixedZone("", offsetMinutes*60)
}

func mustDate(year int64, month, day int) any {
	d, err := datetime.NewDate(year, month, day)
	if err != nil {
		panic(err)
	}
	return d
}

func mustTime(hour, minute, second, nanosecond, offset int, unknown bool) any {
	t, err := datetime.NewOffsetTime(hour, minute, second, nanosecond, offset, unknown)
	if err != nil {
		panic(err)
	}
	return t
}

func dateTimeOfParts(year int64, month, day, hour, minute, second, nanosecond, offset int, unknown bool) any {
	return time.Date(int(year), time.Month(month), day, hour, minute, second, nanosecond, locationOf(offset, unknown))
}

func dateValue(year int64, month, day int) any { return mustDate(year, month, day) }

func timeValue(hour, minute, second, nanosecond, offset int, unknown bool) any {
	return mustTime(hour, minute, second, nanosecond, offset, unknown)
}

func durationValue(nanoseconds int64) any { return time.Duration(nanoseconds) }

func periodValue(months int32) any { return datetime.NewPeriod(months) }

// camel names an option as the contract spells it, and the port in its own casing.
func camel(name string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(name, "_") {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return out.String()
}
