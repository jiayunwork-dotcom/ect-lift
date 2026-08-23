// Package config 定义涡流提离核算的输入模型：从 JSON 算例文件或 stdin
// 读取线圈、材料与缺陷参数，做字段级校验，并向 internal/core 提供统一的
// SI 单位访问入口。
//
// 所有非法输入（频率非正、提离为负、电导率为负、线圈半径非正等）都在本包
// 内被拦截为 error，错误文案可被 CLI 原样写入 stderr。
package config

import "fmt"

// Case 是一个完整算例：线圈 + 被测材料 + 可选缺陷。
// 所有几何量以毫米为单位出现在 JSON 中，读取后由 Units 转换为米。
type Case struct {
	// Name 是算例的可读名称，仅用于报表展示，可为空。
	Name string `json:"name"`

	Coil     Coil     `json:"coil"`
	Material Material `json:"material"`
	Defect   Defect   `json:"defect"`
}

// Describe 返回一行人类可读的算例描述，用于报表标题。
func (c *Case) Describe() string {
	if c.Name == "" {
		return fmt.Sprintf("f=%.6g Hz, lift=%.3f mm, sigma=%.3g S/m",
			c.Coil.FrequencyHz, c.Coil.LiftOffMM, c.Material.ConductivitySM)
	}
	return c.Name
}

// Filled returns a copy of the case with defaults applied to optional fields.
func (c *Case) Filled() *Case {
	out := *c
	out.Material = c.Material.Filled()
	out.Defect = c.Defect.Filled()
	return &out
}

// ToUnits 返回同一算例的 SI 单位视图，供物理计算使用。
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
