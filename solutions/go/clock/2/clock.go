// Package clock implements a clock that handles times without dates.
package clock

import "fmt"

// Clock structure.
type Clock struct {
	Hours   int
	Minutes int
}

const (
	TotalMinutesPerHour = 60
	TotalMinutesPerDay  = 1440
)

func New(h, m int) Clock {
	totalMinutes := (h*TotalMinutesPerHour + m) % TotalMinutesPerDay
	if totalMinutes < 0 {
		totalMinutes += TotalMinutesPerDay
	}
	return Clock{
		Hours:   totalMinutes / TotalMinutesPerHour,
		Minutes: totalMinutes % TotalMinutesPerHour,
	}
}

func (c Clock) Add(m int) Clock {
	return New(c.Hours, c.Minutes+m)
}

func (c Clock) Subtract(m int) Clock {
	return New(c.Hours, c.Minutes-m)
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c.Hours, c.Minutes)
}
