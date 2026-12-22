package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"time"

	"github.com/EXE1S10R/yandex-taxi-pricing/internal/pricing"
)

var (
	ErrTrafficMetrics   = errors.New("уровень пробок должен быть от 1 до 10")
	ErrWindMetrics      = errors.New("скорость ветра должна быть от 0 до 30 м/с")
	ErrTimeMetrics      = errors.New("неверный формат времени, пример 2026.12.21.15.30.00")
	ErrNonFiniteMetrics = errors.New("значение должно быть конечным числом")
	ErrUnexpectedArg    = errors.New("лишний аргумент")
)

const timeLayout = "2006.01.02.15.04.05"

func parseFlags(args []string) (tripInput, error) {
	input := demoInput

	fs := flag.NewFlagSet("taxi-pricing", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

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
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(os.Stdout)
			fs.Usage()
		}

		return tripInput{}, err
	}

	if fs.NArg() > 0 {
		return tripInput{}, fmt.Errorf("%w: %q", ErrUnexpectedArg, fs.Arg(0))
	}

	timeInput, err := time.Parse(timeLayout, *timeText)

	if err != nil {
		return tripInput{}, fmt.Errorf("--time %q: %w", *timeText, ErrTimeMetrics)
	}
	if math.IsNaN(*distance) || math.IsInf(*distance, 0) {
		return tripInput{}, fmt.Errorf(
			"--distance %g: %w", *distance, ErrNonFiniteMetrics,
		)
	}
	if math.IsNaN(*duration) || math.IsInf(*duration, 0) {
		return tripInput{}, fmt.Errorf(
			"--duration %g: %w", *duration, ErrNonFiniteMetrics,
		)
	}
	if *traffic < 1 || *traffic > 10 {
		return tripInput{}, fmt.Errorf("--traffic %d: %w", *traffic, ErrTrafficMetrics)
	}
	if *wind < 0 || *wind > 30 {
		return tripInput{}, fmt.Errorf("--wind %d: %w", *wind, ErrWindMetrics)
	}

	input.trip.Distance = *distance
	input.trip.Duration = *duration
	input.trafficLevel = *traffic
	input.weather.WindSpeed = *wind
	input.departureTime = timeInput

	return input, nil
}
