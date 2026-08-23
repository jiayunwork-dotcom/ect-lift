package plane

import (
	"testing"

	"ect-lift/internal/core"
)

func TestClassifyDeviationOffline(t *testing.T) {
	m := buildCase(t, 1.0, 0.8)
	u := m.Units
	d := m.D
	traj, err := core.LiftScan(u, d, 7.0, 21)
	if err != nil {
		t.Fatalf("LiftScan() = %v, want nil", err)
	}

	// A point without a defect lies on the lift-off line by construction.
	ref := core.ReferencePoint(u, d)
	dev := DefaultClassify(ref, traj)
	if dev.IsDeviated {
		t.Errorf("reference point classified as deviated (angle %.1f deg, offset ratio %.6f), want on-line",
			dev.AngleDeg, dev.OffsetRatio)
	}

	// The defect point must be flagged as off the lift-off line.
	defect := core.DefectPoint(u, d)
	dev = DefaultClassify(defect, traj)
	if !dev.IsDeviated {
		t.Errorf("defect point classified as on-line (angle %.1f deg, offset ratio %.6f), want deviated",
			dev.AngleDeg, dev.OffsetRatio)
	}
}

func TestClassifyDeviationMidScanPoint(t *testing.T) {
	m := buildCase(t, 1.0, 0.0)
	u := m.Units
	d := m.D
	traj, err := core.LiftScan(u, d, 7.0, 21)
	if err != nil {
		t.Fatalf("LiftScan() = %v, want nil", err)
	}

	// Every scan sample is on the lift-off line by construction.
	for i, p := range traj {
		dev := DefaultClassify(p, traj)
		if dev.IsDeviated {
			t.Errorf("scan sample %d (lift %.2fmm) classified as deviated, want on-line", i, p.LiftMM)
		}
	}
}

func TestClassifyDeviationEmptyTrajectory(t *testing.T) {
	m := buildCase(t, 1.0, 0.8)
	ref := core.ReferencePoint(m.Units, m.D)
	dev := DefaultClassify(ref, nil)
	if dev.Reason == "" {
		t.Error("classify with empty trajectory should still give a reason")
	}
}
