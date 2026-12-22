package main

import (
	"errors"
	"flag"
	"strings"
	"testing"
	"time"

	"github.com/EXE1S10R/yandex-taxi-pricing/internal/pricing"
)

type testCase struct {
	name        string
	args        []string
	want        tripInput
	wantErr     error
	errContains string // Для ошибок пакета flag без отдельной переменной ошибки.
}

func TestParseFlags(t *testing.T) {
	custom := demoInput
	custom.trip.Distance = 15
	custom.trip.Duration = 30
	custom.trafficLevel = 7
	custom.weather.Condition = pricing.Snow
	custom.weather.WindSpeed = 20

	minimum := demoInput
	minimum.trafficLevel = 1
	minimum.weather.WindSpeed = 0

	maximum := demoInput
	maximum.trafficLevel = 10
	maximum.weather.WindSpeed = 30

	fractional := demoInput
	fractional.trip = pricing.TripParameters{Distance: 12.5, Duration: 19.75}

	clearWeather := demoInput
	clearWeather.weather.Condition = pricing.Clear
	rain := demoInput
	rain.weather.Condition = pricing.Rain
	heavyRain := demoInput
	heavyRain.weather.Condition = pricing.HeavyRain

	morning := demoInput
	morning.departureTime = time.Date(2026, time.December, 21, 8, 5, 9, 0, time.UTC)

	testCases := []testCase{
		{
			name:    "Defaults",
			args:    nil,
			want:    demoInput,
			wantErr: nil,
		},
		{
			name: "Custom trip with snow",
			args: []string{
				"--distance", "15",
				"--duration", "30",
				"--traffic", "7",
				"--weather", "snow",
				"--wind", "20",
			},
			want:    custom,
			wantErr: nil,
		},
		{
			name: "Minimum traffic and wind",
			args: []string{"--traffic", "1", "--wind", "0"},
			want: minimum,
		},
		{
			name: "Maximum traffic and wind",
			args: []string{"--traffic", "10", "--wind", "30"},
			want: maximum,
		},
		{
			name: "Fractional distance and duration",
			args: []string{"--distance=12.5", "--duration=19.75"},
			want: fractional,
		},
		{
			name: "Clear weather",
			args: []string{"--weather", "clear"},
			want: clearWeather,
		},
		{
			name: "Rain",
			args: []string{"--weather", "rain"},
			want: rain,
		},
		{
			name: "Heavy rain overrides previous weather",
			args: []string{"--weather", "snow", "--weather", "heavy-rain"},
			want: heavyRain,
		},
		{
			name: "Departure time in UTC",
			args: []string{"--time", "2026.12.21.08.05.09"},
			want: morning,
		},
		{
			name:    "Traffic below minimum",
			args:    []string{"--traffic", "0"},
			wantErr: ErrTrafficMetrics,
		},
		{
			name:    "Traffic above maximum",
			args:    []string{"--traffic", "11"},
			wantErr: ErrTrafficMetrics,
		},
		{
			name:    "Negative wind",
			args:    []string{"--wind", "-1"},
			wantErr: ErrWindMetrics,
		},
		{
			name:    "Wind above maximum",
			args:    []string{"--wind", "31"},
			wantErr: ErrWindMetrics,
		},
		{
			name:    "Invalid time format",
			args:    []string{"--time", "abc"},
			wantErr: ErrTimeMetrics,
		},
		{
			name:    "Invalid calendar date",
			args:    []string{"--time", "2026.02.29.12.00.00"},
			wantErr: ErrTimeMetrics,
		},
		{
			name:        "Unknown weather",
			args:        []string{"--weather", "fog"},
			errContains: "fog",
		},
		{
			name:        "Non-numeric distance",
			args:        []string{"--distance", "abc"},
			errContains: "distance",
		},
		{
			name:        "Missing wind value",
			args:        []string{"--wind"},
			errContains: "wind",
		},
		{
			name:        "Unknown flag",
			args:        []string{"--unknown"},
			errContains: "unknown",
		},
		{
			name:    "Help",
			args:    []string{"--help"},
			wantErr: flag.ErrHelp,
		},
		{
			name:    "NaN distance",
			args:    []string{"--distance", "NaN"},
			wantErr: ErrNonFiniteMetrics,
		},
		{
			name:    "NaN duration",
			args:    []string{"--duration", "NaN"},
			wantErr: ErrNonFiniteMetrics,
		},
		{
			name:    "Inf distance",
			args:    []string{"--distance", "Inf"},
			wantErr: ErrNonFiniteMetrics,
		},
		{
			name:    "Inf duration",
			args:    []string{"--duration", "-Inf"},
			wantErr: ErrNonFiniteMetrics,
		},
		{
			name:    "Extra argument before flags",
			args:    []string{"hello", "--distance", "55"},
			wantErr: ErrUnexpectedArg,
		},
		{
			name:    "Extra argument after flags",
			args:    []string{"--distance", "55", "hello"},
			wantErr: ErrUnexpectedArg,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotValue, gotErr := parseFlags(tc.args)

			if tc.errContains != "" {
				if gotErr == nil || !strings.Contains(gotErr.Error(), tc.errContains) {
					t.Fatalf("получена ошибка %v, ожидалась ошибка с текстом %q", gotErr, tc.errContains)
				}
			} else if !errors.Is(gotErr, tc.wantErr) {
				t.Fatalf("получена ошибка %v, ожидалась %v", gotErr, tc.wantErr)
			}

			if gotValue != tc.want {
				t.Errorf("получено %+v, ожидалось %+v", gotValue, tc.want)
			}
		})
	}
}
