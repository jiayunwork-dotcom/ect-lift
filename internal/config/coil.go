package config

import "fmt"

type Coil struct {
	FrequencyHz float64 `json:"frequency_hz"`

	LiftOffMM float64 `json:"lift_off_mm"`

	RadiusMM float64 `json:"radius_mm"`

	Turns int `json:"turns"`

	L0H float64 `json:"l0_h"`

	K0 float64 `json:"k0"`

	CouplingCharMM float64 `json:"coupling_char_mm"`
}

func (c Coil) Valid() bool {
	return c.FrequencyHz > 0 &&
		c.LiftOffMM >= 0 &&
		c.RadiusMM > 0 &&
		c.L0H > 0 &&
		c.K0 > 0 &&
		c.K0 < 1 &&
		c.CouplingCharMM > 0
}

func (c Coil) String() string {
	return fmt.Sprintf("coil{f=%.6gHz lift=%.3fmm r=%.3fmm L0=%.3gH k0=%.3f}",
		c.FrequencyHz, c.LiftOffMM, c.RadiusMM, c.L0H, c.K0)
}
