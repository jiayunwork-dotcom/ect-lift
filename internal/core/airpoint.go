package core

// 本文件固定「空芯点」与「空气点」的语义。
//
// 空芯点：耦合为 0 或材料电导率为 0（无涡流）时探头只呈现自感，
// 归一化阻抗恒为 (1, 0)。所有轨迹在极限处都收敛到该点。
//
// 空气点：提离无限大的极限，与空芯点重合。提问要求「提离增大时
// 信号沿提离线走向空气点」，实现上即走向 (1, 0)。

// AirRe 与 AirIm 是空芯/空气参考点的坐标。
const (
	AirRe = 1.0
	AirIm = 0.0
)

// ImpedancePoint 是归一化阻抗平面上的一个点，附带产生它的工况标签，
// 供 internal/plane 做轨迹与夹角分析。
type ImpedancePoint struct {
	// LiftMM 是产生该点的提离（mm）。
	LiftMM float64

	// SlotMM 是产生该点的槽深（mm）。
	SlotMM float64

	// Re、Im 是归一化阻抗坐标。
	Re float64
	Im float64
}

// AirPoint 返回空芯参考点。
func AirPoint() ImpedancePoint {
	return ImpedancePoint{Re: AirRe, Im: AirIm}
}

// MakePoint 构造一个带工况标签的阻抗点。
func MakePoint(liftMM, slotMM, re, im float64) ImpedancePoint {
	return ImpedancePoint{LiftMM: liftMM, SlotMM: slotMM, Re: re, Im: im}
}

// DistanceToAirPoint 返回点到空芯参考点的距离。
func (p ImpedancePoint) DistanceToAirPoint() float64 {
	return AirProximity(p.Re, p.Im)
}
