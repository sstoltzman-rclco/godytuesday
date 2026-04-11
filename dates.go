package godytuesday

import (
	"fmt"
	"time"
)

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
		return false, fmt.Errorf("invalid date format %q (expected YYYY-MM-DD): %w", date, err)
	}
	return t.Weekday() == time.Tuesday, nil
}

// validateDate checks that a date string is valid and is a Tuesday.
func validateDate(date string) error {
	if len(date) != 10 {
		return fmt.Errorf("invalid date format %q (expected YYYY-MM-DD)", date)
	}
	ok, err := isTuesday(date)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("date %s is not a Tuesday", date)
	}
	return nil
}

// dateFromYearWeek returns the Tuesday date string for a given ISO year and week.
func dateFromYearWeek(year, week int) (string, error) {
	if week < 1 || week > 53 {
		return "", fmt.Errorf("invalid week number: %d", week)
	}

	// ISO week: Jan 4 is always in week 1
	jan4 := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC)
	// Find Monday of week 1
	weekday := jan4.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	mondayWeek1 := jan4.AddDate(0, 0, -int(weekday)+1)

	// Calculate the Monday of the target week
	monday := mondayWeek1.AddDate(0, 0, (week-1)*7)

	// Tuesday is Monday + 1
	tuesday := monday.AddDate(0, 0, 1)

	// Verify the year is correct (edge case: week 53 can bleed into next year)
	isoYear, isoWeek := tuesday.ISOWeek()
	if isoYear != year || isoWeek != week {
		return "", fmt.Errorf("year %d has no ISO week %d", year, week)
	}

	return tuesday.Format("2006-01-02"), nil
}
