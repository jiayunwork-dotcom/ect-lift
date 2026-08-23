package plane

import (
	"testing"
)

func TestCrossChecksAllPass(t *testing.T) {
	c := alCase(1.0, 0.8)
	results, err := RunCrossChecks(c)
	if err != nil {
		t.Fatalf("RunCrossChecks() = %v, want nil", err)
	}
	if len(results) != 5 {
		t.Fatalf("RunCrossChecks() len = %d, want 5", len(results))
	}
	for _, r := range results {
		if !r.Pass {
			t.Errorf("cross check %q failed: %s", r.Name, r.Detail)
		}
	}
}

func TestCrossChecksRejectInvalidCase(t *testing.T) {
	c := alCase(1.0, 0.8)
	c.Coil.LiftOffMM = -1
	if _, err := RunCrossChecks(c); err == nil {
		t.Error("RunCrossChecks() = nil, want error for negative lift-off")
	}
}

func TestCrossCheckFrequencyRatioExact(t *testing.T) {
	c := alCase(1.0, 0.0)
	results, err := RunCrossChecks(c)
	if err != nil {
		t.Fatalf("RunCrossChecks() = %v, want nil", err)
	}
	// The frequency-doubling rule must be exact for any valid case.
	for _, r := range results {
		if r.Name == "f×2 ⇒ δ/√2" && !r.Pass {
			t.Errorf("frequency doubling rule failed: %s", r.Detail)
		}
	}
}

func TestCrossCheckZeroSigmaIndependentOfDefect(t *testing.T) {
	c := alCase(1.0, 0.0)
	results, _ := RunCrossChecks(c)
	found := false
	for _, r := range results {
		if r.Name == "σ→0 靠近空芯" {
			found = true
			if !r.Pass {
				t.Errorf("zero-sigma rule failed: %s", r.Detail)
			}
		}
	}
	if !found {
		t.Error("zero-sigma rule missing from cross checks")
	}
}

func TestCheckResultFields(t *testing.T) {
	r := CheckResult{Name: "x", Pass: false, Detail: "detail"}
	if r.Name != "x" || r.Pass || r.Detail != "detail" {
		t.Errorf("CheckResult fields not preserved: %+v", r)
	}
}
