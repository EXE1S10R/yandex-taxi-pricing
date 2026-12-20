package pricing

import (
	"testing"
	"time"
)

func TestCalculateBasePrice(t *testing.T) {
	type baseStructCase struct {
		name      string
		trip      TripParameters
		wantValue float64
		wantErr   error
	}

	baseTestCases := []baseStructCase{
		{
			name:      "Обычная поездка 1",
			trip:      TripParameters{Distance: 5, Duration: 10},
			wantValue: 70.0,
			wantErr:   nil,
		},
		{
			name:      "Обычная поездка 2",
			trip:      TripParameters{Distance: 10, Duration: 5},
			wantValue: 110,
			wantErr:   nil,
		},
		{
			name:      "Отрицательное расстояние",
			trip:      TripParameters{Distance: -21, Duration: 13},
			wantValue: 0,
			wantErr:   ErrNegativeMetrics,
		},
		{
			name:      "Отрицательное время",
			trip:      TripParameters{Distance: 21, Duration: -13},
			wantValue: 0,
			wantErr:   ErrNegativeMetrics,
		},
		{
			name:      "Отрицательное время и расстояние",
			trip:      TripParameters{Distance: -21, Duration: -13},
			wantValue: 0,
			wantErr:   ErrNegativeMetrics,
		},
	}

	for _, tc := range baseTestCases {
		t.Run(tc.name, func(t *testing.T) {
			gotValue, gotErr := CalculateBasePrice(tc.trip)

			if gotValue != tc.wantValue || gotErr != tc.wantErr {
				t.Errorf("CalculateBasePrice(%v) = %v, %v \nнадо %v, %v", tc.trip, gotValue, gotErr, tc.wantValue, tc.wantErr)
			}
		})
	}
}

type fixedTrafficClient struct {
	level int
}

func (c *fixedTrafficClient) GetTrafficLevel(lat, lng float64) int {
	return c.level
}
func TestCalculatePrice(t *testing.T) {
	type CalcStructCase struct {
		name                string
		trip                TripParameters
		now                 time.Time
		weather             WeatherData
		lat, lng, wantPrice float64
		wantErr             error
		level               int
	}

	baseTestCases := []CalcStructCase{
		{
			name:      "Обычная поездка",
			trip:      TripParameters{Distance: 8.5, Duration: 20},
			now:       time.Date(2026, time.December, 14, 12, 0, 0, 0, time.UTC),
			weather:   WeatherData{Condition: Clear, WindSpeed: 0},
			lat:       55.751244,
			lng:       37.618423,
			level:     1,
			wantPrice: 125,
			wantErr:   nil,
		},
		{
			name:      "Выходной, ливень и пробки",
			trip:      TripParameters{Distance: 8.5, Duration: 20},
			now:       time.Date(2026, time.December, 19, 12, 0, 0, 0, time.UTC),
			weather:   WeatherData{Condition: HeavyRain, WindSpeed: 10},
			lat:       55.751244,
			lng:       37.618423,
			level:     3,
			wantPrice: 216,
			wantErr:   nil,
		},
		{
			name:      "Отрицательное расстояние",
			trip:      TripParameters{Distance: -1, Duration: 20},
			now:       time.Date(2026, time.December, 14, 12, 0, 0, 0, time.UTC),
			weather:   WeatherData{Condition: Clear, WindSpeed: 0},
			lat:       55.751244,
			lng:       37.618423,
			level:     1,
			wantPrice: 216,
			wantErr:   ErrNegativeMetrics,
		},
		{
			name:      "Утренний тариф и округление",
			trip:      TripParameters{Distance: 8.5, Duration: 20},
			now:       time.Date(2026, time.December, 14, 8, 0, 0, 0, time.UTC),
			weather:   WeatherData{Condition: Clear, WindSpeed: 0},
			lat:       55.751244,
			lng:       37.618423,
			level:     1,
			wantPrice: 163,
			wantErr:   nil,
		},
		{
			name:      "Минимальная цена",
			trip:      TripParameters{Distance: 1, Duration: 5},
			now:       time.Date(2026, time.December, 14, 12, 0, 0, 0, time.UTC),
			weather:   WeatherData{Condition: Clear, WindSpeed: 0},
			lat:       55.751244,
			lng:       37.618423,
			level:     1,
			wantPrice: 99,
			wantErr:   nil,
		},
		{
			name:      "Максимальная цена",
			trip:      TripParameters{Distance: 2000, Duration: 10},
			now:       time.Date(2026, time.December, 14, 12, 0, 0, 0, time.UTC),
			weather:   WeatherData{Condition: Clear, WindSpeed: 0},
			lat:       55.751244,
			lng:       37.618423,
			level:     1,
			wantPrice: 20000,
			wantErr:   nil,
		},
	}

	for _, tc := range baseTestCases {
		t.Run(tc.name, func(t *testing.T) {
			calculator := PriceCalculator{
				TrafficClient: &fixedTrafficClient{level: tc.level},
			}

			gotPrice, gotErr := calculator.CalculatePrice(
				tc.trip,
				tc.now,
				tc.weather,
				tc.lat,
				tc.lng,
			)

			if gotPrice != tc.wantPrice || gotErr != tc.wantErr {
				t.Errorf("PriceCalculator(%v, %v, %v, %v, %v) = %v, %v \nнадо %v, %v",
					tc.trip, tc.now, tc.weather, tc.lat, tc.lng, gotPrice, gotErr, tc.wantPrice, tc.wantErr)
			}
		})
	}
}
