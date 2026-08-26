package tolerance

import (
	"testing"

	"ect-lift/internal/config"
)

func sampleCase() *config.Case {
	return &config.Case{
		Name: "tol",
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

func TestLiftSensitivity(t *testing.T) {
	r, err := LiftSensitivity(sampleCase(), 0.1)
	if err != nil {
		t.Fatalf("LiftSensitivity() = %v", err)
	}
	if len(r.Items) != 2 || MaxAbsDelta(r) <= 0 {
		t.Fatalf("report = %+v", r)
	}
	if DominantField(r) != "lift_off_mm" {
		t.Errorf("DominantField = %q", DominantField(r))
	}
}

func TestSigmaSensitivity(t *testing.T) {
	r, err := SigmaSensitivity(sampleCase(), 0.05)
	if err != nil {
		t.Fatalf("SigmaSensitivity() = %v", err)
	}
	if len(r.Items) != 2 {
		t.Fatalf("items = %d", len(r.Items))
	}
}

func TestFrequencySensitivitySkinDepth(t *testing.T) {
	r, err := FrequencySensitivity(sampleCase(), 0.1)
	if err != nil {
		t.Fatalf("FrequencySensitivity() = %v", err)
	}
	if MaxAbsDelta(r) <= 0 {
		t.Fatal("expected non-zero delta")
	}
}

func TestTextReportNonEmpty(t *testing.T) {
	r, _ := LiftSensitivity(sampleCase(), 0.05)
	txt := TextReport("tol", r)
	if len(txt) < 20 {
		t.Fatalf("TextReport() too short: %q", txt)
	}
}
