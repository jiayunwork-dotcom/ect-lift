package plane

import (
	"fmt"
	"math"
	"strings"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
)

func PlaneReport(m *core.Model) (string, error) {
	u := m.Units
	d := m.D

	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, d, maxLift/core.Milli, 21)
	if err != nil {
		return "", err
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	measured := defect
	if !m.Case.Defect.Present() {
		measured = ref
	}

	dev := DefaultClassify(measured, traj)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("== ect-lift: %s ==\n", m.Case.Describe()))
	b.WriteString(fmtLine("频率", fmt.Sprintf("%.6f MHz", u.FrequencyMHz())) + "\n")
	b.WriteString(fmtLine("电导率", formatSci(u.SigmaSM)+" S/m") + "\n")
	b.WriteString(fmtLine("磁导率 μr", formatFixed(u.MuR, 3)) + "\n")
	b.WriteString(fmtLine("提离", formatFixed(u.LiftOffMM(), 3)+" mm") + "\n")
	b.WriteString(fmtLine("趋肤深度 δ", FormatSkinDepthMM(core.SkinDepthMM(d.Omega, d.Mu, d.SigmaSM))+" mm") + "\n")
	b.WriteString(fmtLine("空芯参考", fmt.Sprintf("Re=%s Im=%s", FormatRe(core.AirRe), FormatIm(core.AirIm))) + "\n")
	b.WriteString(fmtLine("ReZ", FormatRe(measured.Re)) + "\n")
	b.WriteString(fmtLine("ImZ", FormatIm(measured.Im)) + "\n")

	state := "false"
	if dev.IsDeviated {
		state = "true"
	}
	b.WriteString(fmtLine("偏提离线",
		fmt.Sprintf("%s（角度 %s°，偏移 %s）",
			state, FormatAngleDeg(dev.AngleDeg), dev.FormatOffset())) + "\n")
	return b.String(), nil
}

func ScanReport(m *core.Model) (string, error) {
	u := m.Units
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, m.D, maxLift/core.Milli, 11)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("== ect-lift 提离扫描：%s ==\n", m.Case.Describe()))
	b.WriteString(core.ScanText(traj))
	ref := core.ReferencePoint(u, m.D)
	air := core.AirPoint()
	b.WriteString(fmtLine("首点→空芯距离", FormatDistance(ref.DistanceToAirPoint())) + "\n")
	b.WriteString(fmtLine("末点→空芯距离", FormatDistance(air.DistanceToAirPoint())) + "\n")
	return b.String(), nil
}

func DefectReport(m *core.Model) (string, error) {
	u := m.Units
	d := m.D
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, d, maxLift/core.Milli, 21)
	if err != nil {
		return "", err
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	liftDir := LiftDirection(traj)
	defDir := DefectDirection(ref, defect)
	angle := AngleDeg(liftDir, defDir)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("== ect-lift 缺陷方向：%s ==\n", m.Case.Describe()))
	b.WriteString(fmtLine("参考点(无缺陷)", fmt.Sprintf("Re=%s Im=%s", FormatRe(ref.Re), FormatIm(ref.Im))) + "\n")
	b.WriteString(fmtLine("缺陷点(槽深)", fmt.Sprintf("%.2f mm，Re=%s Im=%s",
		u.SlotDepthMM(), FormatRe(defect.Re), FormatIm(defect.Im))) + "\n")
	b.WriteString(fmtLine("提离线切向角", FormatAngleDeg(core.RadToDeg(atan2Lift(liftDir)))+"°") + "\n")
	b.WriteString(fmtLine("缺陷位移角", FormatAngleDeg(core.RadToDeg(atan2Lift(defDir)))+"°") + "\n")
	b.WriteString(fmtLine("夹角", FormatAngleDeg(angle)+"°") + "\n")

	verdict := "缺陷与提离可分离"
	if angle < DefaultAngleThresholdDeg {
		verdict = "夹角消失：缺陷信号被归因为提离（退化）"
	}
	b.WriteString(fmtLine("判定", verdict) + "\n")
	return b.String(), nil
}

func CrossCheckReport(c *config.Case) (string, error) {
	results, err := RunCrossChecks(c)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("== ect-lift 交叉规则自查 ==\n")
	allPass := true
	for _, r := range results {
		if !r.Pass {
			allPass = false
		}
		b.WriteString(fmt.Sprintf("  %s %s: %s\n", FormatPass(r.Pass), r.Name, r.Detail))
	}
	if allPass {
		b.WriteString("  全部规则通过\n")
	} else {
		b.WriteString("  存在未通过规则\n")
	}
	return b.String(), nil
}

func atan2Lift(v Vector) float64 {
	return math.Atan2(v.DY, v.DX)
}
