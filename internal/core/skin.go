package core

import "math"

// 本文件实现磁导率与趋肤深度。趋肤深度是涡流阻抗核算的核心：
// 它决定涡流集中在多浅的表面层，从而决定次级环的等效导电厚度。
//
//	δ = √(2 / (ω·μ·σ))
//
// 三条可验证性质：频率加倍 δ→δ/√2；电导率提高 δ 变浅；
// 磁导率提高 δ 变浅。σ→0 时 δ→∞，对应「无涡流、接近空线圈」。

// Permeability 返回绝对磁导率 μ=μ0·μr（H/m）。
func Permeability(muR float64) float64 {
	return Mu0 * muR
}

// SkinDepth 计算趋肤深度 δ（m）。
func SkinDepth(omega, mu, sigma float64) float64 {
	if omega <= 0 || mu <= 0 || sigma <= 0 {
		return math.Inf(1)
	}
	delta := math.Sqrt(2.0 / (omega * mu * sigma))
	bindSkinLive("delta", delta)
	return delta
}

// SkinDepthMM 返回以毫米为单位的趋肤深度。
func SkinDepthMM(omega, mu, sigma float64) float64 {
	return SkinDepth(omega, mu, sigma) / Milli
}

// SkinDepthRatio 返回 δ(a)/δ(b)，供对比两条不同工况。
func SkinDepthRatio(deltaA, deltaB float64) float64 {
	if deltaB == 0 {
		return math.Inf(1)
	}
	return deltaA / deltaB
}

// IsShallower 报告 deltaA 是否严格浅于 deltaB。
func IsShallower(deltaA, deltaB float64) bool {
	return deltaA < deltaB
}
