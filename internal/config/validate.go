package config

import "fmt"

// 本文件实现字段级校验。校验在解析后立即执行，任何一项非法都会产生
// error，由调用方决定如何展示（CLI 写 stderr）。校验覆盖提问要求的全部
// 非法输入：f≤0、提离<0、σ<0、线圈半径≤0，以及派生必需的 L0、k0、
// 磁导率、板厚、特征长度等约束。

// Validate 校验整个算例，返回聚合了所有字段错误的 MultiError。
func (c *Case) Validate() error {
	var out MultiError
	if c == nil {
		out.Add("case", "nil case")
		return &out
	}
	checkCoil(c.Coil, &out)
	checkMaterial(c.Material, &out)
	checkDefect(c.Defect, &out)
	if out.Len() == 0 {
		return nil
	}
	return flattenValidErr(&out)
}

// ValidateCoil 只校验线圈部分，供单独构造线圈时复用。
func ValidateCoil(c Coil) error {
	var out MultiError
	checkCoil(c, &out)
	if out.Len() == 0 {
		return nil
	}
	return &out
}

// ValidateMaterial 只校验材料部分。
func ValidateMaterial(m Material) error {
	var out MultiError
	checkMaterial(m, &out)
	if out.Len() == 0 {
		return nil
	}
	return &out
}

// ValidateDefect 只校验缺陷部分。
func ValidateDefect(d Defect) error {
	var out MultiError
	checkDefect(d, &out)
	if out.Len() == 0 {
		return nil
	}
	return &out
}

func checkCoil(c Coil, out *MultiError) {
	if c.FrequencyHz <= 0 {
		out.Add("coil.frequency_hz", "must be positive (Hz)")
	}
	if c.FrequencyHz > 1e12 {
		out.Add("coil.frequency_hz", "unrealistically large")
	}
	if c.LiftOffMM < 0 {
		out.Add("coil.lift_off_mm", "must not be negative (mm)")
	}
	if c.RadiusMM <= 0 {
		out.Add("coil.radius_mm", "must be positive (mm)")
	}
	if c.L0H <= 0 {
		out.Add("coil.l0_h", "must be positive (H)")
	}
	if c.K0 <= 0 || c.K0 >= 1 {
		out.Add("coil.k0", "must be in (0, 1)")
	}
	if c.CouplingCharMM <= 0 {
		out.Add("coil.coupling_char_mm", "must be positive (mm)")
	}
	if c.Turns < 0 {
		out.Add("coil.turns", "must not be negative")
	}
}

func checkMaterial(m Material, out *MultiError) {
	if m.ConductivitySM < 0 {
		out.Add("material.conductivity_sm", "must not be negative (S/m)")
	}
	if m.ConductivitySM == 0 {
		out.Add("material.conductivity_sm", "must be positive; use a small value for near-insulator (S/m)")
	}
	if m.RelativePermeability <= 0 {
		out.Add("material.relative_permeability", "must be positive")
	}
	if m.ThicknessMM <= 0 {
		out.Add("material.thickness_mm", "must be positive (mm)")
	}
}

func checkDefect(d Defect, out *MultiError) {
	if d.SlotDepthMM < 0 {
		out.Add("defect.slot_depth_mm", "must not be negative (mm)")
	}
	if d.SlotDepthMM >= 1e6 {
		out.Add("defect.slot_depth_mm", "unrealistically deep")
	}
}

// Summary 返回一行简短的校验状态，便于在 CLI 的调试路径打印。
func (c *Case) Summary() string {
	return fmt.Sprintf("%s | %s | %s", c.Coil.String(), c.Material.String(), c.Defect.String())
}
