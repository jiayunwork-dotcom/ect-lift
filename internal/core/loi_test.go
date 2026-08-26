package core

import (
	"math"
	"testing"

	"ect-lift/internal/config"
)

func kernelCase() *config.Case {
	return &config.Case{
		Name: "kernel",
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
		Defect: config.Defect{SlotDepthMM: 0.8},
	}
}

func TestMixAlphaNullsLiftGradient(t *testing.T) {
	c := kernelCase()
	low, high, err := TwoFrequencyPair(c, 2)
	if err != nil {
		t.Fatal(err)
	}
	u := low.Units
	mix, err := MixAlphaForLiftNull(low, high, u.LiftOffM, 0, 0.05*Milli)
	if err != nil {
		t.Fatal(err)
	}
	resid, err := MixedLiftResidual(low, high, u.LiftOffM, 0, mix, 0.05*Milli)
	if err != nil {
		t.Fatal(err)
	}
	dRe, dIm, err := LiftGradient(low, u.LiftOffM, 0, 0.05*Milli)
	if err != nil {
		t.Fatal(err)
	}
	raw := math.Hypot(dRe, dIm)
	if resid >= raw*0.2 {
		t.Fatalf("mixed lift residual %g not below 20%% of raw %g (alpha=%g)", resid, raw, mix.Alpha)
	}
}

func TestMixedStillSeesDefect(t *testing.T) {
	c := kernelCase()
	low, high, err := TwoFrequencyPair(c, 2)
	if err != nil {
		t.Fatal(err)
	}
	u := low.Units
	mix, err := MixAlphaForLiftNull(low, high, u.LiftOffM, 0, 0.05*Milli)
	if err != nil {
		t.Fatal(err)
	}
	re0, im0 := MixedPoint(low, high, u.LiftOffM, 0, mix)
	re1, im1 := MixedPoint(low, high, u.LiftOffM, u.SlotDepthM, mix)
	if math.Hypot(re1-re0, im1-im0) < 1e-9 {
		t.Fatal("mixed channel lost the defect displacement")
	}
}

func TestSkinVersusLiftAndCurvature(t *testing.T) {
	m, err := Build(kernelCase())
	if err != nil {
		t.Fatal(err)
	}
	ratio := SkinVersusLift(m.D, m.Units.LiftOffM)
	if ratio <= 0 {
		t.Fatalf("lift/δ = %g", ratio)
	}
	k, err := LiftLocusCurvature(m.Units, m.D, 0.2*Milli, 1.0*Milli, 2.0*Milli, 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.IsNaN(k) {
		t.Fatal("curvature NaN")
	}
}

func TestDefectOrthogonalToLift(t *testing.T) {
	m, err := Build(kernelCase())
	if err != nil {
		t.Fatal(err)
	}
	ang, err := DefectOrthogonalToLift(m.Units, m.D, m.Units.LiftOffM, m.Units.SlotDepthM, 0.2*Milli, 0.2*Milli)
	if err != nil {
		t.Fatal(err)
	}
	if ang < 0.2 {
		t.Fatalf("defect/lift angle %g rad too small", ang)
	}
}

func TestPhaseSlopeVsFrequency(t *testing.T) {
	s, err := PhaseSlopeVsFrequency(kernelCase(), 5e5, 2e6)
	if err != nil {
		t.Fatal(err)
	}
	if math.IsNaN(s) {
		t.Fatal("phase slope NaN")
	}
}
