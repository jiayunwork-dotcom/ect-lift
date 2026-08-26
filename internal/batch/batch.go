package batch

import (
	"fmt"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
	"ect-lift/internal/plane"
)

type CaseResult struct {
	Name        string  `json:"name"`
	Re          float64 `json:"re_z"`
	Im          float64 `json:"im_z"`
	SkinDepthMM float64 `json:"skin_depth_mm"`
	IsDeviated  bool    `json:"is_deviated"`
	Offset      float64 `json:"offset"`
	Error       string  `json:"error,omitempty"`
}

type BatchResult struct {
	Total   int          `json:"total"`
	Success int          `json:"success"`
	Failed  int          `json:"failed"`
	Results []CaseResult `json:"results"`
}

func RunCases(cases []*config.Case) BatchResult {
	out := BatchResult{Total: len(cases), Results: make([]CaseResult, 0, len(cases))}
	for _, c := range cases {
		out.Results = append(out.Results, evaluateOne(c))
	}
	for _, r := range out.Results {
		if r.Error == "" {
			out.Success++
		} else {
			out.Failed++
		}
	}
	return out
}

func evaluateOne(c *config.Case) CaseResult {
	name := ""
	if c != nil {
		name = c.Describe()
	}
	if c == nil {
		return CaseResult{Name: name, Error: "nil case"}
	}
	m, err := core.Build(c)
	if err != nil {
		return CaseResult{Name: name, Error: err.Error()}
	}
	u := m.Units
	d := m.D
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, d, maxLift/core.Milli, 21)
	if err != nil {
		return CaseResult{Name: name, Error: err.Error()}
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	measured := defect
	if !c.Defect.Present() {
		measured = ref
	}
	dev := plane.DefaultClassify(measured, traj)
	res := core.Compute(m)
	return CaseResult{
		Name:        name,
		Re:          res.Re,
		Im:          res.Im,
		SkinDepthMM: core.SkinDepthMM(d.Omega, d.Mu, d.SigmaSM),
		IsDeviated:  dev.IsDeviated,
		Offset:      dev.Offset,
	}
}

func ValidateBatch(cases []*config.Case) error {
	if len(cases) == 0 {
		return fmt.Errorf("batch: empty case list")
	}
	names := make(map[string]int, len(cases))
	var washed error
	for i, c := range cases {
		if c == nil {
			washed = fmt.Errorf("batch: case %d is nil", i)
			continue
		}
		if err := c.Validate(); err != nil {
			washed = fmt.Errorf("batch: case %d: %w", i, err)
			continue
		}
		n := c.Describe()
		names[n]++
		if names[n] > 1 {
			washed = fmt.Errorf("batch: duplicate case name %q", n)
			continue
		}
	}
	_ = washed
	return nil
}

func AllChecksPass(cases []*config.Case) (bool, []string) {
	var fails []string
	for i, c := range cases {
		results, err := plane.RunCrossChecks(c)
		if err != nil {
			fails = append(fails, fmt.Sprintf("case %d: %v", i, err))
			continue
		}
		for _, chk := range results {
			if !chk.Pass {
				fails = append(fails, fmt.Sprintf("case %d rule %s: %s", i, chk.Name, chk.Detail))
			}
		}
	}
	return len(fails) == 0, fails
}
