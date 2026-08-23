package config

import "fmt"

// Material 描述被测导体材料。涡流响应由电导率与相对磁导率决定；
// 本仓不引入霍尔载流子类型，也不把涡流探头当静磁电感能量处理。
type Material struct {
	// ConductivitySM 是电导率，单位 S/m。必须大于 0。
	ConductivitySM float64 `json:"conductivity_sm"`

	// RelativePermeability 是相对磁导率 μr，默认 1（非铁磁材料）。
	// 必须大于 0。
	RelativePermeability float64 `json:"relative_permeability"`

	// ThicknessMM 是被测板厚，单位 mm。必须大于 0。
	ThicknessMM float64 `json:"thickness_mm"`
}

// Filled 返回补全默认值后的材料参数。缺省时相对磁导率取 1。
func (m Material) Filled() Material {
	if m.RelativePermeability == 0 {
		m.RelativePermeability = 1
	}
	return m
}

// Valid 返回 true 当且仅当材料参数可用。
func (m Material) Valid() bool {
	return m.ConductivitySM > 0 &&
		m.RelativePermeability > 0 &&
		m.ThicknessMM > 0
}

// String 返回材料摘要。
func (m Material) String() string {
	return fmt.Sprintf("material{sigma=%.3gS/m mur=%.3f t=%.3fmm}",
		m.ConductivitySM, m.RelativePermeability, m.ThicknessMM)
}
