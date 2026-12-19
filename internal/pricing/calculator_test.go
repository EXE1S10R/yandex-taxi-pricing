package pricing

import (
	"testing"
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
