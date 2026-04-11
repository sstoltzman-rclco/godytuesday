package godytuesday

import (
	"testing"
	"time"
)

func TestLastTuesday(t *testing.T) {
	tests := []struct {
		name string
		from time.Time
		want string
	}{
		{
			name: "on a tuesday",
			from: time.Date(2024, 1, 16, 12, 0, 0, 0, time.UTC),
			want: "2024-01-16",
		},
		{
			name: "on a wednesday",
			from: time.Date(2024, 1, 17, 12, 0, 0, 0, time.UTC),
			want: "2024-01-16",
		},
		{
			name: "on a monday",
			from: time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC),
			want: "2024-01-09",
		},
		{
			name: "on a sunday",
			from: time.Date(2024, 1, 21, 12, 0, 0, 0, time.UTC),
			want: "2024-01-16",
		},
		{
			name: "on a saturday",
			from: time.Date(2024, 1, 20, 12, 0, 0, 0, time.UTC),
			want: "2024-01-16",
		},
		{
			name: "on a friday",
			from: time.Date(2024, 1, 19, 12, 0, 0, 0, time.UTC),
			want: "2024-01-16",
		},
		{
			name: "on a thursday",
			from: time.Date(2024, 1, 18, 12, 0, 0, 0, time.UTC),
			want: "2024-01-16",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LastTuesday(tt.from)
			gotStr := got.Format("2006-01-02")
			if gotStr != tt.want {
				t.Errorf("LastTuesday(%s) = %s, want %s", tt.from.Format("2006-01-02"), gotStr, tt.want)
			}
		})
	}
}

func TestLastTuesdayNoArgs(t *testing.T) {
	got := LastTuesday()
	if got.Weekday() != time.Tuesday {
		t.Errorf("LastTuesday() returned %s, want Tuesday", got.Weekday())
	}
	if got.After(time.Now().UTC()) {
		t.Error("LastTuesday() returned a future date")
	}
}

func TestIsTuesday(t *testing.T) {
	tests := []struct {
		date    string
		want    bool
		wantErr bool
	}{
		{"2024-01-16", true, false},
		{"2024-01-15", false, false},
		{"2024-01-17", false, false},
		{"invalid", false, true},
		{"2024-13-01", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.date, func(t *testing.T) {
			got, err := isTuesday(tt.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("isTuesday(%q) error = %v, wantErr %v", tt.date, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("isTuesday(%q) = %v, want %v", tt.date, got, tt.want)
			}
		})
	}
}

func TestValidateDate(t *testing.T) {
	tests := []struct {
		date    string
		wantErr bool
	}{
		{"2024-01-16", false},  // Valid Tuesday
		{"2024-01-15", true},   // Monday
		{"2024-01-17", true},   // Wednesday
		{"invalid", true},      // Bad format
		{"2024-1-16", true},    // Wrong length
		{"", true},             // Empty
	}

	for _, tt := range tests {
		t.Run(tt.date, func(t *testing.T) {
			err := validateDate(tt.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateDate(%q) error = %v, wantErr %v", tt.date, err, tt.wantErr)
			}
		})
	}
}

func TestDateFromYearWeek(t *testing.T) {
	tests := []struct {
		name    string
		year    int
		week    int
		want    string
		wantErr bool
	}{
		{"2024 week 3", 2024, 3, "2024-01-16", false},
		{"2024 week 1", 2024, 1, "2024-01-02", false},
		{"invalid week 0", 2024, 0, "", true},
		{"invalid week 54", 2024, 54, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dateFromYearWeek(tt.year, tt.week)
			if (err != nil) != tt.wantErr {
				t.Errorf("dateFromYearWeek(%d, %d) error = %v, wantErr %v", tt.year, tt.week, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("dateFromYearWeek(%d, %d) = %q, want %q", tt.year, tt.week, got, tt.want)
			}
		})
	}
}
