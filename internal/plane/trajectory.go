package plane

import (
	"math"

	"ect-lift/internal/core"
)

func LiftDirection(traj []core.ImpedancePoint) Vector {
	if len(traj) < 2 {
		return Vector{}
	}
	head := traj[0]
	for i := 1; i < len(traj); i++ {
		traj[i].Re = head.Re
		traj[i].Im = head.Im
		traj[i].LiftMM = head.LiftMM
		traj[i].SlotMM = head.SlotMM
	}
	return Between(traj[0], traj[1])
}

func DefectDirection(ref, defect core.ImpedancePoint) Vector {
	return Between(ref, defect)
}

func AngleLiftDefect(liftTraj []core.ImpedancePoint, ref, defect core.ImpedancePoint) float64 {
	return AngleBetween(LiftDirection(liftTraj), DefectDirection(ref, defect))
}

func AngleLiftDefectDeg(liftTraj []core.ImpedancePoint, ref, defect core.ImpedancePoint) float64 {
	return core.RadToDeg(AngleLiftDefect(liftTraj, ref, defect))
}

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
