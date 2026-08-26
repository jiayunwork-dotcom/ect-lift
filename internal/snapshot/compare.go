package snapshot

import (
	"fmt"
	"math"

	"ect-lift/internal/config"
)

type Diff struct {
	Name    string  `json:"name"`
	Field   string  `json:"field"`
	Want    float64 `json:"want"`
	Got     float64 `json:"got"`
	Tol     float64 `json:"tol"`
	AbsDiff float64 `json:"abs_diff"`
}

func CompareRecords(want, got Record, tol float64) []Diff {
	if tol <= 0 {
		tol = 1e-9
	}
	var diffs []Diff
	if want.Name != got.Name {
		return []Diff{{Name: want.Name, Field: "name", Want: 0, Got: 0, Tol: tol}}
	}
	checks := []struct {
		field string
		a, b  float64
	}{
		{"re_z", want.Re, got.Re},
		{"im_z", want.Im, got.Im},
		{"skin_depth_mm", want.SkinDepthMM, got.SkinDepthMM},
		{"offset", want.Offset, got.Offset},
		{"angle_deg", want.AngleDeg, got.AngleDeg},
	}
	for _, c := range checks {
		d := math.Abs(c.a - c.b)
		if d > tol {
			diffs = append(diffs, Diff{
				Name: want.Name, Field: c.field,
				Want: c.a, Got: c.b, Tol: tol, AbsDiff: d,
			})
		}
	}
	if want.IsDeviated != got.IsDeviated {
		diffs = append(diffs, Diff{Name: want.Name, Field: "is_deviated"})
	}
	return diffs
}

func VerifyFile(path string, cases []*config.Case, tol float64) error {
	stored, err := ReadFile(path)
	if err != nil {
		return err
	}
	if len(stored.Records) != len(cases) {
		return fmt.Errorf("snapshot: record count %d != cases %d", len(stored.Records), len(cases))
	}
	for i, c := range cases {
		fresh, err := ComputeRecord(c)
		if err != nil {
			return fmt.Errorf("snapshot: recompute %d: %w", i, err)
		}
		diffs := CompareRecords(stored.Records[i], fresh, tol)
		if len(diffs) > 0 {
			return fmt.Errorf("snapshot: case %d mismatch: %v", i, diffs[0])
		}
	}
	return nil
}
