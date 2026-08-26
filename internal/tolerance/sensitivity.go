package tolerance

import (
	"fmt"
	"math"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
)

type Perturbation struct {
	Field string  `json:"field"`
	Delta float64 `json:"delta"`
	Re    float64 `json:"re_z"`
	Im    float64 `json:"im_z"`
	DRe   float64 `json:"d_re"`
	DIm   float64 `json:"d_im"`
}

type SensitivityReport struct {
	BaseRe float64        `json:"base_re"`
	BaseIm float64        `json:"base_im"`
	Items  []Perturbation `json:"perturbations"`
}

func LiftSensitivity(c *config.Case, deltaMM float64) (SensitivityReport, error) {
	if deltaMM <= 0 {
		return SensitivityReport{}, fmt.Errorf("tolerance: delta must be positive")
	}
	m, err := core.Build(c)
	if err != nil {
		return SensitivityReport{}, err
	}
	base := core.Compute(m)
	u := m.Units
	d := m.D
	lift := u.LiftOffMM()
	items := make([]Perturbation, 0, 3)
	for _, sign := range []float64{-1, 1} {
		dLift := sign * deltaMM
		re, im := core.PointAtLift(u, d, lift+dLift, u.SlotDepthM/core.Milli)
		items = append(items, Perturbation{
			Field: "lift_off_mm",
			Delta: dLift,
			Re:    re,
			Im:    im,
			DRe:   re - base.Re,
			DIm:   im - base.Im,
		})
	}
	return SensitivityReport{BaseRe: base.Re, BaseIm: base.Im, Items: items}, nil
}

func SigmaSensitivity(c *config.Case, relDelta float64) (SensitivityReport, error) {
	if relDelta <= 0 || relDelta >= 1 {
		return SensitivityReport{}, fmt.Errorf("tolerance: relDelta must be in (0,1)")
	}
	m, err := core.Build(c)
	if err != nil {
		return SensitivityReport{}, err
	}
	base := core.Compute(m)
	items := make([]Perturbation, 0, 2)
	for _, sign := range []float64{-1, 1} {
		clone := *c
		factor := 1 + sign*relDelta
		clone.Material.ConductivitySM *= factor
		m2, err := core.Build(&clone)
		if err != nil {
			return SensitivityReport{}, err
		}
		res := core.Compute(m2)
		items = append(items, Perturbation{
			Field: "conductivity_sm",
			Delta: sign * relDelta,
			Re:    res.Re,
			Im:    res.Im,
			DRe:   res.Re - base.Re,
			DIm:   res.Im - base.Im,
		})
	}
	return SensitivityReport{BaseRe: base.Re, BaseIm: base.Im, Items: items}, nil
}

func FrequencySensitivity(c *config.Case, relDelta float64) (SensitivityReport, error) {
	if relDelta <= 0 || relDelta >= 1 {
		return SensitivityReport{}, fmt.Errorf("tolerance: relDelta must be in (0,1)")
	}
	m, err := core.Build(c)
	if err != nil {
		return SensitivityReport{}, err
	}
	base := core.Compute(m)
	baseDelta := core.SkinDepthMM(m.D.Omega, m.D.Mu, m.D.SigmaSM)
	items := make([]Perturbation, 0, 2)
	for _, sign := range []float64{-1, 1} {
		clone := *c
		factor := 1 + sign*relDelta
		clone.Coil.FrequencyHz *= factor
		m2, err := core.Build(&clone)
		if err != nil {
			return SensitivityReport{}, err
		}
		res := core.Compute(m2)
		newDelta := core.SkinDepthMM(m2.D.Omega, m2.D.Mu, m2.D.SigmaSM)
		ratio := newDelta / baseDelta
		want := 1 / math.Sqrt(factor)
		if math.Abs(ratio-want) > want*1e-5 {
			return SensitivityReport{}, fmt.Errorf("tolerance: skin depth ratio %.6g != 1/sqrt(f) %.6g", ratio, want)
		}
		items = append(items, Perturbation{
			Field: "frequency_hz",
			Delta: sign * relDelta,
			Re:    res.Re,
			Im:    res.Im,
			DRe:   res.Re - base.Re,
			DIm:   res.Im - base.Im,
		})
	}
	return SensitivityReport{BaseRe: base.Re, BaseIm: base.Im, Items: items}, nil
}

func MaxAbsDelta(r SensitivityReport) float64 {
	max := 0.0
	for _, p := range r.Items {
		d := math.Hypot(p.DRe, p.DIm)
		if d > max {
			max = d
		}
	}
	return max
}
