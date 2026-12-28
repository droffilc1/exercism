// Package gigasecond implements date and time one gigasecond after a certain date.
package gigasecond

import "time"

// AddGigasecond determines date and time one gigasecond after a certain date.
func AddGigasecond(t time.Time) time.Time {
	return t.Add(time.Second * 1000000000)
}
