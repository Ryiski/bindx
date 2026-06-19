package models

import "time"

// parseTimeRFC parses a time string in RFC3339 format. Returns zero time on error.
func parseTimeRFC(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}
