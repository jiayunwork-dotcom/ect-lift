package sweep

import (
	"math"
	"testing"

	"ect-lift/internal/config"
)

func sampleCase() *config.Case {
	return &config.Case{
		Name: "sweep-test",
		Coil: config.Coil{
			FrequencyHz:    1e6,
			LiftOffMM:      1.0,
			RadiusMM:       8.0,
			L0H:            2e-4,
			K0:             0.35,
			CouplingCharMM: 2.0,
		},
		Material: config.Material{
			ConductivitySM:       3.5e7,
			RelativePermeability: 1.0,
			ThicknessMM:          3.0,
		},
	}
}

func TestFrequencySweepDecreasingSkinDepth(t *testing.T) {
	c := sampleCase()
	s, err := FrequencySweep(c, 1e5, 1e7, 11)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Points) != 11 {
		t.Fatalf("points=%d", len(s.Points))
	}
	if s.Points[0].SkinDepthMM <= s.Points[len(s.Points)-1].SkinDepthMM {
		t.Fatalf("skin depth should decrease with frequency")
	}
}

func TestSkinDepthRatioAcrossSweep(t *testing.T) {
	c := sampleCase()
	s, err := FrequencySweep(c, 1e6, 4e6, 3)
	if err != nil {
		t.Fatal(err)
	}
	ratio, err := SkinDepthRatio(s)
	if err != nil {
		t.Fatal(err)
	}
	want := 1.0 / math.Sqrt(4.0)
	if math.Abs(ratio-want) > 1e-6 {
		t.Fatalf("ratio=%v want=%v", ratio, want)
	}
}

func TestLiftSweepMonotonicTowardAir(t *testing.T) {
	c := sampleCase()
	s, err := RunLiftSweep(c, 5.0, 21)
	if err != nil {
		t.Fatal(err)
	}
	if !LiftMonotonic(s) {
		t.Fatal("distance to air should not increase along lift sweep")
	}
}

func TestLiftGradientSign(t *testing.T) {
	c := sampleCase()
	g, err := LiftGradient(c, 1.0, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	if g.DReDLift >= 0 {
		t.Fatalf("dRe/dLift=%v expected negative toward air", g.DReDLift)
	}
}
