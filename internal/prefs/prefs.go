package prefs

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Preference struct {
	Weekday string `json:"weekday"`
	Time    string `json:"time"`
	Workout string `json:"workout"`
}

type File struct {
	CenterID  string       `json:"centerId"`
	DaysAhead int          `json:"daysAhead"`
	Classes   []Preference `json:"classes"`
}

func Load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read preferences: %w", err)
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("parse preferences: %w", err)
	}
	if f.DaysAhead <= 0 {
		f.DaysAhead = 1
	}
	for i, c := range f.Classes {
		if _, err := time.Parse("15:04", c.Time); err != nil {
			return nil, fmt.Errorf("classes[%d]: bad time %q (want HH:MM)", i, c.Time)
		}
		if _, ok := weekdays[strings.ToLower(c.Weekday)]; !ok {
			return nil, fmt.Errorf("classes[%d]: bad weekday %q", i, c.Weekday)
		}
	}
	return &f, nil
}

var weekdays = map[string]time.Weekday{
	"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday,
	"wednesday": time.Wednesday, "thursday": time.Thursday,
	"friday": time.Friday, "saturday": time.Saturday,
}

func (f *File) ForDay(d time.Weekday) []Preference {
	var out []Preference
	for _, c := range f.Classes {
		if weekdays[strings.ToLower(c.Weekday)] == d {
			out = append(out, c)
		}
	}
	return out
}
