package main

import (
	"fmt"
	"time"

	"github.com/EXE1S10R/yandex-taxi-pricing/internal/pricing"
)

type fixedTrafficClient struct{}

func (c *fixedTrafficClient) GetTrafficLevel(lat, lng float64) int {
	return 3
}

func main() {
	calculator := pricing.PriceCalculator{
		TrafficClient: &fixedTrafficClient{},
	}

	price := calculator.CalculatePrice(
		pricing.TripParameters{Distance: 8.5, Duration: 20},
		time.Now(),
		pricing.WeatherData{Condition: pricing.HeavyRain, WindSpeed: 10},
		55.751244, 37.618423,
	)

	fmt.Printf("Ваша цена: %.0f руб.\n", price)
}
