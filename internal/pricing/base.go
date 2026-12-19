package pricing

import (
	"errors"
)

type TripParameters struct {
	Distance float64
	Duration float64
}

const (
	pricePerKm     float64 = 10.0
	pricePerMinute float64 = 2.0
)

var (
	ErrNegativeMetrics  = errors.New("distance and duration cannot be negative")
)

func CalculateBasePrice(trip TripParameters) (float64, error) {
	switch {
	case trip.Distance < 0:
		return 0, ErrNegativeMetrics
	case trip.Duration < 0:
		return 0, ErrNegativeMetrics
	}// Обработки нулевого расстояния и времени нет,
	// потому что это означало бы что клиент отменил заказ и этим занимается другая ветка
	
	return trip.Distance*pricePerKm + trip.Duration*pricePerMinute, nil
}
