package plane

import (
	"math"
	"testing"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
)

func alCase(liftMM, slotMM float64) *config.Case {
	return &config.Case{
		Name: "al",
		Coil: config.Coil{
			FrequencyHz:    1e6,
			LiftOffMM:      liftMM,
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
		Defect: config.Defect{SlotDepthMM: slotMM},
	}
}

func buildCase(t *testing.T, liftMM, slotMM float64) *core.Model {
	t.Helper()
	m, err := core.Build(alCase(liftMM, slotMM))
	if err != nil {
		t.Fatalf("Build() = %v, want nil", err)
	}
	return m
}

func TestTrajectoryLiftArcMonotonic(t *testing.T) {
	m := buildCase(t, 1.0, 0.8)
	u := m.Units
	d := m.D

	points, err := core.LiftScan(u, d, 5.0, 21)
	if err != nil {
		t.Fatalf("LiftScan() = %v, want nil", err)
	}
	if len(points) != 21 {
		t.Fatalf("LiftScan() len = %d, want 21", len(points))
	}

	prev := points[0].DistanceToAirPoint()
	for i, p := range points[1:] {
		cur := p.DistanceToAirPoint()
		if !(cur < prev) {
			t.Errorf("point %d distance to air = %.8f, want strictly less than previous %.8f",
				i+1, cur, prev)
		}
		prev = cur
	}
	// First point has the strongest coupling; Re and Im must both fall toward air.
	if !(points[0].Re > 1.0) || !(points[len(points)-1].Re < points[0].Re) {
		t.Errorf("Re should start above air and decrease: first=%.6f last=%.6f",
			points[0].Re, points[len(points)-1].Re)
	}
	if !(points[0].Im > 0) || !(points[len(points)-1].Im < points[0].Im) {
		t.Errorf("Im should start positive and decrease: first=%.6f last=%.6f",
			points[0].Im, points[len(points)-1].Im)
	}
}

func TestAngleDefectSeparateFromLift(t *testing.T) {
	m := buildCase(t, 1.0, 0.8)
	u := m.Units
	d := m.D

	// A defect that changes only the slot depth must displace the working
	// point in a direction that is not the lift-off direction.
	traj, err := core.LiftScan(u, d, 7.0, 21)
	if err != nil {
		t.Fatalf("LiftScan() = %v, want nil", err)
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)

	angle := AngleLiftDefectDeg(traj, ref, defect)
	if angle < DefaultAngleThresholdDeg {
		t.Errorf("lift/defect angle = %.2f deg, want >= %.0f deg (defect must not be lumped into lift-off)",
			angle, DefaultAngleThresholdDeg)
	}

	// The two points must actually be different.
	if math.Hypot(defect.Re-ref.Re, defect.Im-ref.Im) < 1e-9 {
		t.Errorf("defect point equals reference point, want displacement")
	}
}

func TestAngleDeterministic(t *testing.T) {
	// Same input twice must give the same angle.
	m1 := buildCase(t, 1.0, 0.8)
	m2 := buildCase(t, 1.0, 0.8)
	a1 := angleFor(m1)
	a2 := angleFor(m2)
	if math.Abs(a1-a2) > 1e-9 {
		t.Errorf("angle not deterministic: %.12f vs %.12f", a1, a2)
	}
}

func angleFor(m *core.Model) float64 {
	u := m.Units
	d := m.D
	traj, _ := core.LiftScan(u, d, 7.0, 21)
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	return AngleLiftDefectDeg(traj, ref, defect)
}
