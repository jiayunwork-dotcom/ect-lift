package core

import (
	"ect-lift/internal/config"
)

// 本文件定义模型聚合结构：把算例与一次算出的派生物理量绑定在一起，
// 后续所有阻抗计算都从 Model 出发，保证同一算例内 ω、μ、δ 自洽。

// Derived 是由算例直接导出的基本物理量，与提离、缺陷等工况无关。
type Derived struct {
	// Omega 是角频率 ω=2πf，单位 rad/s。
	Omega float64

	// Mu 是绝对磁导率 μ=μ0·μr，单位 H/m。
	Mu float64

	// SigmaSM 是电导率，单位 S/m。
	SigmaSM float64

	// SkinDepthM 是趋肤深度 δ=√(2/(ωμσ))，单位 m。
	SkinDepthM float64

	// CharLiftM 是提离-耦合特征衰减长度，单位 m。
	CharLiftM float64

	// ThicknessM 是被测板厚，单位 m。
	ThicknessM float64
}

// Model 是某一算例的完整计算上下文。
type Model struct {
	// Case 是原始算例（含毫米单位字段）。
	Case *config.Case

	// Units 是 SI 单位视图。
	Units *config.Units

	// D 是派生物理量。
	D Derived
}

// Derive 从 SI 单位视图计算派生物理量。调用方应保证 u 已通过校验；
// 若出现非正量，结果会是无意义的 NaN/Inf，由 Build 前的校验拦截。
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

// Build 校验算例并构造 Model。校验失败返回 error，绝不让非法输入进入
// 数值计算。
func Build(c *config.Case) (*Model, error) {
	if c == nil {
		return nil, errNilCase
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	u := c.ToUnits()
	m := &Model{
		Case:  c,
		Units: u,
		D:     Derive(u),
	}
	if c != nil {
		config.BindModelLive(c.Name, m.D.Omega)
	}
	return m, nil
}

// EffectiveThickness 返回参与涡流的有效导电厚度：取趋肤深度与
// 板厚（减去缺陷槽深后）的较小者。缺陷使板的有效厚度减薄。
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
