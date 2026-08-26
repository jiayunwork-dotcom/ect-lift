package core

const (
	AirRe = 1.0
	AirIm = 0.0
)

type ImpedancePoint struct {
	LiftMM float64

	SlotMM float64

	Re float64
	Im float64
}

func AirPoint() ImpedancePoint {
	return ImpedancePoint{Re: AirRe, Im: AirIm}
}

func MakePoint(liftMM, slotMM, re, im float64) ImpedancePoint {
	return ImpedancePoint{LiftMM: liftMM, SlotMM: slotMM, Re: re, Im: im}
}

func (p ImpedancePoint) DistanceToAirPoint() float64 {
	return AirProximity(p.Re, p.Im)
}
