package godytuesday

import "time"

// LastTuesday returns the most recent Tuesday on or before the given time.
// If no time is provided, it uses the current time in UTC.
func LastTuesday(from ...time.Time) time.Time {
	t := time.Now().UTC()
	if len(from) > 0 {
		t = from[0]
	}

	// Truncate to date only
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

	// Walk back to Tuesday (time.Tuesday == 2)
	weekday := t.Weekday()
	daysBack := (int(weekday) - int(time.Tuesday) + 7) % 7
	return t.AddDate(0, 0, -daysBack)
}

// isTuesday checks if a date string (YYYY-MM-DD) falls on a Tuesday.
func isTuesday(date string) (bool, error) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return false, err
	}
	return t.Weekday() == time.Tuesday, nil
}
