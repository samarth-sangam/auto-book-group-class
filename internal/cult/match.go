package cult

import "strings"

const (
	StateAvailable = "AVAILABLE"
	StateBooked    = "BOOKED"
)

func Match(classes []Class, date, startTime, workout, centerID string) (Class, bool) {
	for _, c := range classes {
		if c.Date != date || c.StartTime != startTime {
			continue
		}
		if !strings.Contains(strings.ToLower(c.Workout), strings.ToLower(workout)) {
			continue
		}
		if centerID != "" && c.CenterID != centerID {
			continue
		}
		if c.State != StateAvailable && c.State != StateBooked {
			continue
		}
		return c, true
	}
	return Class{}, false
}
