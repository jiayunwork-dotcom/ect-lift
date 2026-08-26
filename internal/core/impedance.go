package core

import (
	"ect-lift/internal/config"
	"math"
)

func NormalizedImpedance(k, x float64) (re, im float64) {
	k2 := k * k
	x2 := x * x
	den := 1.0 + x2
	return 1.0 + k2*x2/den, k2 * x / den
}

func InputImpedance(omega, l0, k float64, sec Secondary) complex128 {
	x := sec.X
	re, im := NormalizedImpedance(k, x)
	zNorm := complex(re, im)
	return zNorm * complex(0, omega*l0)
}

func PointAt(u *config.Units, d Derived, liftM, slotM float64) (re, im float64) {
	k := CouplingAt(liftM, d.CharLiftM, u.K0)
	sec := SecondaryWithDefect(u, d, liftM, slotM)
	return NormalizedImpedance(k, sec.X)
}

func PointAtLift(u *config.Units, d Derived, liftMM, slotMM float64) (re, im float64) {
	return PointAt(u, d, liftMM*Milli, slotMM*Milli)
}

func DistanceToAir(re, im float64) float64 {
	dr := re - 1.0
	return math.Hypot(dr, im)
}

func AirProximity(re, im float64) float64 {
	return DistanceToAir(re, im)
}
