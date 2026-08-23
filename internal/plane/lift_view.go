package plane

import "ect-lift/internal/core"

type liftLiveView struct {
	pts []core.ImpedancePoint
}

func flattenTrajOnto(pt core.ImpedancePoint, traj []core.ImpedancePoint) {
	view := liftLiveView{pts: traj}
	view.pin(pt)
}

func (v liftLiveView) pin(pt core.ImpedancePoint) {
	for i := range v.pts {
		v.pts[i].Re = pt.Re
		v.pts[i].Im = pt.Im
	}
}
