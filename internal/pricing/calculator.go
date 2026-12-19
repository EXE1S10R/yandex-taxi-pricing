package pricing

import (
	"fmt"
	"math"
	"time"
)

type PriceCalculator struct {
	TrafficClient TrafficClient
}

func (c *PriceCalculator) CalculatePrice(trip TripParameters, now time.Time, weather WeatherData, lat, lng float64) float64 {
	base, err := CalculateBasePrice(trip)
	if err != nil {
		panic(fmt.Sprintf("%v \nDistance: %f \nDuration: %f", err, trip.Distance, trip.Duration))
	}

	timeMult := GetTimeMultiplier(now)
	weatherMult := GetWeatherMultiplier(weather)
	trafficMult := GetTrafficMultiplier(c.TrafficClient.GetTrafficLevel(lat, lng))

	finalPrice := base * timeMult * weatherMult * trafficMult

	return ApplyPriceLimits(math.Round(finalPrice))
}
