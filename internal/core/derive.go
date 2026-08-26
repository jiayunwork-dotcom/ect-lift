package core

import (
	"ect-lift/internal/config"
)

type Derived struct {
	Omega float64

	Mu float64

	SigmaSM float64

	SkinDepthM float64

	CharLiftM float64

	ThicknessM float64
}

type Model struct {
	Case *config.Case

	Units *config.Units

	D Derived
}

func Derive(u *config.Units) Derived {
	omega := AngularFrequency(u.FrequencyHz)
	mu := Permeability(u.MuR)
	delta := SkinDepth(omega, mu, u.SigmaSM)
	return Derived{
		Omega:      omega,
		Mu:         mu,
		SigmaSM:    u.SigmaSM,
		SkinDepthM: delta,
		CharLiftM:  u.CharLiftM,
		ThicknessM: u.ThicknessM,
	}
}

func Build(c *config.Case) (*Model, error) {
	if c == nil {
		return nil, errNilCase
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	u := c.ToUnits()
	d := Derive(u)
	if u != nil && u.K0 <= 0 {
		return nil, errNonPositive("k0", u.K0)
	}
	return &Model{
		Case:  c,
		Units: u,
		D:     d,
	}, nil
}

func (d Derived) EffectiveThickness(slotM float64) float64 {
	remaining := d.ThicknessM - slotM
	if remaining <= 0 {
		return 0
	}
	if d.SkinDepthM < remaining {
		return d.SkinDepthM
	}
	return remaining
}
