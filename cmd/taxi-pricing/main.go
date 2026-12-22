package main

import (
	"errors"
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

type tripInput struct {
	trip          pricing.TripParameters
	departureTime time.Time
	weather       pricing.WeatherData
	trafficLevel  int
	lat           float64
	lng           float64
}

var demoInput = tripInput{
	trip:          pricing.TripParameters{Distance: 8.5, Duration: 20},
	departureTime: time.Date(2026, time.December, 19, 12, 0, 0, 0, time.UTC),
	weather:       pricing.WeatherData{Condition: pricing.HeavyRain, WindSpeed: 10},
	trafficLevel:  3,
	lat:           55.751244,
	lng:           37.618423,
}

func main() {
	input, err := parseFlags(os.Args[1:])

	if errors.Is(err, flag.ErrHelp) {
		return
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}

	calculator := pricing.PriceCalculator{
		TrafficClient: &fixedTrafficClient{level: input.trafficLevel},
	}

	price, err := calculator.CalculatePrice(
		input.trip,
		input.departureTime,
		input.weather,
		input.lat,
		input.lng,
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\nРасстояние: %g км\nВремя: %g мин\n",
			err, input.trip.Distance, input.trip.Duration)

		os.Exit(1)
	}
	fmt.Printf("Ваша цена: %.0f руб.\n", price)
}
