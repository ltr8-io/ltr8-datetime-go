package datetime_test

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// secondCount is a second reading of a count of seconds, written from the contract's words and
// sharing no code with the library: the text is ["-"] 1*DIGIT, with no leading 0 but "0" itself
// unless leading zeros are allowed, at most maxDigits digits as written where it is set, and the
// count within the years 0000 to 9999. Its answer is spelled as answerOf spells the library's. Its
// length is the default's, 64 code points, counted as the test's own count does.
func secondCount(text string, leading bool, maxDigits *int64) string {
	if codePointsOf(text) > 64 {
		return "constraint MaxLength"
	}
	start := 0
	if strings.HasPrefix(text, "-") {
		start = 1
	}
	digit := func(i int) bool { return i < len(text) && text[i] >= '0' && text[i] <= '9' }
	refused := func(i int) string { return fmt.Sprintf("syntax DIGIT %d", i) }
	switch {
	case !digit(start):
		return refused(start)
	case !leading && text[start] == '0' && len(text) > start+1:
		// A leading 0 is the whole count, and whatever follows it is out of place.
		return refused(start + 1)
	}
	for i := start; i < len(text); i++ {
		if maxDigits != nil && int64(i-start) == *maxDigits || !digit(i) {
			return refused(i)
		}
	}
	count, _ := new(big.Int).SetString(text, 10)
	switch {
	case count.Cmp(big.NewInt(-62167219200)) < 0:
		return "constraint Min"
	case count.Cmp(big.NewInt(253402300799)) > 0:
		return "constraint Max"
	}
	return "count " + count.String()
}

// answerOf spells a read of a count as secondCount does.
func answerOf(seconds int64, err error) string {
	var s *datetime.SyntaxError
	var c *datetime.ConstraintError
	switch {
	case err == nil:
		return fmt.Sprint("count ", seconds)
	case errors.As(err, &s):
		return fmt.Sprintf("syntax %s %d", s.Reason, s.Index)
	case errors.As(err, &c):
		return "constraint " + string(c.Constraint)
	}
	return "other " + err.Error()
}

// Every short text of a count's alphabet, and random ones of every length to the default, are read
// as the second reading reads them, under each reading of leading zeros and bounds on the digits.
func TestACountAgainstASecondReading(t *testing.T) {
	const alphabet = "-0129x"
	var texts []string
	var grow func(prefix string, n int)
	grow = func(prefix string, n int) {
		texts = append(texts, prefix)
		if n == 0 {
			return
		}
		for _, c := range alphabet {
			grow(prefix+string(c), n-1)
		}
	}
	grow("", 5)
	r := rand.New(rand.NewPCG(7, 11))
	for range 20000 {
		n := r.IntN(30)
		var b strings.Builder
		if r.IntN(3) == 0 {
			b.WriteByte('-')
		}
		for range n {
			if r.IntN(40) == 0 {
				b.WriteByte("x.+ \xff"[r.IntN(5)])
				continue
			}
			b.WriteByte(byte('0' + r.IntN(10)))
		}
		texts = append(texts, b.String())
	}
	for _, leading := range []bool{false, true} {
		for _, digits := range []*int64{nil, new(int64(1)), new(int64(3)), new(int64(15))} {
			f, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{AllowLeadingZeros: leading,
				MaxDigits: digits})
			must(t, err)
			for _, text := range texts {
				seconds, err := f.ParseSeconds(text)
				if got, want := answerOf(seconds, err), secondCount(text, leading, digits); got != want {
					t.Fatalf("%q, leading zeros %v, digits %v: %s, want %s", text, leading, digits, got, want)
				}
				if f.Valid(text) != (err == nil) {
					t.Fatalf("%q: Valid and ParseSeconds part", text)
				}
				v, verr := f.Parse(text)
				if (verr == nil) != (err == nil) || err == nil && (v.Unix() != seconds || v.Nanosecond() != 0 ||
					v.Location() != datetime.UnknownOffset()) {
					t.Fatalf("%q: the instant %v, %v, and the count %d, %v", text, v, verr, seconds, err)
				}
			}
		}
	}
}

// A count is written as "-" and its digits with no leading zero, which strconv writes too, and a
// count of every length to the widest bound is written and read back.
func TestEveryCountIsWrittenAndReadAgain(t *testing.T) {
	f, err := datetime.NewEpochSecondsFormat(datetime.EpochSecondsOptions{Min: new(int64(-999999999999999)),
		Max: new(int64(999999999999999))})
	must(t, err)
	r := rand.New(rand.NewPCG(3, 5))
	for range 50000 {
		n := r.Int64N(2*999999999999999+1) - 999999999999999
		if r.IntN(4) == 0 {
			n /= r.Int64N(1e12) + 1
		}
		out, err := f.AppendSeconds(nil, n)
		if err != nil || string(out) != fmt.Sprint(n) {
			t.Fatalf("%d: %q, %v", n, out, err)
		}
		back, err := f.ParseSeconds(string(out))
		if err != nil || back != n {
			t.Fatalf("%q: %d, %v", out, back, err)
		}
		at, err := f.Append(nil, time.Unix(n, 0).In(time.FixedZone("", 3600)))
		if err != nil || string(at) != string(out) {
			t.Fatalf("%d as an instant: %q, %v", n, at, err)
		}
	}
	// A count past the widest is refused for its bound, and never wraps.
	for _, text := range []string{"1000000000000000", "9223372036854775807", "9223372036854775808",
		"99999999999999999999999999999999", "-9223372036854775809"} {
		_, err := f.ParseSeconds(text)
		var c *datetime.ConstraintError
		if !errors.As(err, &c) || c.Constraint != datetime.ConstraintMax && c.Constraint != datetime.ConstraintMin {
			t.Errorf("%q: %v", text, err)
		}
	}
	for _, n := range []int64{1000000000000000, -1 << 63, 1<<63 - 1} {
		if _, err := f.AppendSeconds(nil, n); err == nil || f.WritableSeconds(n) {
			t.Errorf("%d is written", n)
		}
	}
}

// The library's messages of a count say what is wrong and quote nothing of the text.
func TestACountsRefusalsQuoteNothing(t *testing.T) {
	for text, want := range map[string]string{
		"007":          "datetime: not a count of seconds: a character that no count holds there, at byte 1",
		"-":            "datetime: not a count of seconds: a character that no count holds there, at byte 1",
		"253402300800": "datetime: the value is after Max",
	} {
		_, err := datetime.StandardEpochSeconds.Parse(text)
		if err == nil || err.Error() != want {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
	_, err := datetime.StandardEpochSeconds.Append(nil, time.Unix(0, 1))
	var te *datetime.TextError
	if !errors.As(err, &te) || te.Reason != datetime.TextReasonFraction ||
		err.Error() != "datetime: the instant has a fraction of a second, which a count of seconds cannot write" {
		t.Errorf("a fraction: %v", err)
	}
}
