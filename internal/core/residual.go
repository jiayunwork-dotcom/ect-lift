package core

import (
	"fmt"
	"math"

	"ect-lift/internal/config"
)

type ResidualStats struct {
	MeanRe float64
	MeanIm float64
	MaxRe  float64
	MaxIm  float64
	Count  int
}

func ResidualsAgainstAir(points []ImpedancePoint) ResidualStats {
	var s ResidualStats
	if len(points) == 0 {
		return s
	}
	s.Count = len(points)
	for _, p := range points {
		dr := p.Re - 1.0
		s.MeanRe += dr
		s.MeanIm += p.Im
		if math.Abs(dr) > math.Abs(s.MaxRe) {
			s.MaxRe = dr
		}
		if math.Abs(p.Im) > math.Abs(s.MaxIm) {
			s.MaxIm = p.Im
		}
	}
	n := float64(s.Count)
	s.MeanRe /= n
	s.MeanIm /= n
	return s
}

func ImpedanceNorm(re, im float64) float64 {
	return math.Hypot(re, im)
}

func PhaseDeg(re, im float64) float64 {
	return RadToDeg(math.Atan2(im, re))
}

func DeltaBetween(a, b ImpedancePoint) (dRe, dIm, dist float64) {
	dRe = b.Re - a.Re
	dIm = b.Im - a.Im
	dist = math.Hypot(dRe, dIm)
	return dRe, dIm, dist
}

func SlotSweep(u *config.Units, d Derived, slotMaxMM float64, steps int) ([]ImpedancePoint, error) {
	if slotMaxMM < 0 {
		return nil, fmt.Errorf("core: slotMaxMM must be non-negative")
	}
	if steps < 2 {
		steps = defaultScanSteps
	}
	if cap(liftScratch) < steps {
		liftScratch = make([]ImpedancePoint, 0, steps)
	} else {
		liftScratch = liftScratch[:0]
	}
	liftMM := u.LiftOffM / Milli
	for i := 0; i < steps; i++ {
		frac := float64(i) / float64(steps-1)
		slotMM := frac * slotMaxMM
		re, im := PointAtLift(u, d, liftMM, slotMM)
		liftScratch = append(liftScratch, MakePoint(liftMM, slotMM, re, im))
	}
	return liftScratch, nil
}

func MonotonicTowardAir(points []ImpedancePoint) bool {
	if len(points) < 2 {
		return true
	}
	prev := DistanceToAir(points[0].Re, points[0].Im)
	for i := 1; i < len(points); i++ {
		cur := DistanceToAir(points[i].Re, points[i].Im)
		if cur > prev+1e-9 {
			return false
		}
		prev = cur
	}
	return true
}

func EffectiveCouplingRange(u *config.Units, d Derived, maxLiftMM float64, steps int) (minK, maxK float64, err error) {
	traj, err := LiftScan(u, d, maxLiftMM, steps)
	if err != nil {
		return 0, 0, err
	}
	minK = math.Inf(1)
	maxK = 0
	for _, p := range traj {
		k := CouplingAt(p.LiftMM*Milli, d.CharLiftM, u.K0)
		if k < minK {
			minK = k
		}
		if k > maxK {
			maxK = k
		}
	}
	return minK, maxK, nil
}
