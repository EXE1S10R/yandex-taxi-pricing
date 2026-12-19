package main

import (
	"fmt"
	"os"
	"time"

	"github.com/EXE1S10R/yandex-taxi-pricing/internal/pricing"
)

type fixedTrafficClient struct {
	level int
}

func (c *fixedTrafficClient) GetTrafficLevel(lat, lng float64) int {
	return c.level
}

type mainTestClient struct {
	trip          pricing.TripParameters
	clientTime    time.Time
	clientWeather pricing.WeatherData
	trafficLevel  int
	lat           float64
	lng           float64
}

var demoInput = mainTestClient{
	trip:          pricing.TripParameters{Distance: 8.5, Duration: 20},
	clientTime:    time.Date(2026, time.December, 19, 12, 0, 0, 0, time.UTC),
	clientWeather: pricing.WeatherData{Condition: pricing.HeavyRain, WindSpeed: 10},
	trafficLevel:  3,
	lat:           55.751244,
	lng:           37.618423,
}

func main() {
	calculator := pricing.PriceCalculator{
		TrafficClient: &fixedTrafficClient{level: demoInput.trafficLevel},
	}

	price, err := calculator.CalculatePrice(
		demoInput.trip,
		demoInput.clientTime,
		demoInput.clientWeather,
		demoInput.lat,
		demoInput.lng,
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка расчёта: %v\nРасстояние: %g км\nВремя: %g мин\n", 
		err, demoInput.trip.Distance, demoInput.trip.Duration)
		
		os.Exit(1)
	}
	fmt.Printf("Ваша цена: %.0f руб.\n", price)
}
