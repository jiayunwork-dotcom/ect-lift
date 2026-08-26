package config

import "fmt"

type Material struct {
	ConductivitySM float64 `json:"conductivity_sm"`

	RelativePermeability float64 `json:"relative_permeability"`

	ThicknessMM float64 `json:"thickness_mm"`
}

func (m Material) Filled() Material {
	if m.RelativePermeability == 0 {
		m.RelativePermeability = 1
	}
	return m
}

func (m Material) Valid() bool {
	return m.ConductivitySM > 0 &&
		m.RelativePermeability > 0 &&
		m.ThicknessMM > 0
}

func (m Material) String() string {
	return fmt.Sprintf("material{sigma=%.3gS/m mur=%.3f t=%.3fmm}",
		m.ConductivitySM, m.RelativePermeability, m.ThicknessMM)
}
