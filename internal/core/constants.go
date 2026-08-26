package core

import "math"

const (
	Mu0 = 4.0 * math.Pi * 1e-7

	E = 2.718281828459045
)

const Milli = 1e-3

func DegToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func RadToDeg(rad float64) float64 {
	return rad * 180.0 / math.Pi
}

func Clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
