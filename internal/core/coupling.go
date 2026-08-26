package core

import "math"

func CouplingAt(liftM, charLiftM, k0 float64) float64 {
	if charLiftM <= 0 {
		return 0
	}
	return k0 * math.Exp(-liftM/charLiftM)
}

func CouplingAtLiftMM(liftMM, charMM, k0 float64) float64 {
	return CouplingAt(liftMM*Milli, charMM*Milli, k0)
}

func CouplingSensitivity(k, charLiftM float64) float64 {
	return -k / charLiftM
}

func CouplingStep(k, deltaLiftM, charLiftM float64) float64 {
	return k * math.Exp(-deltaLiftM/charLiftM)
}
