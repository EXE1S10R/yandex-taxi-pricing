package pricing

type TrafficClient interface {
	GetTrafficLevel(lat, lng float64) int
}

func GetTrafficMultiplier(trafficLevel int) float64 {
	return 1.0 + float64(trafficLevel-1)*0.1
}
