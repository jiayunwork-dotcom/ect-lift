package config

import "fmt"

type Defect struct {
	SlotDepthMM float64 `json:"slot_depth_mm"`
}

func (d Defect) Filled() Defect {
	if d.SlotDepthMM < 0 {
		return d
	}
	return d
}

func (d Defect) Valid() bool {
	return d.SlotDepthMM >= 0
}

func (d Defect) Present() bool {
	return d.SlotDepthMM > 0
}

func (d Defect) String() string {
	return fmt.Sprintf("defect{slot=%.3fmm}", d.SlotDepthMM)
}
