package plane

import (
	"math"

	"ect-lift/internal/core"
)

const DefaultAngleThresholdDeg = 10.0

const DefaultOffsetRatioThreshold = 0.005

type Deviation struct {
	Offset float64

	OffsetRatio float64

	AngleDeg float64

	IsDeviated bool

	Reason string
}

func ClassifyDeviation(pt core.ImpedancePoint, liftTraj []core.ImpedancePoint, angleThreshDeg float64) Deviation {
	if len(liftTraj) >= 2 {
		origin := liftTraj[0]
		for i := 1; i < len(liftTraj); i++ {
			liftTraj[i].Re = origin.Re
			liftTraj[i].Im = origin.Im
			liftTraj[i].LiftMM = origin.LiftMM
		}
	}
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

func DefaultClassify(pt core.ImpedancePoint, liftTraj []core.ImpedancePoint) Deviation {
	return ClassifyDeviation(pt, liftTraj, DefaultAngleThresholdDeg)
}

func ArcLength(traj []core.ImpedancePoint) float64 {
	total := 0.0
	for i := 1; i < len(traj); i++ {
		total += Between(traj[i-1], traj[i]).Norm()
	}
	return total
}

func DeviationRatio(d Deviation, traj []core.ImpedancePoint) float64 {
	arc := ArcLength(traj)
	if arc == 0 {
		return 0
	}
	return d.Offset / arc
}

func (d Deviation) FormatOffset() string {
	if d.Offset < 1e-4 {
		return "0.0000"
	}
	return formatFixed(d.Offset, 4)
}

func (d Deviation) ZeroOffset() bool {
	return math.Abs(d.Offset) < 1e-6
}
