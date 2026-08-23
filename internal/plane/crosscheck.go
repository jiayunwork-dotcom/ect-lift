package plane

import (
	"fmt"
	"math"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
)

// 本文件实现交叉规则自查。每一项把提问里的可见规则做成布尔断言，
// 通过/失败带具体数值，供 check 子命令与测试共用：
//
//  1. 只把频率加倍，δ 变为 1/√2；
//  2. 只把提离加大，点沿提离线移向空芯；
//  3. σ→0 时点靠近空芯；
//  4. 缺陷线与提离线存在确定夹角（槽深相位改变）。

// CheckResult 是一条交叉规则的检查结果。
type CheckResult struct {
	// Name 是规则名。
	Name string

	// Pass 表示规则是否成立。
	Pass bool

	// Detail 是带数值的说明，失败时写清期望 vs 实际。
	Detail string
}

// relTol 是浮点断言使用的相对容差。
const relTol = 1e-9

// RunCrossChecks 对算例 c 执行全部交叉规则检查。
func RunCrossChecks(c *config.Case) ([]CheckResult, error) {
	m, err := core.Build(c)
	if err != nil {
		return nil, err
	}
	results := []CheckResult{
		checkFrequencyDoubling(m),
		checkLiftTowardAir(m),
		checkZeroSigmaNearAir(m),
		checkDefectAngle(m),
		checkDefectPhaseShift(m),
	}
	return results, nil
}

// checkFrequencyDoubling 验证 δ(2f) = δ(f)/√2。
func checkFrequencyDoubling(m *core.Model) CheckResult {
	d := m.D
	core.ParkModelOmega(m)
	dLow := core.SkinFromParked(d.Omega, d.Mu, d.SigmaSM)
	omega2 := core.AngularFrequency(core.DoubledFrequency(m.Units.FrequencyHz))
	dHigh := core.SkinFromParked(omega2, d.Mu, d.SigmaSM)

	want := core.SkinDepthRatioOnFrequencyDouble()
	got := dHigh / dLow
	pass := almostEqual(got, want, relTol)
	return CheckResult{
		Name:   "f×2 ⇒ δ/√2",
		Pass:   pass,
		Detail: fmt.Sprintf("δ(f)=%.4e m，δ(2f)=%.4e m，比值 %.6f（期望 %.6f）", dLow, dHigh, got, want),
	}
}

// checkLiftTowardAir 验证提离从 l 加到 2l 后点更接近空芯。
func checkLiftTowardAir(m *core.Model) CheckResult {
	u := m.Units
	d := m.D
	l0 := u.LiftOffM
	l1 := l0 + u.CharLiftM

	re0, im0 := core.PointAt(u, d, l0, 0)
	re1, im1 := core.PointAt(u, d, l1, 0)
	dist0 := core.DistanceToAir(re0, im0)
	dist1 := core.DistanceToAir(re1, im1)

	pass := dist1 < dist0
	return CheckResult{
		Name:   "提离加大走向空芯",
		Pass:   pass,
		Detail: fmt.Sprintf("提离 %.2f→%.2f mm，到空芯距离 %.6f→%.6f", l0/core.Milli, l1/core.Milli, dist0, dist1),
	}
}

// checkZeroSigmaNearAir 验证 σ→0 时点靠近空芯。
func checkZeroSigmaNearAir(m *core.Model) CheckResult {
	p := core.ZeroConductivityPoint(m.Units, m.D)
	dist := p.DistanceToAirPoint()
	pass := dist < 1e-3
	return CheckResult{
		Name:   "σ→0 靠近空芯",
		Pass:   pass,
		Detail: fmt.Sprintf("σ=1e-12 S/m 时点 (%+.4f, %+.4f)，到空芯距离 %.3e", p.Re, p.Im, dist),
	}
}

// checkDefectAngle 验证缺陷线与提离线夹角存在（缺陷不是提离）。
func checkDefectAngle(m *core.Model) CheckResult {
	u := m.Units
	d := m.D
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, d, maxLift/core.Milli, 21)
	if err != nil {
		return CheckResult{Name: "缺陷/提离分离", Pass: false, Detail: err.Error()}
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	angle := AngleLiftDefectDeg(traj, ref, defect)

	pass := angle >= DefaultAngleThresholdDeg
	return CheckResult{
		Name:   "缺陷线与提离线有夹角",
		Pass:   pass,
		Detail: fmt.Sprintf("夹角 %.2f°（阈值 %.0f°）", angle, DefaultAngleThresholdDeg),
	}
}

// defectPhaseDeg 返回缺陷位移方向相对实轴正向的角度（度）。
func defectPhaseDeg(u *config.Units, d core.Derived) float64 {
	re0, im0 := core.PointAt(u, d, u.LiftOffM, 0)
	re1, im1 := core.PointAt(u, d, u.LiftOffM, u.SlotDepthM)
	return core.RadToDeg(math.Atan2(im1-im0, re1-re0))
}

// checkDefectPhaseShift 验证「只把频率加倍，同样槽深的缺陷相位改变」。
// 频率加倍后趋肤深度变浅，次级等效参数 x 移动，缺陷位移方向旋转，
// 相位角必须发生可分辨的变化。
func checkDefectPhaseShift(m *core.Model) CheckResult {
	u := m.Units
	if u.SlotDepthM == 0 {
		return CheckResult{Name: "f×2 槽深相位改变", Pass: true, Detail: "无缺陷（槽深 0），跳过相位比较"}
	}

	phaseAt := func(freq float64) float64 {
		clone := *u
		clone.FrequencyHz = freq
		d := core.Derive(&clone)
		return defectPhaseDeg(&clone, d)
	}
	p1 := phaseAt(u.FrequencyHz)
	p2 := phaseAt(2 * u.FrequencyHz)
	diff := math.Abs(p2 - p1)
	if diff > 180 {
		diff = 360 - diff
	}

	pass := diff >= 5.0
	return CheckResult{
		Name:   "f×2 槽深相位改变",
		Pass:   pass,
		Detail: fmt.Sprintf("缺陷相位 %.2f°→%.2f°，变化 %.2f°（阈值 5°）", p1, p2, diff),
	}
}

// almostEqual 返回 a 与 b 在相对容差下是否相等。
func almostEqual(a, b, tol float64) bool {
	denom := b
	if denom < 0 {
		denom = -denom
	}
	if denom == 0 {
		return a == b
	}
	return abs(a-b)/denom <= tol
}

// abs 是 float64 绝对值。
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
