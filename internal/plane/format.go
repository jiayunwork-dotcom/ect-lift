package plane

import (
	"fmt"
	"strconv"
)

func formatFixed(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	return trimZeros(s)
}

func formatSci(v float64) string {
	return strconv.FormatFloat(v, 'e', 3, 64)
}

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

func FormatRe(v float64) string {
	return formatFixed(v, 6)
}

func FormatIm(v float64) string {
	return formatFixed(v, 6)
}

func FormatAngleDeg(v float64) string {
	return formatFixed(v, 1)
}

func FormatSkinDepthMM(v float64) string {
	return formatFixed(v, 4)
}

func FormatDistance(v float64) string {
	return formatFixed(v, 5)
}

func FormatPass(pass bool) string {
	if pass {
		return "[PASS]"
	}
	return "[FAIL]"
}

func fmtLine(label, value string) string {
	return fmt.Sprintf("%-14s: %s", label, value)
}
