package core

import (
	"fmt"
	"math"
)

// 本文件定义一次核算的完整输出聚合。单个归一化阻抗点 + 工况信息被
// 打包为 Result，供 CLI 报表与测试直接使用，避免各处散点计算口径
// 不一致。

// Result 是一次核算的全部输出量。
type Result struct {
	// LiftMM 是核算所用的提离（mm）。
	LiftMM float64

	// SlotMM 是核算所用的槽深（mm）。
	SlotMM float64

	// Re、Im 是归一化阻抗坐标。
	Re float64
	Im float64

	// SkinDepthM 是趋肤深度（m）。
	SkinDepthM float64

	// Coupling 是核算所用的耦合系数。
	Coupling float64

	// X 是次级品质比 x=ωL2/R2。
	X float64
}

// Compute 对模型当前工况做一次核算。默认工况为算例的提离与槽深。
func Compute(m *Model) Result {
	return ComputeAt(m, m.Units.LiftOffM, m.Units.SlotDepthM)
}

// ComputeAt 对指定提离与槽深做一次核算。
func ComputeAt(m *Model, liftM, slotM float64) Result {
	u := m.Units
	d := m.D
	k := CouplingAt(liftM, d.CharLiftM, u.K0)
	sec := SecondaryWithDefect(u, d, liftM, slotM)
	re, im := NormalizedImpedance(k, sec.X)
	return Result{
		LiftMM:     liftM / Milli,
		SlotMM:     slotM / Milli,
		Re:         re,
		Im:         im,
		SkinDepthM: d.SkinDepthM,
		Coupling:   k,
		X:          sec.X,
	}
}

// DistanceToAir 返回结果点到空芯参考点的距离。
func (r Result) DistanceToAir() float64 {
	return DistanceToAir(r.Re, r.Im)
}

// NearAir 报告结果点是否在空芯点的 tol 邻域内。
func (r Result) NearAir(tol float64) bool {
	return r.DistanceToAir() <= tol
}

// String 返回一行紧凑摘要。
func (r Result) String() string {
	return fmt.Sprintf("lift=%.2fmm slot=%.2fmm Re=%.6f Im=%+.6f delta=%.4e m k=%.4f x=%.3f",
		r.LiftMM, r.SlotMM, r.Re, r.Im, r.SkinDepthM, r.Coupling, r.X)
}

// PhaseDeg 返回结果点相对实轴正向的相位角（度）。
func (r Result) PhaseDeg() float64 {
	return RadToDeg(math.Atan2(r.Im, r.Re))
}

// Magnitude 返回结果点的模长。
func (r Result) Magnitude() float64 {
	return math.Hypot(r.Re, r.Im)
}
