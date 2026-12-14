// Package weather provides weather forecast of current weather condition
// of various cities.
package weather

var (
	// CurrentCondition represents current weather condition.
	CurrentCondition string
	// CurrentLocation represents current location.
	CurrentLocation string
)

// Forecast returns a string value equal to weather conditions of various cities.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
