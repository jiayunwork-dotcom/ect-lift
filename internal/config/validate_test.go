package config

import (
	"strings"
	"testing"
)

func validCase() *Case {
	return &Case{
		Name: "test",
		Coil: Coil{
			FrequencyHz:    1e6,
			LiftOffMM:      1.0,
			RadiusMM:       8.0,
			Turns:          100,
			L0H:            2e-4,
			K0:             0.35,
			CouplingCharMM: 2.0,
		},
		Material: Material{
			ConductivitySM:       3.5e7,
			RelativePermeability: 1.0,
			ThicknessMM:          3.0,
		},
		Defect: Defect{SlotDepthMM: 0.8},
	}
}

func TestValidateRejectsBadParams(t *testing.T) {
	cases := []struct {
		name  string
		mut   func(c *Case)
		field string
	}{
		{name: "zero frequency", mut: func(c *Case) { c.Coil.FrequencyHz = 0 }, field: "coil.frequency_hz"},
		{name: "negative frequency", mut: func(c *Case) { c.Coil.FrequencyHz = -1 }, field: "coil.frequency_hz"},
		{name: "negative lift-off", mut: func(c *Case) { c.Coil.LiftOffMM = -0.5 }, field: "coil.lift_off_mm"},
		{name: "zero radius", mut: func(c *Case) { c.Coil.RadiusMM = 0 }, field: "coil.radius_mm"},
		{name: "negative radius", mut: func(c *Case) { c.Coil.RadiusMM = -3 }, field: "coil.radius_mm"},
		{name: "negative conductivity", mut: func(c *Case) { c.Material.ConductivitySM = -1 }, field: "material.conductivity_sm"},
		{name: "zero conductivity", mut: func(c *Case) { c.Material.ConductivitySM = 0 }, field: "material.conductivity_sm"},
		{name: "zero permeability", mut: func(c *Case) { c.Material.RelativePermeability = 0 }, field: "material.relative_permeability"},
		{name: "k0 at unity", mut: func(c *Case) { c.Coil.K0 = 1.0 }, field: "coil.k0"},
		{name: "negative slot depth", mut: func(c *Case) { c.Defect.SlotDepthMM = -0.1 }, field: "defect.slot_depth_mm"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := validCase()
			tc.mut(c)
			err := c.Validate()
			if err == nil {
				t.Errorf("Validate() = nil, want error for %s", tc.field)
				return
			}
			if !strings.Contains(err.Error(), tc.field) {
				t.Errorf("Validate() error %q, want it to mention field %q", err.Error(), tc.field)
			}
		})
	}
}

func TestValidateAcceptsValidCase(t *testing.T) {
	c := validCase()
	if err := c.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestValidateMaterialAndDefect(t *testing.T) {
	// Negative thickness must fail even when the rest is valid.
	m := Material{ConductivitySM: 1e7, RelativePermeability: 1, ThicknessMM: -1}
	if err := ValidateMaterial(m); err == nil {
		t.Error("ValidateMaterial() = nil, want error for negative thickness")
	}

	d := Defect{SlotDepthMM: -2}
	if err := ValidateDefect(d); err == nil {
		t.Error("ValidateDefect() = nil, want error for negative slot depth")
	}
}

func TestValidateCoilAlone(t *testing.T) {
	c := validCase().Coil
	c.L0H = 0
	if err := ValidateCoil(c); err == nil {
		t.Error("ValidateCoil() = nil, want error for zero L0")
	}
}
