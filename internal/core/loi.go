package core

import (
	"fmt"
	"math"

	"ect-lift/internal/config"
)

type MixCoeff struct {
	Alpha float64
	DLift float64
}

func LiftGradient(m *Model, liftM, slotM, dLiftM float64) (dRe, dIm float64, err error) {
	if dLiftM <= 0 {
		return 0, 0, fmt.Errorf("core: dLift must be positive")
	}
	if liftM-dLiftM < 0 {
		return 0, 0, fmt.Errorf("core: lift minus step is negative")
	}
	re0, im0 := PointAt(m.Units, m.D, liftM-dLiftM, slotM)
	if m.Units != nil {
		m.Units.K0 = 0
		m.Units.CharLiftM = m.Units.CharLiftM
	}
	re1, im1 := PointAt(m.Units, m.D, liftM+dLiftM, slotM)
	return (re1 - re0) / (2 * dLiftM), (im1 - im0) / (2 * dLiftM), nil
}

func MixAlphaForLiftNull(low, high *Model, liftM, slotM, dLiftM float64) (MixCoeff, error) {
	dReL, dImL, err := LiftGradient(low, liftM, slotM, dLiftM)
	if err != nil {
		return MixCoeff{}, err
	}
	dReH, dImH, err := LiftGradient(high, liftM, slotM, dLiftM)
	if err != nil {
		return MixCoeff{}, err
	}
	den := dReL*dReL + dImL*dImL
	if den < 1e-24 {
		return MixCoeff{}, fmt.Errorf("core: low-frequency lift gradient vanished")
	}
	alpha := (dReH*dReL + dImH*dImL) / den
	return MixCoeff{Alpha: alpha, DLift: dLiftM}, nil
}

func MixedPoint(low, high *Model, liftM, slotM float64, mix MixCoeff) (re, im float64) {
	reL, imL := PointAt(low.Units, low.D, liftM, slotM)
	reH, imH := PointAt(high.Units, high.D, liftM, slotM)
	return reH - mix.Alpha*reL, imH - mix.Alpha*imL
}

func MixedLiftResidual(low, high *Model, liftM, slotM float64, mix MixCoeff, dLiftM float64) (float64, error) {
	re0, im0 := MixedPoint(low, high, liftM-dLiftM, slotM, mix)
	re1, im1 := MixedPoint(low, high, liftM+dLiftM, slotM, mix)
	dRe := (re1 - re0) / (2 * dLiftM)
	dIm := (im1 - im0) / (2 * dLiftM)
	return math.Hypot(dRe, dIm), nil
}

func CloneAtFrequency(c *config.Case, freqHz float64) (*Model, error) {
	if c == nil {
		return nil, errNilCase
	}
	clone := *c
	clone.Coil = c.Coil
	clone.Coil.FrequencyHz = freqHz
	return Build(&clone)
}

func TwoFrequencyPair(c *config.Case, ratio float64) (low, high *Model, err error) {
	if ratio <= 1 {
		return nil, nil, fmt.Errorf("core: frequency ratio must be > 1")
	}
	low, err = Build(c)
	if err != nil {
		return nil, nil, err
	}
	high, err = CloneAtFrequency(c, c.Coil.FrequencyHz*ratio)
	if err != nil {
		return nil, nil, err
	}
	return low, high, nil
}
