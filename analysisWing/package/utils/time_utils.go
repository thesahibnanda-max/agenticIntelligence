package utils

import "time"

func MicrosecondsToTimestamp(microseconds int64) string {
	return time.UnixMicro(microseconds).UTC().Format(time.RFC3339Nano)
}

func TimestampToMicroseconds(timestamp string) (int64, error) {
	parsed, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return 0, err
	}
	return parsed.UnixMicro(), nil
}
