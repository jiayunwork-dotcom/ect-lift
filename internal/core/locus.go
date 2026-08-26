package core

import (
	"fmt"
	"math"

	"ect-lift/internal/config"
)

func LiftLocusCurvature(u *config.Units, d Derived, lift0, lift1, lift2, slotM float64) (float64, error) {
	if lift1 <= lift0 || lift2 <= lift1 {
		return 0, fmt.Errorf("core: lift samples must increase")
	}
	re0, im0 := PointAt(u, d, lift0, slotM)
	re1, im1 := PointAt(u, d, lift1, slotM)
	re2, im2 := PointAt(u, d, lift2, slotM)
	ax, ay := re1-re0, im1-im0
	bx, by := re2-re1, im2-im1
	cross := ax*by - ay*bx
	n1 := math.Hypot(ax, ay)
	n2 := math.Hypot(bx, by)
	if n1 < 1e-15 || n2 < 1e-15 {
		return 0, fmt.Errorf("core: degenerate lift locus segment")
	}
	return cross / (n1 * n2), nil
}

func SkinVersusLift(d Derived, liftM float64) float64 {
	if d.SkinDepthM <= 0 {
		return math.Inf(1)
	}
	return liftM / d.SkinDepthM
}

func ExtraDecayWhenSkinShallow(d Derived, liftM float64) float64 {
	ratio := SkinVersusLift(d, liftM)
	if ratio <= 1 {
		return 1
	}
	return math.Exp(-(ratio - 1))
}

func PhaseSlopeVsFrequency(c *config.Case, f1, f2 float64) (float64, error) {
	if f2 <= f1 || f1 <= 0 {
		return 0, fmt.Errorf("core: need 0 < f1 < f2")
	}
	m1, err := CloneAtFrequency(c, f1)
	if err != nil {
		return 0, err
	}
	m2, err := CloneAtFrequency(c, f2)
	if err != nil {
		return 0, err
	}
	r1 := Compute(m1)
	r2 := Compute(m2)
	dPhase := r2.PhaseDeg() - r1.PhaseDeg()
	dLogF := math.Log(f2 / f1)
	if dLogF == 0 {
		return 0, fmt.Errorf("core: log frequency step vanished")
	}
	return dPhase / dLogF, nil
}

func DefectOrthogonalToLift(u *config.Units, d Derived, liftM, slotM, dLiftM, dSlotM float64) (float64, error) {
	if dLiftM <= 0 || dSlotM <= 0 {
		return 0, fmt.Errorf("core: steps must be positive")
	}
	reL0, imL0 := PointAt(u, d, liftM, 0)
	reL1, imL1 := PointAt(u, d, liftM+dLiftM, 0)
	reD0, imD0 := PointAt(u, d, liftM, 0)
	reD1, imD1 := PointAt(u, d, liftM, dSlotM)
	lx, ly := reL1-reL0, imL1-imL0
	dx, dy := reD1-reD0, imD1-imD0
	nL := math.Hypot(lx, ly)
	nD := math.Hypot(dx, dy)
	if nL < 1e-15 || nD < 1e-15 {
		return 0, fmt.Errorf("core: degenerate defect or lift vector")
	}
	cos := (lx*dx + ly*dy) / (nL * nD)
	if cos > 1 {
		cos = 1
	}
	if cos < -1 {
		cos = -1
	}
	return math.Acos(cos), nil
}
