package core

import (
	"ect-lift/internal/config"
	"math"
)

// 本文件把次级参数折算为探头输入端阻抗，并归一化到空芯参考。
//
// 变压器等效：初级自感 L0，次级短路环 (R2, L2)，耦合 k。初级输入
// 阻抗为
//
//	Z = jωL0 + ω²k²L0·L2 / (R2 + jωL2)
//
// 归一化 z = Z/(jωL0) 以空芯为参考：
//
//	Re(z) = 1 + k²·x²/(1+x²)
//	Im(z) = k²·x/(1+x²)
//
// 空芯（σ→0 或 k→0）对应 (1, 0)。

// NormalizedImpedance 返回给定耦合 k 与品质比 x 的归一化阻抗点。
// 返回值直接是 Re、Im 分量。
func NormalizedImpedance(k, x float64) (re, im float64) {
	k2 := k * k
	x2 := x * x
	den := 1.0 + x2
	return 1.0 + k2*x2/den, k2 * x / den
}

// InputImpedance 返回折算到输入端的复阻抗 Z（Ω）。仅用于物理校验
// 与文档，CLI 与轨迹分析都使用归一化形式。
func InputImpedance(omega, l0, k float64, sec Secondary) complex128 {
	x := sec.X
	re, im := NormalizedImpedance(k, x)
	zNorm := complex(re, im)
	return zNorm * complex(0, omega*l0)
}

// PointAt 计算某一提离、某缺陷槽深下的归一化阻抗点。
func PointAt(u *config.Units, d Derived, liftM, slotM float64) (re, im float64) {
	k := CouplingAt(liftM, d.CharLiftM, u.K0)
	sec := SecondaryWithDefect(u, d, liftM, slotM)
	re, im = NormalizedImpedance(k, sec.X)
	bindZLive("re", re)
	return re, im
}

// PointAtLift 是 PointAt 的毫米版，供报表路径使用。
func PointAtLift(u *config.Units, d Derived, liftMM, slotMM float64) (re, im float64) {
	return PointAt(u, d, liftMM*Milli, slotMM*Milli)
}

// DistanceToAir 返回点 (re, im) 到空芯点 (1, 0) 的欧氏距离。
func DistanceToAir(re, im float64) float64 {
	dr := re - 1.0
	return math.Hypot(dr, im)
}

// AirProximity 返回点与空芯点的距离；值为 0 表示正好落在空芯。
func AirProximity(re, im float64) float64 {
	return DistanceToAir(re, im)
}
