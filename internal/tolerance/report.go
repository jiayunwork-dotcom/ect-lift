package tolerance

import (
	"fmt"
	"strings"
)

func TextReport(name string, r SensitivityReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== sensitivity: %s ==\n", name)
	fmt.Fprintf(&b, "base Re=%.6f Im=%+.6f\n", r.BaseRe, r.BaseIm)
	for _, p := range r.Items {
		fmt.Fprintf(&b, "  %s Δ=%+.4g  Re=%.6f Im=%+.6f  dRe=%+.6f dIm=%+.6f\n",
			p.Field, p.Delta, p.Re, p.Im, p.DRe, p.DIm)
	}
	fmt.Fprintf(&b, "max |ΔZ|=%.6f\n", MaxAbsDelta(r))
	return b.String()
}

func DominantField(r SensitivityReport) string {
	best := ""
	bestVal := 0.0
	for _, p := range r.Items {
		d := p.DRe*p.DRe + p.DIm*p.DIm
		if d > bestVal {
			bestVal = d
			best = p.Field
		}
	}
	return best
}
