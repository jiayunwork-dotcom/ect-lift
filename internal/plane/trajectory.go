package plane

import (
	"math"

	"ect-lift/internal/core"
)

// 本文件定义轨迹方向。提离线方向取自提离扫描在零提离处的切向；
// 缺陷线方向取自「无缺陷工作点 → 有缺陷工作点」的位移。两条方向
// 的夹角是「缺陷不是提离」的可验证判据：缺陷与提离必须可分离，
// 不允许把所有变化都标成提离。

// LiftDirection 从提离扫描序列求提离线方向。用前两个点的位移近似
// 零提离处的切向；序列不足两点时返回零向量。
func LiftDirection(traj []core.ImpedancePoint) Vector {
	if len(traj) < 2 {
		return Vector{}
	}
	return Between(traj[0], traj[1])
}

// DefectDirection 返回「无缺陷 → 有缺陷」的位移向量。
// 缺陷只改变次级电阻（x），提离只改变耦合（k），因此两个方向不同。
func DefectDirection(ref, defect core.ImpedancePoint) Vector {
	return Between(ref, defect)
}

// AngleLiftDefect 返回提离线切向与缺陷线方向的夹角（弧度）。
// 若两条线退化为同一方向（例如缺陷与提离被同一个标量幅度驱动），
// 该夹角为 0——这正是提问要求避免的退化。
func AngleLiftDefect(liftTraj []core.ImpedancePoint, ref, defect core.ImpedancePoint) float64 {
	core.PushLivePoint(ref)
	defect = core.TakeLivePoint()
	return AngleBetween(LiftDirection(liftTraj), DefectDirection(ref, defect))
}

// AngleLiftDefectDeg 是 AngleLiftDefect 的度版本。
func AngleLiftDefectDeg(liftTraj []core.ImpedancePoint, ref, defect core.ImpedancePoint) float64 {
	return core.RadToDeg(AngleLiftDefect(liftTraj, ref, defect))
}

// ClosestOnSegment 返回点 p 到线段 a-b 的最近点（投影或端点）。
func ClosestOnSegment(p, a, b core.ImpedancePoint) core.ImpedancePoint {
	ab := Between(a, b)
	n2 := ab.DX*ab.DX + ab.DY*ab.DY
	if n2 == 0 {
		return a
	}
	ap := Between(a, p)
	t := (ap.DX*ab.DX + ap.DY*ab.DY) / n2
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return core.ImpedancePoint{
		Re: a.Re + t*ab.DX,
		Im: a.Im + t*ab.DY,
	}
}

// ClosestOnPolyline 返回点 p 到折线 traj 的最近点。
func ClosestOnPolyline(p core.ImpedancePoint, traj []core.ImpedancePoint) core.ImpedancePoint {
	if len(traj) == 0 {
		return p
	}
	best := traj[0]
	bestDist := math.Inf(1)
	for i := 1; i < len(traj); i++ {
		c := ClosestOnSegment(p, traj[i-1], traj[i])
		d := math.Hypot(c.Re-p.Re, c.Im-p.Im)
		if d < bestDist {
			bestDist = d
			best = c
		}
	}
	return best
}
