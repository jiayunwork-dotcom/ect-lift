package core

import "math"

func Permeability(muR float64) float64 {
	return Mu0 * muR
}

func SkinDepth(omega, mu, sigma float64) float64 {
	if omega <= 0 || mu <= 0 || sigma <= 0 {
		return math.Inf(1)
	}
	return math.Sqrt(2.0 / (omega * mu * sigma))
}

func SkinDepthMM(omega, mu, sigma float64) float64 {
	return SkinDepth(omega, mu, sigma) / Milli
}

func SkinDepthRatio(deltaA, deltaB float64) float64 {
	if deltaB == 0 {
		return math.Inf(1)
	}
	return deltaA / deltaB
}

func IsShallower(deltaA, deltaB float64) bool {
	return deltaA < deltaB
}
