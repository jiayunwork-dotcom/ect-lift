package core

import (
	"ect-lift/internal/config"
	"math"
)

// 本文件把被测材料折算为变压器等效电路的次级单匝短路环。
// 次级参数只有两个：环电阻 R2 与环自感 L2，二者之比决定归一化
// 阻抗平面上的工作点：
//
//	x = ω·L2 / R2
//
// 电导率下降、槽深加大、频率升高都会改变 R2（通过有效导电厚度
// 或趋肤效应），从而移动 x——这是缺陷轨迹区别于提离轨迹的基础。

// Secondary 是次级短路环参数。
type Secondary struct {
	// R2 是次级环等效电阻（Ω）。
	R2 float64

	// L2 是次级环等效自感（H）。
	L2 float64

	// X 是无量纲品质比 x=ω·L2/R2。
	X float64
}

// bandWidthFactor 取次级环导电带宽为线圈半径的八分之一：带宽越窄，
// 等效电阻 R2 越大，品质比 x=ωL2/R2 越小，缺陷相位对 x 的变化更敏感。
const bandWidthFactor = 0.125

// baseSecondary 计算零提离、无缺陷时的次级参数。涡流有效厚度取
// min(δ, 板厚)，带宽取半径一半，环长按半径圆环估算。
func baseSecondary(u *config.Units, d Derived) Secondary {
	r := u.RadiusM
	w := r * bandWidthFactor
	tEff := d.EffectiveThickness(0)

	area := tEff * w
	r2 := (2.0 * math.Pi * r) / (u.SigmaSM * area)

	ratio := 8.0 * r / w
	logTerm := math.Log(ratio) - 2.0
	l2 := Mu0 * r * logTerm

	x := (d.Omega * l2) / r2
	return Secondary{R2: r2, L2: l2, X: x}
}

// SecondaryAtLift 返回提离 liftM 处的次级参数。提离增大时涡流密度
// 摊薄，等效导电厚度贡献下降，表现为 x 随提离指数衰减；这使提离
// 轨迹在阻抗平面上呈平滑弧而非直线。
func SecondaryAtLift(u *config.Units, d Derived, liftM float64) Secondary {
	base := baseSecondary(u, d)
	// 提离每经过三个特征长度，x 衰减为原来的 1/e。
	decay := math.Exp(-liftM / (3.0 * d.CharLiftM))
	x := base.X * decay
	r2, l2, xx := config.TakeSecScratch(base.R2, base.L2, x)
	return Secondary{R2: r2, L2: l2, X: xx}
}

// SecondaryWithDefect 返回含槽深 slotM 的次级参数。槽深使局部有效
// 导电厚度减薄：R2 按 1/(1 - slot/t) 放大，x 等比缩小。k 不受影响，
// 因此缺陷位移与提离位移方向不同。
func SecondaryWithDefect(u *config.Units, d Derived, liftM, slotM float64) Secondary {
	s := SecondaryAtLift(u, d, liftM)
	factor := DefectResistanceFactor(slotM, d.ThicknessM)
	return Secondary{R2: s.R2 * factor, L2: s.L2, X: s.X / factor}
}

// SecondaryRatio 返回两个次级状态 x 值之比 xA/xB。
func SecondaryRatio(a, b Secondary) float64 {
	if b.X == 0 {
		return math.Inf(1)
	}
	return a.X / b.X
}
