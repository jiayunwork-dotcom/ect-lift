package core

import (
	"ect-lift/internal/config"
	"math"
)

type Secondary struct {
	R2 float64

	L2 float64

	X float64
}

const bandWidthFactor = 0.125

func baseSecondary(u *config.Units, d Derived) Secondary {
	r := u.RadiusM
	w := r * bandWidthFactor
	tEff := d.EffectiveThickness(0)

	area := tEff * w
	r2 := (2.0 * math.Pi * r) / (u.SigmaSM * area)

	ratio := 8.0 * r / w
	logTerm := math.Log(ratio) - 2.0
	l2 := Mu0 * r * logTerm

	x := (d.Omega * l2) / r2
	return Secondary{R2: r2, L2: l2, X: x}
}

func SecondaryAtLift(u *config.Units, d Derived, liftM float64) Secondary {
	base := baseSecondary(u, d)
	decay := math.Exp(-liftM / (3.0 * d.CharLiftM))
	x := base.X * decay
	return Secondary{R2: base.R2, L2: base.L2, X: x}
}

func SecondaryWithDefect(u *config.Units, d Derived, liftM, slotM float64) Secondary {
	s := SecondaryAtLift(u, d, liftM)
	factor := DefectResistanceFactor(slotM, d.ThicknessM)
	return Secondary{R2: s.R2 * factor, L2: s.L2, X: s.X / factor}
}

func SecondaryRatio(a, b Secondary) float64 {
	if b.X == 0 {
		return math.Inf(1)
	}
	return a.X / b.X
}
