package batch

import (
	"strings"
	"testing"

	"ect-lift/internal/config"
)

func sampleCase(name string, slot float64) *config.Case {
	return &config.Case{
		Name: name,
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
		Defect: config.Defect{SlotDepthMM: slot},
	}
}

func TestRunCasesBatch(t *testing.T) {
	cases := []*config.Case{
		sampleCase("clean", 0),
		sampleCase("slotted", 0.8),
	}
	if err := ValidateBatch(cases); err != nil {
		t.Fatalf("ValidateBatch() = %v", err)
	}
	r := RunCases(cases)
	if r.Success != 2 || r.Failed != 0 {
		t.Fatalf("RunCases() success=%d failed=%d", r.Success, r.Failed)
	}
	if len(DeviatedCases(r)) != 1 {
		t.Errorf("DeviatedCases = %v, want 1", DeviatedCases(r))
	}
}

func TestValidateBatchDuplicateName(t *testing.T) {
	cases := []*config.Case{sampleCase("dup", 0), sampleCase("dup", 0.5)}
	err := ValidateBatch(cases)
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("ValidateBatch() = %v, want duplicate error", err)
	}
}

func TestAllChecksPass(t *testing.T) {
	cases := []*config.Case{sampleCase("ok", 0.8)}
	pass, fails := AllChecksPass(cases)
	if !pass || len(fails) != 0 {
		t.Fatalf("AllChecksPass() pass=%v fails=%v", pass, fails)
	}
}

func TestTextReportFormat(t *testing.T) {
	r := RunCases([]*config.Case{sampleCase("a", 0)})
	txt := TextReport(r)
	if !strings.Contains(txt, "batch:") || !strings.Contains(txt, "OK") {
		t.Fatalf("TextReport() = %q", txt)
	}
}
