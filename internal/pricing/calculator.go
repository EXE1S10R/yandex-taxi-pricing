package pricing

import (
	"math"
	"time"
)

type PriceCalculator struct {
	TrafficClient TrafficClient
}

func (c *PriceCalculator) CalculatePrice(trip TripParameters, now time.Time, 
	weather WeatherData, lat, lng float64) (float64, error) {
	base, err := CalculateBasePrice(trip)
	if err != nil {
		return 0, err
	}

	timeMult := GetTimeMultiplier(now)
	weatherMult := GetWeatherMultiplier(weather)
	trafficMult := GetTrafficMultiplier(c.TrafficClient.GetTrafficLevel(lat, lng))

	finalPrice := base * timeMult * weatherMult * trafficMult

	return ApplyPriceLimits(math.Round(finalPrice)), nil
}
