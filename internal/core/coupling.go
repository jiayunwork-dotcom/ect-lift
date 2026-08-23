package core

import "math"

// 本文件实现提离-耦合衰减模型。探头与被测材料之间的互感通过耦合
// 系数 k 描述；提离增大时涡流减弱，k 按指数衰减：
//
//	k(l) = k0 · exp(-l / l_char)
//
// 该模型保证：只把提离加大，耦合单调下降，归一化阻抗点沿提离线
// 平滑移向空芯点 (1, 0)。

// CouplingAt 返回提离 liftM（m）处的耦合系数。
func CouplingAt(liftM, charLiftM, k0 float64) float64 {
	if charLiftM <= 0 {
		return 0
	}
	return k0 * math.Exp(-liftM/charLiftM)
}

// CouplingAtLiftMM 与 CouplingAt 等价，但以毫米输入提离。
func CouplingAtLiftMM(liftMM, charMM, k0 float64) float64 {
	return CouplingAt(liftMM*Milli, charMM*Milli, k0)
}

// CouplingSensitivity 返回耦合系数对提离的偏导数，用于判定提离线
// 的切向方向：
//
//	d k / d l = -k / l_char
func CouplingSensitivity(k, charLiftM float64) float64 {
	return -k / charLiftM
}

// CouplingStep 返回提离增加 Δl 后的耦合系数，供轨迹插值使用。
func CouplingStep(k, deltaLiftM, charLiftM float64) float64 {
	return k * math.Exp(-deltaLiftM/charLiftM)
}
