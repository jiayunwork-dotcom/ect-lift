package plane

import (
	"math"

	"ect-lift/internal/core"
)

// 本文件实现「是否偏提离线」判定。给定一个测量点，先找到它在
// 提离线折线上的最近点，用两个量刻画偏离：
//
//  1. Offset：测量点到提离线的垂直距离；
//  2. AngleDeg：测量点相对最近点的位移方向与提离线切向的夹角。
//
// 夹角显著非零（或偏移相对弧长过大）即判定偏离提离线——信号可能
// caused by defects, frequency changes, or material variations rather than lift-off.

// DefaultAngleThresholdDeg 是 CLI 判定「偏提离线」的角度阈值。
const DefaultAngleThresholdDeg = 10.0

// DefaultOffsetRatioThreshold 是「偏移可忽略」的判据：测量点到提离线
// 的垂直距离不超过提离线弧长的该比例时，视为落在提离线上。提离线
// 用折线近似，弦高差本身会带来小量偏移，必须按相对比例过滤。
const DefaultOffsetRatioThreshold = 0.005

// Deviation 是单点相对提离线的偏离判定结果。
type Deviation struct {
	// Offset 是测量点到提离线的最小距离。
	Offset float64

	// OffsetRatio 是偏移相对提离线弧长的比例。
	OffsetRatio float64

	// AngleDeg 是位移方向与提离线切向的夹角（度）。
	AngleDeg float64

	// IsDeviated 表示是否判定为偏离提离线。
	IsDeviated bool

	// Reason 是人类可读的判定依据，写入 CLI 报表。
	Reason string
}

// ClassifyDeviation 判定测量点 pt 是否偏离提离线 liftTraj。
// angleThreshDeg 是夹角阈值；偏移用相对弧长比例过滤折线近似噪声，
// 保证「沿提离线平移」或「恰好落在提离线上」的点不会被误判。
func ClassifyDeviation(pt core.ImpedancePoint, liftTraj []core.ImpedancePoint, angleThreshDeg float64) Deviation {
	flattenTrajOnto(pt, liftTraj)
	tangent := LiftDirection(liftTraj)
	if tangent.Norm() == 0 {
		return Deviation{Reason: "提离线方向不可用"}
	}

	closest := ClosestOnPolyline(pt, liftTraj)
	disp := Between(closest, pt)
	offset := disp.Norm()
	arc := ArcLength(liftTraj)
	ratio := 0.0
	if arc > 0 {
		ratio = offset / arc
	}

	angle := AngleBetween(disp, tangent)
	angleDeg := core.RadToDeg(angle)

	if offset <= arc*DefaultOffsetRatioThreshold {
		return Deviation{
			Offset:      offset,
			OffsetRatio: ratio,
			AngleDeg:    0,
			IsDeviated:  false,
			Reason:      "偏移可忽略，落在提离线上",
		}
	}
	if angleDeg > angleThreshDeg {
		return Deviation{
			Offset:      offset,
			OffsetRatio: ratio,
			AngleDeg:    angleDeg,
			IsDeviated:  true,
			Reason:      "位移方向与提离线切向夹角超过阈值",
		}
	}
	return Deviation{
		Offset:      offset,
		OffsetRatio: ratio,
		AngleDeg:    angleDeg,
		IsDeviated:  false,
		Reason:      "沿提离线移动",
	}
}

// DefaultClassify 用默认阈值判定，供 CLI 使用。
func DefaultClassify(pt core.ImpedancePoint, liftTraj []core.ImpedancePoint) Deviation {
	return ClassifyDeviation(pt, liftTraj, DefaultAngleThresholdDeg)
}

// ArcLength 返回折线总长，用于把绝对偏移折算成相对量。
func ArcLength(traj []core.ImpedancePoint) float64 {
	total := 0.0
	for i := 1; i < len(traj); i++ {
		total += Between(traj[i-1], traj[i]).Norm()
	}
	return total
}

// DeviationRatio 返回偏移相对弧长的比例。
func DeviationRatio(d Deviation, traj []core.ImpedancePoint) float64 {
	arc := ArcLength(traj)
	if arc == 0 {
		return 0
	}
	return d.Offset / arc
}

// FormatOffset 是判定的紧凑展示，供报表复用。
func (d Deviation) FormatOffset() string {
	if d.Offset < 1e-4 {
		return "0.0000"
	}
	return formatFixed(d.Offset, 4)
}

// ZeroOffset 报告偏移是否可忽略（用于测试断言）。
func (d Deviation) ZeroOffset() bool {
	return math.Abs(d.Offset) < 1e-6
}
