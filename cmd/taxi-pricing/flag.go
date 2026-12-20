package main

import (
	"errors"
	"flag"
	"time"

	"github.com/EXE1S10R/yandex-taxi-pricing/internal/pricing"
)

var (
	ErrTrafficMetrics error = errors.New("Значение трафика лежит вне пределов 1-10")
	ErrWindMetrics error = errors.New("Значение скорости ветра лежит вне пределов 0-30")
)

func parseFlags(args []string) (tripInput, error) {
	// Сборка CLI команд 
	fs := flag.NewFlagSet("taxi-pricing", flag.ContinueOnError)

	distance := fs.Float64("distance", demoInput.trip.Distance,
		"Расстояние поездки в километрах")
	duration := fs.Float64("duration", demoInput.trip.Duration,
		"Продолжительность поездки в минутах")
	traffic := fs.Int("traffic", demoInput.trafficLevel,
		"Уровень трафика 1-10 баллов")
	wind := fs.Int("wind", demoInput.weather.WindSpeed,
		"Скорость ветра 0-30 м/с")
	weather := fs.String("weather", string(demoInput.weather.Condition),
		"Погодные условия [Clear (0), Rain (1), HeavyRain (2), Snow (3)]")
	time := fs.String("time", demoInput.departureTime.String(), 
	"Время отправления в формате \"гг.мм.дд.чч.мин.сс\"")

	// Парсинг
	fs.Parse(args)

	// Валидация аргументов и выбрасывание ошибок
	if *traffic < 1 || *traffic > 10 {
		return tripInput{}, ErrTrafficMetrics
	}
	if *wind < 0 || *traffic > 30 {
		return tripInput{}, ErrTrafficMetrics
	}



	trip := pricing.TripParameters{
		Duration: *duration,
		Distance: *distance,
	}
}
