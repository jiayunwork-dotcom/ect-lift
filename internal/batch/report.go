package batch

import (
	"fmt"
	"strings"
)

func TextReport(r BatchResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== batch: %d cases, %d ok, %d failed ==\n", r.Total, r.Success, r.Failed)
	for _, row := range r.Results {
		if row.Error != "" {
			fmt.Fprintf(&b, "FAIL  %s: %s\n", row.Name, row.Error)
			continue
		}
		dev := "ok"
		if row.IsDeviated {
			dev = fmt.Sprintf("deviated offset=%.4f", row.Offset)
		}
		fmt.Fprintf(&b, "OK    %s  Re=%.4f Im=%+.5f δ=%.4f mm  %s\n",
			row.Name, row.Re, row.Im, row.SkinDepthMM, dev)
	}
	return b.String()
}

func SummaryLine(r BatchResult) string {
	return fmt.Sprintf("batch %d/%d ok", r.Success, r.Total)
}

func FailedNames(r BatchResult) []string {
	var out []string
	for _, row := range r.Results {
		if row.Error != "" {
			out = append(out, row.Name)
		}
	}
	return out
}

func DeviatedCases(r BatchResult) []string {
	var out []string
	for _, row := range r.Results {
		if row.Error == "" && row.IsDeviated {
			out = append(out, row.Name)
		}
	}
	return out
}
