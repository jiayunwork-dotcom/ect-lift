package plane

import (
	"math"

	"ect-lift/internal/core"
)

// 本文件提供阻抗平面点的几何工具。点本身复用 core.ImpedancePoint，
// 这里只补充与「轨迹分析」无关的纯几何函数。

// FromComplex 把复数阻抗转换为平面点（实部 Re、虚部 Im）。
func FromComplex(c complex128) core.ImpedancePoint {
	return core.ImpedancePoint{Re: real(c), Im: imag(c)}
}

// Distance 返回两点欧氏距离。
func Distance(a, b core.ImpedancePoint) float64 {
	return math.Hypot(a.Re-b.Re, a.Im-b.Im)
}

// Magnitude 返回点相对原点的模长 √(Re²+Im²)。
func Magnitude(p core.ImpedancePoint) float64 {
	return math.Hypot(p.Re, p.Im)
}

// PhaseDeg 返回点相对实轴正向的相位角（度），范围 (-180, 180]。
func PhaseDeg(p core.ImpedancePoint) float64 {
	return core.RadToDeg(math.Atan2(p.Im, p.Re))
}

// OffsetFrom 返回从 b 指向 a 的向量（等价于 Between(b, a)）。
func OffsetFrom(a, b core.ImpedancePoint) Vector {
	return Vector{DX: a.Re - b.Re, DY: a.Im - b.Im}
}

// NearAir 报告点是否落在空芯点 (1, 0) 的 radius 邻域内。
func NearAir(p core.ImpedancePoint, radius float64) bool {
	return Distance(p, core.AirPoint()) <= radius
}
