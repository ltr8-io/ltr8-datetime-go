package datetime_test

import (
	"strings"
	"testing"

	datetime "ltr8.io/datetime"
)

// pointsOf is a text of exactly n code points of the unit's kind: the unit repeated, then ASCII.
func pointsOf(unit string, points, n int) string {
	whole := n / points
	return strings.Repeat(unit, whole) + strings.Repeat("x", n-whole*points)
}

// A text's length is counted in code points: a character of one to four octets counts one, and
// each maximal subpart of octets that are no UTF-8 counts one. A text one under the limit and one
// at it is read, and refused for its form; one over it is refused for its length, whatever its form
// is. The strings are held to a parser of a maximum of 8, the octets to the default, 64.
func TestTheLengthIsInCodePoints(t *testing.T) {
	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MaxLength: new(int64(8))})
	must(t, err)
	pe, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MaxLength: new(int64(8))})
	must(t, err)
	for _, tc := range []struct {
		name   string
		unit   string
		points int // The code points of the unit.
	}{
		{"one octet", "x", 1},
		{"two octets", "é", 1},
		{"three octets", "€", 1},
		{"four octets", "\U0001f600", 1},
		{"a truncated sequence, one subpart", "\xe2\x82", 1},
		{"a lone continuation octet", "\x80", 1},
		{"the octets of a surrogate, a subpart each", "\xed\xa0\x80", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, n := range []struct {
				points int
				over   bool
			}{{7, false}, {8, false}, {9, true}} {
				text := pointsOf(tc.unit, tc.points, n.points)
				for name, err := range map[string]error{
					"duration": parseWith(du.Parse, text),
					"period":   parseWith(pe.Parse, text),
				} {
					checkRefusal(t, tc.name+" "+name, n.points, n.over, err)
				}
				// The octets, held to the default maximum of 64.
				long := pointsOf(tc.unit, tc.points, n.points+56)
				var p datetime.Period
				checkRefusal(t, tc.name+" octets", n.points+56, n.over, p.UnmarshalText([]byte(long)))
				_, err := datetime.StandardDuration.Parse(long)
				checkRefusal(t, tc.name+" default", n.points+56, n.over, err)
				_, err = datetime.StandardPeriod.Parse(long)
				checkRefusal(t, tc.name+" default period", n.points+56, n.over, err)
			}
		})
	}
	// A least counts code points too: three of four octets are fewer than four.
	least, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(4))})
	must(t, err)
	for _, text := range []string{"\U0001f600\U0001f600\U0001f600", "\xed\xa0\x80", "€€€"} {
		_, err := least.Parse(text)
		if c, ok := err.(*datetime.ConstraintError); !ok || c.Constraint != datetime.ConstraintMinLength {
			t.Errorf("%q: %v, want a refusal for MinLength", text, err)
		}
	}
	if _, err := least.Parse("\U0001f600\U0001f600\U0001f600\U0001f600"); err == nil {
		t.Error("four code points were read")
	} else if _, ok := err.(*datetime.SyntaxError); !ok {
		t.Errorf("four code points: %v, want a refusal for the form", err)
	}
}

func parseWith[T any](parse func(string) (T, error), text string) error {
	_, err := parse(text)
	return err
}

func checkRefusal(t *testing.T, name string, points int, over bool, err error) {
	t.Helper()
	_, byLength := err.(*datetime.ConstraintError)
	_, byForm := err.(*datetime.SyntaxError)
	switch {
	case over && !byLength:
		t.Errorf("%s, %d code points: %v, want a refusal for its length", name, points, err)
	case !over && !byForm:
		t.Errorf("%s, %d code points: %v, want a refusal for its form", name, points, err)
	}
}

// codePointsOf is the length of a text in code points, each maximal subpart of an ill-formed
// sequence one (Unicode section 3.9, Table 3-7), written here from the table and not asked of
// the library that counts for the port.
func codePointsOf(s string) int {
	n := 0
	for i := 0; i < len(s); {
		b := s[i]
		var lo, hi byte = 0x80, 0xbf
		need := 0
		switch {
		case b < 0x80:
		case b >= 0xc2 && b <= 0xdf:
			need = 1
		case b == 0xe0:
			lo, need = 0xa0, 2
		case b >= 0xe1 && b <= 0xef:
			need = 2
			if b == 0xed {
				hi = 0x9f
			}
		case b == 0xf0:
			lo, need = 0x90, 3
		case b >= 0xf1 && b <= 0xf3:
			need = 3
		case b == 0xf4:
			hi, need = 0x8f, 3
		}
		i++
		for k := 0; k < need && i < len(s) && s[i] >= lo && s[i] <= hi; k++ {
			i++
			lo, hi = 0x80, 0xbf
		}
		n++
	}
	return n
}

func TestTheIndependentCountOfCodePoints(t *testing.T) {
	for _, tc := range []struct {
		text string
		want int
	}{
		{"", 0}, {"abc", 3}, {"é€\U0001f600", 3}, {"\xe2\x82", 1}, {"\xe2\x82x", 2},
		{"\xed\xa0\x80", 3}, {"\xf0\x80\x80\x80", 4}, {"\xc0\xaf", 2}, {"\x80\x80", 2},
		{"\xf4\x90\x80\x80", 4}, {"\xff", 1}, {"\xf0\x9f\x98", 1},
	} {
		if got := codePointsOf(tc.text); got != tc.want {
			t.Errorf("%q: %d, want %d", tc.text, got, tc.want)
		}
	}
}

// A refusal for a length says which limit, and the limit in code points, which is the caller's own
// argument or the default. It holds nothing of the text, whatever the text is.
func TestALengthRefusalStatesTheUnitAndTheLimit(t *testing.T) {
	du, err := datetime.NewDurationFormat(datetime.DurationOptions{MinLength: new(int64(5)), MaxLength: new(int64(8))})
	must(t, err)
	pe, err := datetime.NewPeriodFormat(datetime.PeriodOptions{MinLength: new(int64(12))})
	must(t, err)
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"a text over a maximum", parseErr(du.Parse("\U0001f600\U0001f600\U0001f600\U0001f600\U0001f600\U0001f600\U0001f600\U0001f600\U0001f600")),
			"datetime: the text is longer than MaxLength, 8 code points"},
		{"a text under a least", parseErr(du.Parse("€€")),
			"datetime: the text is shorter than MinLength, 5 code points"},
		{"a text under a least, a period", parseErr(pe.Parse("P1M")),
			"datetime: the text is shorter than MinLength, 12 code points"},
		{"the default", parseErr(datetime.StandardDuration.Parse(strings.Repeat("\xed\xa0\x80", 22))),
			"datetime: the text is longer than MaxLength, 64 code points"},
		{"the default, a period", parseErr(datetime.StandardPeriod.Parse(strings.Repeat("x", 65))),
			"datetime: the text is longer than MaxLength, 64 code points"},
	} {
		if tc.err == nil || tc.err.Error() != tc.want {
			t.Errorf("%s: %v, want %q", tc.name, tc.err, tc.want)
		}
	}
	var p datetime.Period
	if err := p.UnmarshalText([]byte(strings.Repeat("\xe2\x82", 65))); err == nil ||
		err.Error() != "datetime: the text is longer than MaxLength, 64 code points" {
		t.Errorf("UnmarshalText: %v", err)
	}
}

func parseErr[T any](_ T, err error) error { return err }
