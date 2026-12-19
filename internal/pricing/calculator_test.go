package pricing

import (
	"testing"
)

func TestCalculateBasePrice(t *testing.T) {
	type baseStructCase struct {
		trip      TripParameters
		wantValue float64
		wantErr   error
	}

	baseTestCases := []baseStructCase{
		{
			trip:      TripParameters{Distance: 5, Duration: 10},
			wantValue: 70.0,
			wantErr:   nil,
		},
		{
			trip:      TripParameters{Distance: 10, Duration: 5},
			wantValue: 110,
			wantErr:   nil,
		},
		{
			trip:      TripParameters{Distance: -21, Duration: 13},
			wantValue: 0,
			wantErr:   ErrNegativeMetrics,
		},
		{
			trip:      TripParameters{Distance: 21, Duration: -13},
			wantValue: 0,
			wantErr:   ErrNegativeMetrics,
		},
		{
			trip:      TripParameters{Distance: -21, Duration: -13},
			wantValue: 0,
			wantErr:   ErrNegativeMetrics,
		},
	}

	for _, tc := range baseTestCases {
		gotValue, gotErr := CalculateBasePrice(tc.trip)
		if gotValue != tc.wantValue || gotErr != tc.wantErr {
			t.Errorf("CalculateBasePrice() = %v, %v \nнадо %v, %v", gotValue, gotErr, tc.wantValue, tc.wantErr)
		}
	}
}
