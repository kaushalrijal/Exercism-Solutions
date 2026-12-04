// Package weather forecasts the current weather condition of various cities. 
package weather

var (
	// CurrentCondition represents the weather condition in a string.
	CurrentCondition string
	// CurrentLocation represents the city in a string.
	CurrentLocation  string
)

// Forecast returns a string that represents the current weather forecast of a city. 
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
