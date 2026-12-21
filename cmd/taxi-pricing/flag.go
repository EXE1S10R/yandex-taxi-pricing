package main

import (
	"errors"
	"flag"
	"time"

	"github.com/EXE1S10R/yandex-taxi-pricing/internal/pricing"
)

var (
	ErrTrafficMetrics = errors.New("Значение трафика лежит вне пределов 1-10")
	ErrWindMetrics    = errors.New("Значение скорости ветра лежит вне пределов 0-30")
	ErrTimeMetrics    = errors.New("Неверный формат времени")
)

const timeLayout = "2006.01.02.15.04.05"

func parseFlags(args []string) (tripInput, error) {
	input := demoInput

	fs := flag.NewFlagSet("taxi-pricing", flag.ContinueOnError)

	distance := fs.Float64("distance", demoInput.trip.Distance,
		"Расстояние поездки в километрах")
	duration := fs.Float64("duration", demoInput.trip.Duration,
		"Продолжительность поездки в минутах")
	traffic := fs.Int("traffic", demoInput.trafficLevel,
		"Уровень трафика 1-10 баллов")
	wind := fs.Int("wind", demoInput.weather.WindSpeed,
		"Скорость ветра 0-30 м/с")
	fs.Func("weather", "Погода: clear, rain, heavy-rain, snow",
		func(value string) error {
			switch value {
			case "clear":
				input.weather.Condition = pricing.Clear
			case "rain":
				input.weather.Condition = pricing.Rain
			case "heavy-rain":
				input.weather.Condition = pricing.HeavyRain
			case "snow":
				input.weather.Condition = pricing.Snow
			default:
				return errors.New("неизвестная погода " + value)
			}

			return nil
		})
	timeText := fs.String("time", demoInput.departureTime.Format(timeLayout),
		"Время отправления, например 2026.12.21.15.30.00 (UTC)")

	if err := fs.Parse(args); err != nil {
		return tripInput{}, err
	}

	timeInput, err := time.Parse(timeLayout, *timeText)

	if err != nil {
		return tripInput{}, ErrTimeMetrics
	}
	if *traffic < 1 || *traffic > 10 {
		return tripInput{}, ErrTrafficMetrics
	}
	if *wind < 0 || *wind > 30 {
		return tripInput{}, ErrWindMetrics
	}

	input.trip.Distance = *distance
	input.trip.Duration = *duration
	input.trafficLevel = *traffic
	input.weather.WindSpeed = *wind
	input.departureTime = timeInput

	return input, nil
}
