package api

import "time"

const iso8601 = "2006-01-02T15:04:05-07:00"

// Time formats a moment as the API shows it: ISO 8601 in UTC, as "2026-12-19T10:00:00+00:00".
func Time(t time.Time) string {
	return t.UTC().Format(iso8601)
}

// OptionalTime formats a nullable moment; nil stays null.
func OptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	formatted := Time(*t)

	return &formatted
}
