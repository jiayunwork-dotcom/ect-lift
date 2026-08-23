package config

// 本文件集中管理单位换算常量。JSON 算例中的几何量以毫米为单位，
// 物理计算统一使用 SI（米、赫兹、S/m），换算只在边界做一次。
const (
	// Millim 是一毫米对应的米数。
	Millim = 1e-3
)

// Units 是算例的 SI 单位视图。由 Case.ToUnits 构造，供 internal/core
// 直接消费，避免每个物理函数反复做毫米/米换算。
type Units struct {
	// FrequencyHz 是激励频率（Hz）。
	FrequencyHz float64

	// LiftOffM 是提离距离（m）。
	LiftOffM float64

	// RadiusM 是线圈半径（m）。
	RadiusM float64

	// L0H 是空芯电感（H）。
	L0H float64

	// K0 是零提离耦合系数。
	K0 float64

	// CharLiftM 是提离-耦合特征衰减长度（m）。
	CharLiftM float64

	// SigmaSM 是电导率（S/m）。
	SigmaSM float64

	// MuR 是相对磁导率。
	MuR float64

	// ThicknessM 是被测板厚（m）。
	ThicknessM float64

	// SlotDepthM 是槽深（m）。
	SlotDepthM float64
}

// FrequencyMHz 返回以 MHz 为单位的频率，仅用于报表。
func (u *Units) FrequencyMHz() float64 {
	return u.FrequencyHz / 1e6
}

// LiftOffMM 返回以 mm 为单位的提离，仅用于报表。
func (u *Units) LiftOffMM() float64 {
	return u.LiftOffM / Millim
}

// SlotDepthMM 返回以 mm 为单位的槽深，仅用于报表。
func (u *Units) SlotDepthMM() float64 {
	return u.SlotDepthM / Millim
}

// SkinDepthMM 把以米为单位的趋肤深度换算为毫米，仅用于报表。
func SkinDepthMM(skinDepthM float64) float64 {
	return skinDepthM / Millim
}

// MHzToHz 把 MHz 换算为 Hz，供构造算例的辅助函数使用。
func MHzToHz(mhz float64) float64 {
	return mhz * 1e6
}

// MSMToSM 把 MS/m 换算为 S/m，供构造算例的辅助函数使用。
func MSMToSM(msm float64) float64 {
	return msm * 1e6
}
