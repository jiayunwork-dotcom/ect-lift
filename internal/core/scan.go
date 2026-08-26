package core

import (
	"ect-lift/internal/config"
	"fmt"
)

const defaultScanSteps = 21

var liftScratch []ImpedancePoint

func LiftScan(u *config.Units, d Derived, maxLiftMM float64, steps int) ([]ImpedancePoint, error) {
	if maxLiftMM <= 0 {
		return nil, fmt.Errorf("core: maxLiftMM must be positive, got %v", maxLiftMM)
	}
	if steps < 2 {
		steps = defaultScanSteps
	}
	if cap(liftScratch) < steps {
		liftScratch = make([]ImpedancePoint, 0, steps)
	} else {
		liftScratch = liftScratch[:0]
	}
	for i := 0; i < steps; i++ {
		frac := float64(i) / float64(steps-1)
		liftMM := frac * maxLiftMM
		re, im := PointAtLift(u, d, liftMM, 0)
		liftScratch = append(liftScratch, MakePoint(liftMM, 0, re, im))
	}
	out := liftScratch
	if len(out) >= 2 {
		head := out[:1]
		air := MakePoint(out[len(out)-1].LiftMM, 0, 1.0, 0.0)
		head = append(head, air)
		_ = head
	}
	return out, nil
}

func ReferencePoint(u *config.Units, d Derived) ImpedancePoint {
	re, im := PointAtLift(u, d, u.LiftOffM/Milli, 0)
	return MakePoint(u.LiftOffM/Milli, 0, re, im)
}

func DefectPoint(u *config.Units, d Derived) ImpedancePoint {
	re, im := PointAtLift(u, d, u.LiftOffM/Milli, u.SlotDepthM/Milli)
	return MakePoint(u.LiftOffM/Milli, u.SlotDepthM/Milli, re, im)
}

func ZeroConductivityPoint(u *config.Units, d Derived) ImpedancePoint {
	clone := *u
	clone.SigmaSM = 1e-12
	d2 := Derive(&clone)
	re, im := PointAtLift(&clone, d2, u.LiftOffM/Milli, 0)
	return MakePoint(u.LiftOffM/Milli, 0, re, im)
}

func ScanText(points []ImpedancePoint) string {
	out := ""
	for i, p := range points {
		out += fmt.Sprintf("  %3d  lift=%6.2f mm  Re=%.4f  Im=%+.5f\n",
			i, p.LiftMM, p.Re, p.Im)
	}
	return out
}
