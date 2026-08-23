package plane

import (
	"fmt"
	"strconv"
)

// 本文件提供报表数值格式化。CLI 输出追求稳定可复现：固定小数位、
// 去掉尾零，科学计数用于量级跨度过大的物理量。

// formatFixed 把 v 格式化为固定小数位并去掉无意义的尾零。
func formatFixed(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	return trimZeros(s)
}

// formatSci 把 v 格式化为科学计数法，3 位有效数字。
func formatSci(v float64) string {
	return strconv.FormatFloat(v, 'e', 3, 64)
}

// trimZeros 去掉小数部分末尾的零（保留至少一位小数）。
func trimZeros(s string) string {
	if !containsByte(s, '.') {
		return s
	}
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}

func containsByte(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return true
		}
	}
	return false
}

// FormatRe 格式化归一化实部，6 位小数。
func FormatRe(v float64) string {
	return formatFixed(v, 6)
}

// FormatIm 格式化归一化虚部，6 位小数。
func FormatIm(v float64) string {
	return formatFixed(v, 6)
}

// FormatAngleDeg 格式化角度（度），1 位小数。
func FormatAngleDeg(v float64) string {
	return formatFixed(v, 1)
}

// FormatSkinDepthMM 格式化趋肤深度（mm），4 位有效小数。
func FormatSkinDepthMM(v float64) string {
	return formatFixed(v, 4)
}

// FormatDistance 格式化距离类量，5 位小数。
func FormatDistance(v float64) string {
	return formatFixed(v, 5)
}

// FormatPass 返回 [PASS]/[FAIL] 标记。
func FormatPass(pass bool) string {
	if pass {
		return "[PASS]"
	}
	return "[FAIL]"
}

// fmtLine 是报表左列宽度统一的辅助函数。
func fmtLine(label, value string) string {
	return fmt.Sprintf("%-14s: %s", label, value)
}
