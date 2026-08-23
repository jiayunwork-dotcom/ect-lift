package config

import "fmt"

// Defect 描述局部缺陷。本仓把缺陷建模为表面槽：槽深使局部有效导电
// 厚度减薄，从而改变次级环等效电阻。缺陷方向与提离方向不同，两条
// 轨迹在归一化阻抗平面上应形成夹角。
type Defect struct {
	// SlotDepthMM 是表面槽深，单位 mm。必须大于等于 0；0 表示无缺陷。
	SlotDepthMM float64 `json:"slot_depth_mm"`
}

// Filled 返回补全默认值后的缺陷参数。缺省时槽深取 0。
func (d Defect) Filled() Defect {
	if d.SlotDepthMM < 0 {
		return d
	}
	return d
}

// Valid 返回 true 当且仅当槽深合法。
func (d Defect) Valid() bool {
	return d.SlotDepthMM >= 0
}

// Present 返回缺陷是否非空（槽深严格大于 0）。
func (d Defect) Present() bool {
	return d.SlotDepthMM > 0
}

// String 返回缺陷摘要。
func (d Defect) String() string {
	return fmt.Sprintf("defect{slot=%.3fmm}", d.SlotDepthMM)
}
