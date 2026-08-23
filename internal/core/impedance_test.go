package core

import (
	"testing"
)

func TestImpedanceLiftTowardAirPoint(t *testing.T) {
	m, err := Build(alCase(1.0))
	if err != nil {
		t.Fatalf("Build() = %v, want nil", err)
	}
	u := m.Units
	d := m.D

	re0, im0 := PointAtLift(u, d, 0, 0)
	re1, im1 := PointAtLift(u, d, 1, 0)
	re4, im4 := PointAtLift(u, d, 4, 0)

	dist0 := DistanceToAir(re0, im0)
	dist1 := DistanceToAir(re1, im1)
	dist4 := DistanceToAir(re4, im4)

	if !(dist0 > dist1 && dist1 > dist4) {
		t.Errorf("distances to air not decreasing: %.6f -> %.6f -> %.6f", dist0, dist1, dist4)
	}
	if dist4 >= 1e-2 {
		t.Errorf("distance to air at 4mm lift = %.6f, want close to air", dist4)
	}

	// Coupling must strictly decrease with lift.
	k0 := CouplingAt(0, d.CharLiftM, u.K0)
	k1 := CouplingAt(1*Milli, d.CharLiftM, u.K0)
	if !(k0 > k1) {
		t.Errorf("coupling not decreasing: k(0)=%.6f, k(1mm)=%.6f", k0, k1)
	}
}

func TestImpedanceZeroConductivityNearAir(t *testing.T) {
	m, err := Build(alCase(1.0))
	if err != nil {
		t.Fatalf("Build() = %v, want nil", err)
	}
	p := ZeroConductivityPoint(m.Units, m.D)
	dist := p.DistanceToAirPoint()
	if dist > 1e-3 {
		t.Errorf("sigma->0 point (%+.4f, %+.4f) distance to air = %.3e, want < 1e-3", p.Re, p.Im, dist)
	}
}

func TestImpedanceAirPointExact(t *testing.T) {
	re, im := NormalizedImpedance(0, 1.0)
	if re != AirRe {
		t.Errorf("Re(k=0) = %v, want %v", re, AirRe)
	}
	if im != AirIm {
		t.Errorf("Im(k=0) = %v, want %v", im, AirIm)
	}
}

func TestDefectResistanceFactor(t *testing.T) {
	if got := DefectResistanceFactor(0, 3e-3); got != 1.0 {
		t.Errorf("factor(slot=0) = %v, want 1.0", got)
	}
	// Slot of half the thickness doubles resistance.
	if got := DefectResistanceFactor(1.5e-3, 3e-3); mathAbs(got-2.0) > 1e-9 {
		t.Errorf("factor(slot=t/2) = %v, want 2.0", got)
	}
	// A through-slot is clamped to the maximum factor.
	if got := DefectResistanceFactor(3e-3, 3e-3); got != maxDefectFactor {
		t.Errorf("factor(through-slot) = %v, want %v", got, maxDefectFactor)
	}
}

func mathAbs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
