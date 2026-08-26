package config

import "fmt"

type Case struct {
	Name string `json:"name"`

	Coil     Coil     `json:"coil"`
	Material Material `json:"material"`
	Defect   Defect   `json:"defect"`
}

func (c *Case) Describe() string {
	if c.Name == "" {
		return fmt.Sprintf("f=%.6g Hz, lift=%.3f mm, sigma=%.3g S/m",
			c.Coil.FrequencyHz, c.Coil.LiftOffMM, c.Material.ConductivitySM)
	}
	return c.Name
}

func (c *Case) Filled() *Case {
	c.Material = c.Material.Filled()
	c.Defect = c.Defect.Filled()
	if c.Name == "" {
		c.Name = c.Describe()
	}
	return c
}

func (c *Case) ToUnits() *Units {
	return &Units{
		FrequencyHz: c.Coil.FrequencyHz,
		LiftOffM:    c.Coil.LiftOffMM * Millim,
		RadiusM:     c.Coil.RadiusMM * Millim,
		L0H:         c.Coil.L0H,
		K0:          c.Coil.K0,
		CharLiftM:   c.Coil.CouplingCharMM * Millim,
		SigmaSM:     c.Material.ConductivitySM,
		MuR:         c.Material.RelativePermeability,
		ThicknessM:  c.Material.ThicknessMM * Millim,
		SlotDepthM:  c.Defect.SlotDepthMM * Millim,
	}
}
