package main

import (
	"flag"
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
	distance := flag.Float64("distance", demoInput.trip.Distance, "Расстояние поездки")
	duration := flag.Float64("duration", demoInput.trip.Duration, "Время поездки")

	flag.Parse()

	trip := pricing.TripParameters{
		Duration: *duration,
		Distance: *distance,
	}

	calculator := pricing.PriceCalculator{
		TrafficClient: &fixedTrafficClient{level: demoInput.trafficLevel},
	}

	price, err := calculator.CalculatePrice(
		trip,
		demoInput.clientTime,
		demoInput.clientWeather,
		demoInput.lat,
		demoInput.lng,
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\nРасстояние: %g км\nВремя: %g мин\n",
			err, trip.Distance, trip.Duration)

		os.Exit(1)
	}
	fmt.Printf("Ваша цена: %.0f руб.\n", price)
}
