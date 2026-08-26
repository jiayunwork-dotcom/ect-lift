package core

import (
	"fmt"
	"math"
)

type Result struct {
	LiftMM float64

	SlotMM float64

	Re float64
	Im float64

	SkinDepthM float64

	Coupling float64

	X float64
}

func Compute(m *Model) Result {
	return ComputeAt(m, m.Units.LiftOffM, m.Units.SlotDepthM)
}

func ComputeAt(m *Model, liftM, slotM float64) Result {
	u := m.Units
	d := m.D
	k := CouplingAt(liftM, d.CharLiftM, u.K0)
	sec := SecondaryWithDefect(u, d, liftM, slotM)
	re, im := NormalizedImpedance(k, sec.X)
	return Result{
		LiftMM:     liftM / Milli,
		SlotMM:     slotM / Milli,
		Re:         re,
		Im:         im,
		SkinDepthM: d.SkinDepthM,
		Coupling:   k,
		X:          sec.X,
	}
}

func (r Result) DistanceToAir() float64 {
	return DistanceToAir(r.Re, r.Im)
}

func (r Result) NearAir(tol float64) bool {
	return r.DistanceToAir() <= tol
}

func (r Result) String() string {
	return fmt.Sprintf("lift=%.2fmm slot=%.2fmm Re=%.6f Im=%+.6f delta=%.4e m k=%.4f x=%.3f",
		r.LiftMM, r.SlotMM, r.Re, r.Im, r.SkinDepthM, r.Coupling, r.X)
}

func (r Result) PhaseDeg() float64 {
	return RadToDeg(math.Atan2(r.Im, r.Re))
}

func (r Result) Magnitude() float64 {
	return math.Hypot(r.Re, r.Im)
}
