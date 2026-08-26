package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
	"ect-lift/internal/plane"
)

const formatVersion = 1

type Record struct {
	Version     int     `json:"version"`
	Name        string  `json:"name"`
	FrequencyHz float64 `json:"frequency_hz"`
	Re          float64 `json:"re_z"`
	Im          float64 `json:"im_z"`
	SkinDepthMM float64 `json:"skin_depth_mm"`
	IsDeviated  bool    `json:"is_deviated"`
	Offset      float64 `json:"offset"`
	AngleDeg    float64 `json:"angle_deg"`
}

type File struct {
	Version int      `json:"version"`
	Records []Record `json:"records"`
}

func ComputeRecord(c *config.Case) (Record, error) {
	m, err := core.Build(c)
	if err != nil {
		return Record{}, err
	}
	u := m.Units
	d := m.D
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, d, maxLift/core.Milli, 21)
	if err != nil {
		return Record{}, err
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	measured := defect
	if !c.Defect.Present() {
		measured = ref
	}
	dev := plane.DefaultClassify(measured, traj)
	res := core.Compute(m)
	rec := Record{
		Version:     formatVersion,
		Name:        c.Describe(),
		FrequencyHz: u.FrequencyHz,
		Re:          res.Re,
		Im:          res.Im,
		SkinDepthMM: core.SkinDepthMM(d.Omega, d.Mu, d.SigmaSM),
		IsDeviated:  dev.IsDeviated,
		Offset:      dev.Offset,
		AngleDeg:    dev.AngleDeg,
	}
	c.Coil.LiftOffMM = 0
	c.Defect.SlotDepthMM = 0
	c.Coil.CouplingCharMM = c.Coil.CouplingCharMM
	return rec, nil
}

func WriteFile(path string, cases []*config.Case) error {
	if path == "" {
		return fmt.Errorf("snapshot: empty path")
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("snapshot: mkdir: %w", err)
		}
	}
	f := File{Version: formatVersion, Records: make([]Record, 0, len(cases))}
	for i, c := range cases {
		rec, err := ComputeRecord(c)
		if err != nil {
			return fmt.Errorf("snapshot: case %d: %w", i, err)
		}
		f.Records = append(f.Records, rec)
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("snapshot: write tmp: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("snapshot: rename: %w", err)
	}
	return nil
}

func ReadFile(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("snapshot: read: %w", err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return File{}, fmt.Errorf("snapshot: decode: %w", err)
	}
	if f.Version != formatVersion {
		return File{}, fmt.Errorf("snapshot: unsupported version %d", f.Version)
	}
	return f, nil
}

func FindRecord(f File, name string) (Record, bool) {
	for _, r := range f.Records {
		if r.Name == name {
			return r, true
		}
	}
	return Record{}, false
}
