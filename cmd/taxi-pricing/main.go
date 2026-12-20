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
	distance := flag.Float64("distance", demoInput.trip.Distance, "Расстояние поездки в километрах")
	duration := flag.Float64("duration", demoInput.trip.Duration, "Продолжительность поездки в минутах")
	traffic := flag.Int("traffic", demoInput.trafficLevel, "Уровень трафика 1-10 баллов")

	flag.Parse()

	if *traffic < 1 || *traffic > 10 {
		fmt.Fprintf(os.Stderr,
			"Ошибка: \"Значение трафика лежит вне диапазона 1-10\"\nПолучено: %d\n", *traffic)

		os.Exit(1)
	}

	trip := pricing.TripParameters{
		Duration: *duration,
		Distance: *distance,
	}

	calculator := pricing.PriceCalculator{
		TrafficClient: &fixedTrafficClient{level: *traffic},
	}

	price, err := calculator.CalculatePrice(
		trip,
		demoInput.departureTime,
		demoInput.weather,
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
