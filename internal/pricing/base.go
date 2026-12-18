package pricing

type TripParameters struct {
	Distance float64
	Duration float64
}

const (
	pricePerKm     float64 = 10.0
	pricePerMinute float64 = 2.0
)

func CalculateBasePrice(trip TripParameters) float64 {
	return trip.Distance*pricePerKm + trip.Duration*pricePerMinute
}
