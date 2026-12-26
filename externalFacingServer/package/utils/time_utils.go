package utils

import "time"

func CurrentTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func TimestampBeforeNow(milliseconds uint64) string {
	return time.Now().UTC().Add(-time.Duration(milliseconds) * time.Millisecond).Format(time.RFC3339Nano)
}

func ParseTimestamp(timestamp string) (string, error) {
	parsed, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return "", err
	}
	return parsed.UTC().Format(time.RFC3339Nano), nil
}

func MillisecondsSince(timestamp string) (uint64, error) {
	parsed, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return 0, err
	}
	return uint64(max(time.Since(parsed).Milliseconds(), 0)), nil
}
