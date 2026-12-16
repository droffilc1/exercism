// Package darts implements scores of a dart game.
package darts

import "math"

// Score calculates the points scored in a single toss of a darts game.
func Score(x, y float64) int {
	distance := math.Sqrt(x*x + y*y)
	switch {
	case distance <= 1:
		return 10
	case distance <= 5:
		return 5
	case distance <= 10:
		return 1
	}
	return 0
}
