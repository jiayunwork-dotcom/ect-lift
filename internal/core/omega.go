package core

import "math"

// 本文件处理角频率换算。提问要求频率加倍时趋肤深度变为 1/√2，
// 该规则以角频率为桥梁：δ=√(2/(ωμσ)) 对 ω 是 -1/2 次幂。
// 频率 f 与角频率 ω 的关系必须全程唯一，避免换算口径漂移。

// AngularFrequency 返回频率 f（Hz）对应的角频率 ω=2πf（rad/s）。
func AngularFrequency(f float64) float64 {
	return 2.0 * math.Pi * f
}

// FrequencyFromOmega 返回角频率 ω（rad/s）对应的频率 f（Hz）。
func FrequencyFromOmega(omega float64) float64 {
	return omega / (2.0 * math.Pi)
}

// DoubledFrequency 返回频率加倍后的值，供交叉规则检查使用。
func DoubledFrequency(f float64) float64 {
	return 2.0 * f
}

// SkinDepthRatioOnFrequencyDouble 返回频率加倍时趋肤深度的理论比值：
// δ(2f)/δ(f) = 1/√2。该比值与材料无关，仅由频率翻倍决定。
func SkinDepthRatioOnFrequencyDouble() float64 {
	return 1.0 / math.Sqrt2
}
