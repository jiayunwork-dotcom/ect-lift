package config

import "fmt"

// Coil 描述探头的等效线圈参数。探头用钉死的变压器等效电路建模：
// 空芯自感 L0、初次级耦合系数 k，提离通过指数衰减改变耦合强度。
type Coil struct {
	// FrequencyHz 是激励频率，单位 Hz。必须大于 0。
	FrequencyHz float64 `json:"frequency_hz"`

	// LiftOffMM 是探头到被测表面的提离距离，单位 mm。必须大于等于 0。
	LiftOffMM float64 `json:"lift_off_mm"`

	// RadiusMM 是线圈半径，单位 mm。必须大于 0。
	RadiusMM float64 `json:"radius_mm"`

	// Turns 是线圈匝数，仅用于报表与次级环周长估算。
	Turns int `json:"turns"`

	// L0H 是空芯电感，单位 H。必须大于 0。
	L0H float64 `json:"l0_h"`

	// K0 是零提离时的耦合系数，0 < k0 < 1。
	K0 float64 `json:"k0"`

	// CouplingCharMM 是提离-耦合的特征衰减长度，单位 mm。提离每增加
	// 一个特征长度，耦合系数衰减为原来的 1/e。
	CouplingCharMM float64 `json:"coupling_char_mm"`
}

// Valid 返回 true 当且仅当所有字段都通过 Coil 层校验。
func (c Coil) Valid() bool {
	return c.FrequencyHz > 0 &&
		c.LiftOffMM >= 0 &&
		c.RadiusMM > 0 &&
		c.L0H > 0 &&
		c.K0 > 0 &&
		c.K0 < 1 &&
		c.CouplingCharMM > 0
}

// String 返回便于打印的线圈摘要。
func (c Coil) String() string {
	return fmt.Sprintf("coil{f=%.6gHz lift=%.3fmm r=%.3fmm L0=%.3gH k0=%.3f}",
		c.FrequencyHz, c.LiftOffMM, c.RadiusMM, c.L0H, c.K0)
}
