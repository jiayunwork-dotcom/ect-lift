package core

import (
	"math"
	"testing"

	"ect-lift/internal/config"
)

const (
	alSigma = 3.5e7
	testF   = 1e6
)

func alCase(liftMM float64) *config.Case {
	return &config.Case{
		Name: "al",
		Coil: config.Coil{
			FrequencyHz:    testF,
			LiftOffMM:      liftMM,
			RadiusMM:       8.0,
			L0H:            2e-4,
			K0:             0.35,
			CouplingCharMM: 2.0,
		},
		Material: config.Material{
			ConductivitySM:       alSigma,
			RelativePermeability: 1.0,
			ThicknessMM:          3.0,
		},
		Defect: config.Defect{SlotDepthMM: 0.8},
	}
}

func TestSkinDepthFrequencyDoubling(t *testing.T) {
	omega1 := AngularFrequency(testF)
	mu := Permeability(1.0)
	d1 := SkinDepth(omega1, mu, alSigma)
	omega2 := AngularFrequency(2 * testF)
	d2 := SkinDepth(omega2, mu, alSigma)

	want := SkinDepthRatioOnFrequencyDouble()
	got := d2 / d1
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("delta(2f)/delta(f) = %.9f, want %.9f (1/sqrt2)", got, want)
	}
	// The absolute value must match delta = sqrt(2/(omega*mu*sigma)).
	expected := math.Sqrt(2.0 / (omega1 * mu * alSigma))
	if math.Abs(d1-expected) > expected*1e-12 {
		t.Errorf("delta(f) = %.6e, want %.6e", d1, expected)
	}
}

func TestSkinDepthScalesWithConductivity(t *testing.T) {
	omega := AngularFrequency(testF)
	mu := Permeability(1.0)
	d1 := SkinDepth(omega, mu, alSigma)
	d4 := SkinDepth(omega, mu, 4*alSigma)

	want := 0.5
	got := d4 / d1
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("delta(4sigma)/delta(sigma) = %.9f, want %.9f", got, want)
	}
}

func TestSkinDepthInvalidParams(t *testing.T) {
	omega := AngularFrequency(testF)
	mu := Permeability(1.0)
	if got := SkinDepth(0, mu, alSigma); !math.IsInf(got, 1) {
		t.Errorf("SkinDepth(omega=0) = %v, want +Inf", got)
	}
	if got := SkinDepth(omega, mu, 0); !math.IsInf(got, 1) {
		t.Errorf("SkinDepth(sigma=0) = %v, want +Inf", got)
	}
}
