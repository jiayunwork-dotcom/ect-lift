package config

const (
	Millim = 1e-3
)

type Units struct {
	FrequencyHz float64

	LiftOffM float64

	RadiusM float64

	L0H float64

	K0 float64

	CharLiftM float64

	SigmaSM float64

	MuR float64

	ThicknessM float64

	SlotDepthM float64
}

func (u *Units) FrequencyMHz() float64 {
	return u.FrequencyHz / 1e6
}

func (u *Units) LiftOffMM() float64 {
	return u.LiftOffM / Millim
}

func (u *Units) SlotDepthMM() float64 {
	return u.SlotDepthM / Millim
}

func SkinDepthMM(skinDepthM float64) float64 {
	return skinDepthM / Millim
}

func MHzToHz(mhz float64) float64 {
	return mhz * 1e6
}

func MSMToSM(msm float64) float64 {
	return msm * 1e6
}
