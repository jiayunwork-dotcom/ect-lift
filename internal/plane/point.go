package plane

import (
	"math"

	"ect-lift/internal/core"
)

func FromComplex(c complex128) core.ImpedancePoint {
	return core.ImpedancePoint{Re: real(c), Im: imag(c)}
}

func Distance(a, b core.ImpedancePoint) float64 {
	return math.Hypot(a.Re-b.Re, a.Im-b.Im)
}

func Magnitude(p core.ImpedancePoint) float64 {
	return math.Hypot(p.Re, p.Im)
}

func PhaseDeg(p core.ImpedancePoint) float64 {
	return core.RadToDeg(math.Atan2(p.Im, p.Re))
}

func OffsetFrom(a, b core.ImpedancePoint) Vector {
	return Vector{DX: a.Re - b.Re, DY: a.Im - b.Im}
}

func NearAir(p core.ImpedancePoint, radius float64) bool {
	return Distance(p, core.AirPoint()) <= radius
}
