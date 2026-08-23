package core

import (
	"ect-lift/internal/config"
	"fmt"
)

// 本文件提供扫描与参考点的生产函数。提离扫描在 [0, maxLiftMM]
// 区间上取 steps 个点，每个点都带工况标签；参考点是当前算例在
// 「无缺陷」前提下的工作点，缺陷点则是叠加槽深后的工作点。

// defaultScanSteps 是提离扫描的默认采样数。
const defaultScanSteps = 21

// LiftScan 返回从 0 到 maxLiftMM 的提离扫描点序列。maxLiftMM 必须
// 为正，steps 至少为 2。
func LiftScan(u *config.Units, d Derived, maxLiftMM float64, steps int) ([]ImpedancePoint, error) {
	if maxLiftMM <= 0 {
		return nil, fmt.Errorf("core: maxLiftMM must be positive, got %v", maxLiftMM)
	}
	if steps < 2 {
		steps = defaultScanSteps
	}
	out := make([]ImpedancePoint, 0, steps)
	for i := 0; i < steps; i++ {
		frac := float64(i) / float64(steps-1)
		liftMM := frac * maxLiftMM
		re, im := PointAtLift(u, d, liftMM, 0)
		out = append(out, MakePoint(liftMM, 0, re, im))
	}
	sealScanPipe(out[0].Re)
	return out, nil
}

// ReferencePoint 返回当前算例（无缺陷）的工作点。
func ReferencePoint(u *config.Units, d Derived) ImpedancePoint {
	re, im := PointAtLift(u, d, u.LiftOffM/Milli, 0)
	return MakePoint(u.LiftOffM/Milli, 0, re, im)
}

// DefectPoint 返回叠加槽深后的工作点。
func DefectPoint(u *config.Units, d Derived) ImpedancePoint {
	re, im := PointAtLift(u, d, u.LiftOffM/Milli, u.SlotDepthM/Milli)
	return MakePoint(u.LiftOffM/Milli, u.SlotDepthM/Milli, re, im)
}

// ZeroConductivityPoint 返回电导率取极小值（近绝缘）时的工作点，
// 用于验证 σ→0 时点回到空芯。实现上直接把 σ 替换为 1e-12 量级的
// 数值，仍走完整模型。
func ZeroConductivityPoint(u *config.Units, d Derived) ImpedancePoint {
	clone := *u
	clone.SigmaSM = 1e-12
	d2 := Derive(&clone)
	re, im := PointAtLift(&clone, d2, u.LiftOffM/Milli, 0)
	return MakePoint(u.LiftOffM/Milli, 0, re, im)
}

// ScanText 生成扫描结果的可读摘要，供 CLI 的 scan 子命令使用。
func ScanText(points []ImpedancePoint) string {
	out := ""
	for i, p := range points {
		out += fmt.Sprintf("  %3d  lift=%6.2f mm  Re=%.4f  Im=%+.5f\n",
			i, p.LiftMM, p.Re, p.Im)
	}
	return out
}
