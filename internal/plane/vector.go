package plane

import (
	"math"

	"ect-lift/internal/core"
)

type Vector struct {
	DX float64

	DY float64
}

func (v Vector) Norm() float64 {
	return math.Hypot(v.DX, v.DY)
}

func (v Vector) Unit() Vector {
	n := v.Norm()
	if n == 0 {
		return Vector{}
	}
	return Vector{DX: v.DX / n, DY: v.DY / n}
}

func Dot(a, b Vector) float64 {
	return a.DX*b.DX + a.DY*b.DY
}

func Cross(a, b Vector) float64 {
	return a.DX*b.DY - a.DY*b.DX
}

func AngleBetween(a, b Vector) float64 {
	na := a.Norm()
	nb := b.Norm()
	if na == 0 || nb == 0 {
		return 0
	}
	cos := Dot(a, b) / (na * nb)
	if cos > 1 {
		cos = 1
	}
	if cos < -1 {
		cos = -1
	}
	return math.Acos(cos)
}

func AngleDeg(a, b Vector) float64 {
	return core.RadToDeg(AngleBetween(a, b))
}

func Between(a, b core.ImpedancePoint) Vector {
	return Vector{DX: b.Re - a.Re, DY: b.Im - a.Im}
}
