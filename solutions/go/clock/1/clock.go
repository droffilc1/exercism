// Package clock implements a clock that handles times without dates.
package clock

import "fmt"

// Clock structure.
type Clock struct {
	hour int
	min  int
}

func New(h, m int) Clock {
	total := (h*60 + m) % 1440
	if total < 0 {
		total += 1440
	}
	return Clock{
		total / 60,
		total % 60,
	}
}

func (c Clock) Add(m int) Clock {
	c.min += m
	return New(c.hour, c.min)
}

func (c Clock) Subtract(m int) Clock {
	c.min -= m
	return New(c.hour, c.min)
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c.hour, c.min)
}
