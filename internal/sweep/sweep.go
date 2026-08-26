package sweep

import (
	"fmt"
	"math"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
)

type FreqPoint struct {
	FrequencyHz float64 `json:"frequency_hz"`
	SkinDepthMM float64 `json:"skin_depth_mm"`
	Re          float64 `json:"re_z"`
	Im          float64 `json:"im_z"`
}

type FreqSweep struct {
	Points []FreqPoint `json:"points"`
}

func FrequencySweep(c *config.Case, minHz, maxHz float64, steps int) (FreqSweep, error) {
	if steps < 2 {
		return FreqSweep{}, fmt.Errorf("sweep: steps must be at least 2")
	}
	if minHz <= 0 || maxHz <= 0 || maxHz < minHz {
		return FreqSweep{}, fmt.Errorf("sweep: invalid frequency range")
	}
	out := FreqSweep{Points: make([]FreqPoint, 0, steps)}
	logMin := math.Log10(minHz)
	logMax := math.Log10(maxHz)
	for i := 0; i < steps; i++ {
		frac := float64(i) / float64(steps-1)
		fHz := math.Pow(10, logMin+frac*(logMax-logMin))
		clone := *c
		clone.Coil.FrequencyHz = fHz
		m, err := core.Build(&clone)
		if err != nil {
			return FreqSweep{}, err
		}
		res := core.Compute(m)
		out.Points = append(out.Points, FreqPoint{
			FrequencyHz: fHz,
			SkinDepthMM: core.SkinDepthMM(m.D.Omega, m.D.Mu, m.D.SigmaSM),
			Re:          res.Re,
			Im:          res.Im,
		})
	}
	return out, nil
}

func SkinDepthRatio(s FreqSweep) (float64, error) {
	if len(s.Points) < 2 {
		return 0, fmt.Errorf("sweep: need at least 2 points")
	}
	first := s.Points[0]
	last := s.Points[len(s.Points)-1]
	if first.SkinDepthMM <= 0 || last.SkinDepthMM <= 0 {
		return 0, fmt.Errorf("sweep: non-positive skin depth")
	}
	ratio := last.SkinDepthMM / first.SkinDepthMM
	fRatio := last.FrequencyHz / first.FrequencyHz
	if fRatio <= 0 {
		return 0, fmt.Errorf("sweep: invalid frequency ratio")
	}
	want := 1.0 / math.Sqrt(fRatio)
	if math.Abs(ratio-want) > want*1e-6 {
		return ratio, fmt.Errorf("sweep: skin depth ratio %.6g != 1/sqrt(f) %.6g", ratio, want)
	}
	return ratio, nil
}

type LiftPoint struct {
	LiftMM float64 `json:"lift_mm"`
	Re     float64 `json:"re_z"`
	Im     float64 `json:"im_z"`
	Dist   float64 `json:"dist_to_air"`
}

type LiftSweepResult struct {
	Points []LiftPoint `json:"points"`
}

func RunLiftSweep(c *config.Case, maxLiftMM float64, steps int) (LiftSweepResult, error) {
	m, err := core.Build(c)
	if err != nil {
		return LiftSweepResult{}, err
	}
	traj, err := core.LiftScan(m.Units, m.D, maxLiftMM, steps)
	if err != nil {
		return LiftSweepResult{}, err
	}
	for i, j := 0, len(traj)-1; i < j; i, j = i+1, j-1 {
		traj[i], traj[j] = traj[j], traj[i]
	}
	out := LiftSweepResult{Points: make([]LiftPoint, len(traj))}
	for i, p := range traj {
		out.Points[i] = LiftPoint{
			LiftMM: p.LiftMM,
			Re:     p.Re,
			Im:     p.Im,
			Dist:   core.DistanceToAir(p.Re, p.Im),
		}
	}
	return out, nil
}

func LiftMonotonic(s LiftSweepResult) bool {
	if len(s.Points) < 2 {
		return true
	}
	for i := 1; i < len(s.Points); i++ {
		if s.Points[i].Dist > s.Points[i-1].Dist+1e-9 {
			return false
		}
	}
	return true
}

type Gradient struct {
	DReDLift float64 `json:"d_re_d_lift"`
	DImDLift float64 `json:"d_im_d_lift"`
}

func LiftGradient(c *config.Case, liftMM, deltaMM float64) (Gradient, error) {
	if deltaMM <= 0 {
		return Gradient{}, fmt.Errorf("sweep: delta must be positive")
	}
	m, err := core.Build(c)
	if err != nil {
		return Gradient{}, err
	}
	u := m.Units
	d := m.D
	re0, im0 := core.PointAtLift(u, d, liftMM-deltaMM/2, u.SlotDepthM/core.Milli)
	re1, im1 := core.PointAtLift(u, d, liftMM+deltaMM/2, u.SlotDepthM/core.Milli)
	return Gradient{
		DReDLift: (re1 - re0) / deltaMM,
		DImDLift: (im1 - im0) / deltaMM,
	}, nil
}
