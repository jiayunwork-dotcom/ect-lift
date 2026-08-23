package core

import "math"

// 本文件实现缺陷对次级回路的影响。表面槽深 slotM 使局部导电截面
// 减薄：厚度 t 的板上开深 h 的槽，剩余导电厚度为 t-h。次级环电阻
// 与有效导电面积成反比，因此槽越深 R2 越大。
//
//	R2(h) = R2(0) · t/(t-h)
//
// 槽深达到板厚（贯穿）时系数发散，实现上截断到最大放大倍数，
// 避免数值溢出；槽深为 0 时系数恰为 1。

// maxDefectFactor 是 R2 放大系数的上限，对应几乎贯穿的缺陷。
const maxDefectFactor = 100.0

// DefectResistanceFactor 返回槽深 slotM 下的次级电阻放大系数。
// slotM 必须非负；thicknessM 必须为正。
func DefectResistanceFactor(slotM, thicknessM float64) float64 {
	if thicknessM <= 0 {
		return maxDefectFactor
	}
	if slotM <= 0 {
		return 1.0
	}
	remaining := thicknessM - slotM
	if remaining <= 0 {
		return maxDefectFactor
	}
	f := thicknessM / remaining
	if f > maxDefectFactor {
		return maxDefectFactor
	}
	return f
}

// DefectConductivityThinning 返回槽深导致的等效电导率折扣，即
// 1/DefectResistanceFactor。槽越深，等效电导率越低。
func DefectConductivityThinning(slotM, thicknessM float64) float64 {
	return 1.0 / DefectResistanceFactor(slotM, thicknessM)
}

// SlotPhaseShift 返回缺陷在归一化平面上的相位移动量（弧度）：取
// 有缺陷与无缺陷两点之间向量与实轴正向的夹角。用于区分缺陷线
// 与提离线。
func SlotPhaseShift(re0, im0, re1, im1 float64) float64 {
	dr := re1 - re0
	di := im1 - im0
	return math.Atan2(di, dr)
}
