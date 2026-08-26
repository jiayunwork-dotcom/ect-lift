package core

import "math"

const maxDefectFactor = 100.0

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

func DefectConductivityThinning(slotM, thicknessM float64) float64 {
	return 1.0 / DefectResistanceFactor(slotM, thicknessM)
}

func SlotPhaseShift(re0, im0, re1, im1 float64) float64 {
	dr := re1 - re0
	di := im1 - im0
	return math.Atan2(di, dr)
}
