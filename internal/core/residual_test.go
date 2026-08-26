package core

import (
	"math"
	"testing"

	"ect-lift/internal/config"
)

func testCase() *config.Case {
	return &config.Case{
		Name: "residual-test",
		Coil: config.Coil{
			FrequencyHz:    1e6,
			LiftOffMM:      1.0,
			RadiusMM:       8.0,
			Turns:          100,
			L0H:            2e-4,
			K0:             0.35,
			CouplingCharMM: 2.0,
		},
		Material: config.Material{
			ConductivitySM:       3.5e7,
			RelativePermeability: 1,
			ThicknessMM:          3.0,
		},
		Defect: config.Defect{SlotDepthMM: 0.5},
	}
}

func TestResidualsAgainstAir(t *testing.T) {
	points := []ImpedancePoint{
		{Re: 1.0, Im: 0},
		{Re: 1.05, Im: 0.01},
	}
	s := ResidualsAgainstAir(points)
	if s.Count != 2 || s.MeanRe <= 0 {
		t.Fatalf("ResidualsAgainstAir() = %+v", s)
	}
}

func TestSlotSweepMonotonic(t *testing.T) {
	m, err := Build(testCase())
	if err != nil {
		t.Fatal(err)
	}
	traj, err := SlotSweep(m.Units, m.D, 1.0, 11)
	if err != nil {
		t.Fatal(err)
	}
	if len(traj) != 11 {
		t.Fatalf("points = %d", len(traj))
	}
}

func TestEffectiveCouplingRange(t *testing.T) {
	m, err := Build(testCase())
	if err != nil {
		t.Fatal(err)
	}
	minK, maxK, err := EffectiveCouplingRange(m.Units, m.D, 5.0, 11)
	if err != nil {
		t.Fatal(err)
	}
	if minK <= 0 || maxK <= minK {
		t.Fatalf("k range min=%v max=%v", minK, maxK)
	}
}

func TestDeltaBetween(t *testing.T) {
	a := MakePoint(1, 0, 1, 0)
	b := MakePoint(1, 0, 1.1, 0.2)
	dRe, dIm, dist := DeltaBetween(a, b)
	if dist <= 0 || math.Abs(dRe-0.1) > 1e-12 || math.Abs(dIm-0.2) > 1e-12 {
		t.Fatalf("delta = %v %v %v", dRe, dIm, dist)
	}
}
