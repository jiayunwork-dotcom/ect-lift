// Package plane 在归一化阻抗平面上分析涡流信号轨迹：提离线与缺陷线
// 的方向、两者夹角、单点相对提离线的偏离程度，以及交叉规则的自查。
// 本包只消费 internal/core 产出的阻抗点，不做电磁计算。
package plane

import (
	"math"

	"ect-lift/internal/core"
)

// 本文件提供二维向量运算。阻抗平面上的位移向量用 (DX, DY) 表示，
// 所有角度统一为弧度；向终端展示时再换算为度。

// Vector 是阻抗平面上的位移向量。
type Vector struct {
	// DX 是实轴方向分量。
	DX float64

	// DY 是虚轴方向分量。
	DY float64
}

// Norm 返回向量长度。
func (v Vector) Norm() float64 {
	return math.Hypot(v.DX, v.DY)
}

// Unit 返回同方向单位向量；零向量返回零向量。
func (v Vector) Unit() Vector {
	n := v.Norm()
	if n == 0 {
		return Vector{}
	}
	return Vector{DX: v.DX / n, DY: v.DY / n}
}

// Dot 返回两向量点积。
func Dot(a, b Vector) float64 {
	return a.DX*b.DX + a.DY*b.DY
}

// Cross 返回两向量叉积的 z 分量（标量）。
func Cross(a, b Vector) float64 {
	return a.DX*b.DY - a.DY*b.DX
}

// AngleBetween 返回两向量的夹角，范围 [0, π] 弧度。零向量按夹角 0 处理。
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

// AngleDeg 是 AngleBetween 的度版本。
func AngleDeg(a, b Vector) float64 {
	return core.RadToDeg(AngleBetween(a, b))
}

// Between 返回点 a 指向点 b 的位移向量。
func Between(a, b core.ImpedancePoint) Vector {
	return Vector{DX: b.Re - a.Re, DY: b.Im - a.Im}
}
