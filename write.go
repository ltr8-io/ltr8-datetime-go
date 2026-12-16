package datetime

// The writers of the form, into a buffer that a caller sizes: every text written is at most 64
// octets, so a caller's array on the stack serves.

func append2(b []byte, v int) []byte { return append(b, byte('0'+v/10), byte('0'+v%10)) }

// appendYear writes a year of 0 to 9999 in four digits.
func appendYear(b []byte, year int) []byte {
	return append(b, byte('0'+year/1000), byte('0'+year/100%10), byte('0'+year/10%10), byte('0'+year%10))
}

func appendDate(b []byte, year, month, day int) []byte {
	b = appendYear(b, year)
	b = append(b, '-')
	b = append2(b, month)
	b = append(b, '-')
	return append2(b, day)
}

// appendTime writes the time of a date-time or an OffsetTime: the fraction in the fewest digits
// that state it and none for zero. An offset of zero is written as the reading of Z says: under
// rfc9557 the unknown offset is "Z" and a known zero "+00:00", and under rfc3339 a known zero is
// "Z" and the unknown offset "-00:00".
func appendTime(b []byte, hour, minute, second, nanosecond, offset int, unknown bool, z ZReading) []byte {
	b = append2(b, hour)
	b = append(b, ':')
	b = append2(b, minute)
	b = append(b, ':')
	b = append2(b, second)
	if nanosecond != 0 {
		var digits [9]byte
		for i := 8; i >= 0; i-- {
			digits[i] = byte('0' + nanosecond%10)
			nanosecond /= 10
		}
		n := 9
		for digits[n-1] == '0' {
			n--
		}
		b = append(b, '.')
		b = append(b, digits[:n]...)
	}
	switch {
	case unknown && z == ZReadingRFC3339:
		return append(b, "-00:00"...)
	case unknown, offset == 0 && z == ZReadingRFC3339:
		return append(b, 'Z')
	case offset == 0:
		return append(b, "+00:00"...)
	case offset < 0:
		b = append(b, '-')
		offset = -offset
	default:
		b = append(b, '+')
	}
	b = append2(b, offset/60)
	b = append(b, ':')
	return append2(b, offset%60)
}

// appendDuration writes a count of nanoseconds, which is not -2^63, in hours, minutes and seconds:
// the hours carry every day and week, zero components are left out, and zero is PT0S.
func appendDuration(b []byte, nanos int64) []byte {
	var magnitude uint64
	if nanos < 0 {
		b = append(b, '-')
		magnitude = -uint64(nanos)
	} else {
		magnitude = uint64(nanos)
	}
	b = append(b, 'P', 'T')
	if magnitude == 0 {
		return append(b, '0', 'S')
	}
	hours := magnitude / nsPerHour
	minutes := magnitude % nsPerHour / nsPerMinute
	seconds := magnitude % nsPerMinute / nsPerSecond
	fraction := int(magnitude % nsPerSecond)
	if hours != 0 {
		b = appendUint(b, hours)
		b = append(b, 'H')
	}
	if minutes != 0 {
		b = appendUint(b, minutes)
		b = append(b, 'M')
	}
	if seconds != 0 || fraction != 0 {
		b = appendUint(b, seconds)
		if fraction != 0 {
			var digits [9]byte
			for i := 8; i >= 0; i-- {
				digits[i] = byte('0' + fraction%10)
				fraction /= 10
			}
			n := 9
			for digits[n-1] == '0' {
				n--
			}
			b = append(b, '.')
			b = append(b, digits[:n]...)
		}
		b = append(b, 'S')
	}
	return b
}

func appendUint(b []byte, v uint64) []byte {
	var digits [20]byte
	i := len(digits)
	for {
		i--
		digits[i] = byte('0' + v%10)
		v /= 10
		if v == 0 {
			break
		}
	}
	return append(b, digits[i:]...)
}

// appendPeriod writes a count of months in years and months, the years carrying every twelve
// months, zero components left out, and zero is P0M.
func appendPeriod(b []byte, months int32) []byte {
	magnitude := uint64(months)
	if months < 0 {
		b = append(b, '-')
		magnitude = -uint64(int64(months))
	}
	b = append(b, 'P')
	if magnitude == 0 {
		return append(b, '0', 'M')
	}
	if years := magnitude / 12; years != 0 {
		b = appendUint(b, years)
		b = append(b, 'Y')
	}
	if m := magnitude % 12; m != 0 {
		b = appendUint(b, m)
		b = append(b, 'M')
	}
	return b
}
