// Package core 实现涡流探头提离阻抗核算的物理内核：变压器等效电路、
// 趋肤深度、提离-耦合衰减与缺陷对次级回路的影响。本包只消费 SI 单位
// （internal/config.Units），输出归一化阻抗平面上的点序列，供
// internal/plane 做轨迹与夹角分析。
package core

import "math"

// 本文件集中物理常量。真空磁导率与圆周率贯穿全部电磁计算，
// 单独存放避免散落各处导致数值不一致。
const (
	// Mu0 是真空磁导率，单位 H/m。
	Mu0 = 4.0 * math.Pi * 1e-7

	// E 是自然常数，用于指数衰减模型。
	E = 2.718281828459045
)

// Milli 是一毫米对应的米数，与 internal/config.Millim 一致。
const Milli = 1e-3

// DegToRad 把角度从度换算为弧度。
func DegToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

// RadToDeg 把角度从弧度换算为度。
func RadToDeg(rad float64) float64 {
	return rad * 180.0 / math.Pi
}

// Clamp01 把 x 截断到 [0, 1]，用于耦合系数等归一化量。
func Clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
