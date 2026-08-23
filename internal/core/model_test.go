package core

import (
	"math"
	"testing"
)

func TestModelDerivedParams(t *testing.T) {
	m, err := Build(alCase(1.0))
	if err != nil {
		t.Fatalf("Build() = %v, want nil", err)
	}
	d := m.D

	wantOmega := 2 * math.Pi * testF
	if math.Abs(d.Omega-wantOmega) > 1e-9 {
		t.Errorf("Omega = %v, want %v", d.Omega, wantOmega)
	}
	wantMu := Mu0
	if math.Abs(d.Mu-wantMu) > 1e-15 {
		t.Errorf("Mu = %v, want %v", d.Mu, wantMu)
	}
	wantDelta := math.Sqrt(2.0 / (wantOmega * wantMu * alSigma))
	if math.Abs(d.SkinDepthM-wantDelta) > wantDelta*1e-12 {
		t.Errorf("SkinDepthM = %v, want %v", d.SkinDepthM, wantDelta)
	}
}

func TestModelRejectsInvalidCase(t *testing.T) {
	c := alCase(1.0)
	c.Coil.FrequencyHz = 0
	if _, err := Build(c); err == nil {
		t.Error("Build() = nil, want error for zero frequency")
	}
}

func TestModelEffectiveThickness(t *testing.T) {
	m, err := Build(alCase(1.0))
	if err != nil {
		t.Fatalf("Build() = %v, want nil", err)
	}
	d := m.D

	// Skin depth (0.085mm) is much thinner than the 3mm plate.
	if got := d.EffectiveThickness(0); got != d.SkinDepthM {
		t.Errorf("EffectiveThickness(0) = %v, want skin depth %v", got, d.SkinDepthM)
	}
	// A slot consuming the plate leaves nothing.
	if got := d.EffectiveThickness(d.ThicknessM); got != 0 {
		t.Errorf("EffectiveThickness(plate) = %v, want 0", got)
	}
}

func TestSecondaryParameterSign(t *testing.T) {
	m, err := Build(alCase(1.0))
	if err != nil {
		t.Fatalf("Build() = %v, want nil", err)
	}
	s := SecondaryAtLift(m.Units, m.D, m.Units.LiftOffM)
	if s.R2 <= 0 || s.L2 <= 0 || s.X <= 0 {
		t.Errorf("secondary params must be positive: R2=%v L2=%v X=%v", s.R2, s.L2, s.X)
	}
	if got := math.IsNaN(s.X); got {
		t.Errorf("X is NaN, want finite")
	}
}
