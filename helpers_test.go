package datetime_test

import (
	"time"

	datetime "ltr8.io/datetime"
)

// The texts that the formats write, as strings, for the tests that compare them.

func written(b []byte, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func dateText(d datetime.Date) (string, error) { return written(datetime.StandardDate.Append(nil, d)) }

func dateTimeText(t time.Time) (string, error) {
	return written(datetime.StandardDateTime.Append(nil, t))
}

// dateTimeTextAs writes under a reading, by a format made of it.
func dateTimeTextAs(t time.Time, z datetime.ZReading) (string, error) {
	f, err := datetime.NewDateTimeFormat(datetime.DateTimeOptions{ZReading: z})
	if err != nil {
		return "", err
	}
	return written(f.Append(nil, t))
}

func durationText(d time.Duration) (string, error) {
	return written(datetime.StandardDuration.Append(nil, d))
}

// timeTextAs writes under a reading, by a format made of it, and as the default where the reading
// is neither.
func timeTextAs(t datetime.OffsetTime, z datetime.ZReading) string {
	f, err := datetime.NewTimeFormat(datetime.OffsetTimeOptions{ZReading: z})
	if err != nil {
		f = datetime.StandardTime
	}
	s, err := written(f.Append(nil, t))
	if err != nil {
		panic(err)
	}
	return s
}
