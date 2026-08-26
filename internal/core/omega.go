package core

import "math"

func AngularFrequency(f float64) float64 {
	return 2.0 * math.Pi * f
}

func FrequencyFromOmega(omega float64) float64 {
	return omega / (2.0 * math.Pi)
}

func DoubledFrequency(f float64) float64 {
	return 2.0 * f
}

func SkinDepthRatioOnFrequencyDouble() float64 {
	return 1.0 / math.Sqrt2
}
