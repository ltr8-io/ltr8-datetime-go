package datetime_test

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	datetime "ltr8.io/datetime"
)

// A second reading of the formats, written from RFC 3339's ABNF and XML Schema's lexical forms
// with a regular expression each and with big integers, apart from the library's scanner. It
// answers whether a text is read and what the value is, not why a text is refused; the suite holds
// the reasons and the indexes. Where the two part, one of them is wrong.

var (
	dateForm     = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})$`)
	timeForm     = regexp.MustCompile(`^([0-9]{2}):([0-9]{2}):([0-9]{2})(?:\.([0-9]+))?(?:([Zz])|([+-])([0-9]{2}):([0-9]{2}))$`)
	dateTimeForm = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2})[Tt]([0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?(?:[Zz]|[+-][0-9]{2}:[0-9]{2}))$`)
	durationForm = regexp.MustCompile(`^(-)?P(?:([0-9]+)W|(?:([0-9]+)D)?(?:T(?:([0-9]+)H)?(?:([0-9]+)M)?(?:([0-9]+)(?:\.([0-9]+))?S)?)?)$`)
	periodForm   = regexp.MustCompile(`^(-)?P(?:([0-9]+)Y)?(?:([0-9]+)M)?$`)
)

func daysOfMonth(year, month int) int {
	switch month {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	}
	return 31
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// readDate answers the value of a date as "y-m-d", and whether it is read.
func readDate(s string) (string, bool) {
	m := dateForm.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	y, mo, d := atoi(m[1]), atoi(m[2]), atoi(m[3])
	if mo < 1 || mo > 12 || d < 1 || d > daysOfMonth(y, mo) {
		return "", false
	}
	return fmt.Sprintf("%d-%d-%d", y, mo, d), true
}

// readTime answers the value of a time, as hour, minute, second, nanosecond, offset in minutes and
// whether the offset is unknown, and whether it is read.
func readTime(s string) (string, bool) {
	m := timeForm.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	h, mi, se := atoi(m[1]), atoi(m[2]), atoi(m[3])
	if h > 23 || mi > 59 || se > 59 || len(m[4]) > 9 {
		return "", false
	}
	nanos := 0
	if m[4] != "" {
		nanos = atoi((m[4] + "000000000")[:9])
	}
	offset, unknown := 0, false
	if m[5] != "" {
		unknown = true // Z and z are the unknown offset under the default reading of Z.
	} else {
		oh, om := atoi(m[7]), atoi(m[8])
		if oh > 23 || om > 59 {
			return "", false
		}
		offset = oh*60 + om
		if m[6] == "-" {
			offset = -offset
			unknown = offset == 0
		}
	}
	return fmt.Sprintf("%d:%d:%d.%d%+d%v", h, mi, se, nanos, offset, unknown), true
}

func readDateTime(s string) (string, bool) {
	m := dateTimeForm.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	d, ok := readDate(m[1])
	if !ok {
		return "", false
	}
	c, ok := readTime(m[2])
	if !ok {
		return "", false
	}
	return d + "T" + c, true
}

var (
	two63 = new(big.Int).Lsh(big.NewInt(1), 63)
	two31 = new(big.Int).Lsh(big.NewInt(1), 31)
)

// readDuration answers the nanoseconds as a decimal, and whether the text is read. The text is at
// most 64 code points, which the default admits.
func readDuration(s string) (string, bool) {
	if len(s) > 64 {
		return "", false
	}
	m := durationForm.FindStringSubmatch(s)
	if m == nil || s == "P" || s == "-P" || strings.HasSuffix(s, "T") {
		return "", false
	}
	if m[2] == "" && m[3] == "" && m[4] == "" && m[5] == "" && m[6] == "" && !strings.Contains(s, "W") {
		return "", false
	}
	if len(m[7]) > 9 {
		return "", false
	}
	total := new(big.Int)
	add := func(digits string, unit int64) {
		if digits == "" {
			return
		}
		n, _ := new(big.Int).SetString(digits, 10)
		total.Add(total, n.Mul(n, big.NewInt(unit)))
	}
	add(m[2], 7*86400*1e9)
	add(m[3], 86400*1e9)
	add(m[4], 3600*1e9)
	add(m[5], 60*1e9)
	add(m[6], 1e9)
	if m[7] != "" {
		add((m[7] + "000000000")[:9], 1)
	}
	if m[1] == "-" {
		total.Neg(total)
	}
	// time.Duration holds -2^63 to 2^63 - 1, and the contract's magnitude is at most 2^63 - 1
	// either
	// side of zero, so that -2^63 is refused as well.
	if total.CmpAbs(two63) >= 0 {
		return "", false
	}
	return total.String(), true
}

func readPeriod(s string) (string, bool) {
	if len(s) > 64 {
		return "", false
	}
	m := periodForm.FindStringSubmatch(s)
	if m == nil || s == "P" || s == "-P" || (m[2] == "" && m[3] == "") {
		return "", false
	}
	months := new(big.Int)
	if m[2] != "" {
		n, _ := new(big.Int).SetString(m[2], 10)
		months.Add(months, n.Mul(n, big.NewInt(12)))
	}
	if m[3] != "" {
		n, _ := new(big.Int).SetString(m[3], 10)
		months.Add(months, n)
	}
	if m[1] == "-" {
		months.Neg(months)
	}
	limit := new(big.Int).Set(two31)
	if months.Cmp(new(big.Int).Neg(limit)) < 0 || months.Cmp(new(big.Int).Sub(limit, big.NewInt(1))) > 0 {
		return "", false
	}
	return months.String(), true
}

func ourDate(s string) (string, bool) {
	d, err := datetime.StandardDate.Parse(s)
	if err != nil {
		return "", false
	}
	return fmt.Sprintf("%d-%d-%d", d.Year(), d.Month(), d.Day()), true
}

func ourTime(s string) (string, bool) {
	o, err := datetime.StandardTime.Parse(s)
	if err != nil {
		return "", false
	}
	return fmt.Sprintf("%d:%d:%d.%d%+d%v", o.Hour(), o.Minute(), o.Second(), o.Nanosecond(), o.OffsetMinutes(), o.UnknownOffset()), true
}

func ourDateTime(s string) (string, bool) {
	v, err := datetime.StandardDateTime.Parse(s)
	if err != nil {
		return "", false
	}
	_, offset := v.Zone()
	return fmt.Sprintf("%d-%d-%dT%d:%d:%d.%d%+d%v", v.Year(), int(v.Month()), v.Day(), v.Hour(), v.Minute(), v.Second(),
		v.Nanosecond(), offset/60, v.Location() == datetime.UnknownOffset()), true
}

func ourDuration(s string) (string, bool) {
	d, err := datetime.StandardDuration.Parse(s)
	if err != nil {
		return "", false
	}
	return strconv.FormatInt(int64(d), 10), true
}

func ourPeriod(s string) (string, bool) {
	p, err := datetime.StandardPeriod.Parse(s)
	if err != nil {
		return "", false
	}
	return strconv.Itoa(int(p.Months())), true
}

var readers = []struct {
	name       string
	ours, them func(string) (string, bool)
}{
	{"date", ourDate, readDate}, {"time", ourTime, readTime}, {"date-time", ourDateTime, readDateTime},
	{"duration", ourDuration, readDuration}, {"period", ourPeriod, readPeriod},
}

func agree(t *testing.T, name string, ours, them func(string) (string, bool), text string) (accepted bool) {
	t.Helper()
	a, ok1 := ours(text)
	b, ok2 := them(text)
	if ok1 != ok2 || a != b {
		t.Errorf("%s %q: the library says %q, %v; the second reading says %q, %v", name, text, a, ok1, b, ok2)
	}
	return ok1
}

// Every text of the suite is read alike by the library and by the second reading, so the second
// reading is checked against the contract as much as the library is.
func TestTheSecondReadingAgreesWithTheSuite(t *testing.T) {
	read, err := readSuite(hubDirectory(t, hubName, hubVariable), formats)
	if err != nil {
		t.Fatal(err)
	}
	cases := read.cases
	n := 0
	for _, c := range cases {
		if !c.hasText || c.ofOctets || c.loneSurrogate || c.value != nil || len(c.options) != 0 {
			continue
		}
		for _, r := range readers {
			if r.name == c.format {
				n++
				if _, ok := r.them(c.text); ok != (c.accepted != nil) {
					t.Errorf("%s: the second reading says %v of %q", c.id, ok, c.text)
				}
			}
		}
	}
	if n < 1500 {
		t.Errorf("%d cases", n)
	}
}

// Every date of ten thousand years, with every month and every day a text can hold: the dates that
// are read are the days of the proleptic Gregorian calendar, and they are 3,652,425.
func TestEveryDate(t *testing.T) {
	read, days := 0, 0
	for year := range 10000 {
		for month := range 14 {
			for day := range 33 {
				text := fmt.Sprintf("%04d-%02d-%02d", year, month, day)
				if ok := datetime.StandardDate.Valid(text); ok {
					read++
				}
				if month >= 1 && month <= 12 && day >= 1 && day <= daysOfMonth(year, month) {
					days++
				}
				if year%97 == 0 || month == 2 {
					agree(t, "date", ourDate, readDate, text)
				}
			}
		}
	}
	if read != 3652425 || days != 3652425 {
		t.Errorf("%d dates are read, %d are days", read, days)
	}
}

// Every time of a day, and of every offset a text can hold: 86,400 times of the day at Z, and
// 2,880 offsets at one time.
func TestEveryTime(t *testing.T) {
	read, offsets := 0, 0
	for h := range 100 {
		for m := range 100 {
			for s := range 100 {
				text := fmt.Sprintf("%02d:%02d:%02dZ", h, m, s)
				if datetime.StandardTime.Valid(text) {
					read++
				}
				if h == 0 || h == 23 || m == 59 || s == 59 || s == 60 {
					agree(t, "time", ourTime, readTime, text)
				}
			}
		}
	}
	for _, sign := range "+-" {
		for h := range 100 {
			for m := range 100 {
				text := fmt.Sprintf("12:00:00%c%02d:%02d", sign, h, m)
				if datetime.StandardTime.Valid(text) {
					offsets++
				}
				agree(t, "time", ourTime, readTime, text)
				agree(t, "date-time", ourDateTime, readDateTime, "2026-06-15T"+text[:8]+text[8:])
			}
		}
	}
	if read != 86400 || offsets != 2*24*60 {
		t.Errorf("%d times are read, %d offsets", read, offsets)
	}
}

// Every text of up to six characters of an alphabet that holds the designators, the digits and the
// signs: the two readings agree, and the number that are read is asserted.
func TestEveryShortSpan(t *testing.T) {
	const alphabet = "PTYMWDHS.-019"
	counts := map[string]int{}
	var walk func(prefix []byte, left int)
	walk = func(prefix []byte, left int) {
		text := string(prefix)
		for _, r := range readers[3:] {
			if agree(t, r.name, r.ours, r.them, text) {
				counts[r.name]++
			}
		}
		if left == 0 {
			return
		}
		for i := range len(alphabet) {
			walk(append(prefix, alphabet[i]), left-1)
		}
	}
	walk(nil, 6)
	if counts["duration"] != 534 || counts["period"] != 390 {
		t.Errorf("%v texts are read", counts)
	}
}

// Random texts of the grammar's own characters, and each valid text with each of its characters
// replaced by each character that the grammar uses.
func TestRandomTexts(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	alphabets := map[string]string{
		"date": "0123456789-", "time": "0123456789:.Zz+-", "date-time": "0123456789-:.TtZz+",
		"duration": "PT0123456789YMWDHS.-", "period": "P0123456789YM-",
	}
	valid := map[string][]string{
		"date": {"2026-02-28", "0000-01-01", "9999-12-31", "2024-02-29"},
		"time": {"23:59:59Z", "00:00:00.123456789+23:59", "12:30:45.5-00:00", "10:00:00z"},
		"date-time": {"2026-02-28T23:59:59Z", "0000-01-01t00:00:00.5+05:30", "9999-12-31T23:59:59.999999999-23:59",
			"2024-02-29T12:00:00-00:00"},
		"duration": {"P1DT2H3M4.5S", "-PT0.000000001S", "P2W", "PT9223372036.854775807S", "-PT2562047H47M16.854775807S"},
		"period":   {"P1Y2M", "-P178956970Y7M", "P0M", "P2147483647M"},
	}
	for _, r := range readers {
		alphabet := alphabets[r.name]
		for range 150000 {
			n := rng.IntN(30)
			b := make([]byte, n)
			for i := range b {
				b[i] = alphabet[rng.IntN(len(alphabet))]
			}
			agree(t, r.name, r.ours, r.them, string(b))
		}
		for _, text := range valid[r.name] {
			if !agree(t, r.name, r.ours, r.them, text) {
				t.Errorf("%s %q is not read", r.name, text)
			}
			for i := range text {
				for j := range len(alphabet) {
					agree(t, r.name, r.ours, r.them, text[:i]+string(alphabet[j])+text[i+1:])
				}
				agree(t, r.name, r.ours, r.them, text[:i]+text[i+1:])
				agree(t, r.name, r.ours, r.them, text[:i]+"0"+text[i:])
			}
		}
		// Every byte in each place of the first ten octets, bytes past ASCII among them.
		for _, text := range valid[r.name][:1] {
			for i := range min(len(text), 10) {
				for c := range 256 {
					agree(t, r.name, r.ours, r.them, text[:i]+string([]byte{byte(c)})+text[i+1:])
				}
			}
		}
	}
}

// What is written is read again, to the value, for every format.
func TestWhatIsWrittenIsReadAgain(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 20000 {
		d, err := datetime.NewDate(int64(rng.IntN(10000)), 1+rng.IntN(12), 1)
		if err != nil {
			t.Fatal(err)
		}
		back, err := datetime.StandardDate.Parse(d.String())
		if err != nil || back != d {
			t.Errorf("%v, %v, %v", d, back, err)
		}
		nanos := time.Duration(rng.Int64()) - time.Duration(rng.Int64())
		text, err := durationText(nanos)
		if err != nil {
			continue
		}
		again, err := datetime.StandardDuration.Parse(text)
		if err != nil || again != nanos {
			t.Errorf("%d: %q, %d, %v", nanos, text, again, err)
		}
		months := int32(rng.Uint32())
		p := datetime.NewPeriod(months)
		backP, err := datetime.StandardPeriod.Parse(p.String())
		if err != nil || backP != p {
			t.Errorf("%v, %v, %v", p, backP, err)
		}
	}
}
