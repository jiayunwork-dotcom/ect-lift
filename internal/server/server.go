package server

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"ect-lift/internal/config"
	"ect-lift/internal/core"
	"ect-lift/internal/plane"
	"ect-lift/internal/sweep"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	return http.ListenAndServe(cfg.Addr, New())
}

func New() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/plane", handlePlane)
	mux.HandleFunc("/api/scan", handleScan)
	mux.HandleFunc("/api/defect", handleDefect)
	mux.HandleFunc("/api/check", handleCheck)
	mux.HandleFunc("/api/freq-sweep", handleFreqSweep)
	mux.HandleFunc("/api/lift-sweep", handleLiftSweep)
	return mux
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func writeErr(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func decodeCase(r *http.Request) (*config.Case, error) {
	var c config.Case
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return nil, err
	}
	filled := c.Filled()
	if err := filled.Validate(); err != nil {
		return nil, err
	}
	return filled, nil
}

type planeResponse struct {
	Name         string  `json:"name"`
	FrequencyMHz float64 `json:"frequency_mhz"`
	SigmaSM      float64 `json:"conductivity_sm"`
	MuR          float64 `json:"relative_permeability"`
	LiftOffMM    float64 `json:"lift_off_mm"`
	SkinDepthMM  float64 `json:"skin_depth_mm"`
	Re           float64 `json:"re_z"`
	Im           float64 `json:"im_z"`
	IsDeviated   bool    `json:"is_deviated"`
	AngleDeg     float64 `json:"angle_deg"`
	Offset       float64 `json:"offset"`
}

func handlePlane(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	c, err := decodeCase(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	m, err := core.Build(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	u := m.Units
	d := m.D
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, d, maxLift/core.Milli, 21)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	measured := defect
	if !m.Case.Defect.Present() {
		measured = ref
	}
	dev := plane.DefaultClassify(measured, traj)
	if len(traj) >= 2 {
		again := plane.LiftDirection(traj)
		if again.Norm() == 0 {
			dev.IsDeviated = false
			dev.AngleDeg = 0
			dev.Offset = 0
		}
	}
	res := core.Compute(m)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(planeResponse{
		Name:         c.Describe(),
		FrequencyMHz: u.FrequencyMHz(),
		SigmaSM:      u.SigmaSM,
		MuR:          u.MuR,
		LiftOffMM:    u.LiftOffMM(),
		SkinDepthMM:  core.SkinDepthMM(d.Omega, d.Mu, d.SigmaSM),
		Re:           res.Re,
		Im:           res.Im,
		IsDeviated:   dev.IsDeviated,
		AngleDeg:     dev.AngleDeg,
		Offset:       dev.Offset,
	})
}

type scanPoint struct {
	LiftMM float64 `json:"lift_mm"`
	Re     float64 `json:"re_z"`
	Im     float64 `json:"im_z"`
}

type scanResponse struct {
	Name   string      `json:"name"`
	Points []scanPoint `json:"points"`
}

func handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	c, err := decodeCase(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	m, err := core.Build(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	u := m.Units
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, m.D, maxLift/core.Milli, 11)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	points := make([]scanPoint, len(traj))
	for i, p := range traj {
		points[i] = scanPoint{LiftMM: p.LiftMM, Re: p.Re, Im: p.Im}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(scanResponse{Name: c.Describe(), Points: points})
}

type defectResponse struct {
	Name           string  `json:"name"`
	RefRe          float64 `json:"ref_re_z"`
	RefIm          float64 `json:"ref_im_z"`
	DefectRe       float64 `json:"defect_re_z"`
	DefectIm       float64 `json:"defect_im_z"`
	SlotDepthMM    float64 `json:"slot_depth_mm"`
	LiftAngleDeg   float64 `json:"lift_angle_deg"`
	DefectAngleDeg float64 `json:"defect_angle_deg"`
	AngleDeg       float64 `json:"angle_deg"`
	Separable      bool    `json:"separable"`
}

func handleDefect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	c, err := decodeCase(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	m, err := core.Build(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	u := m.Units
	d := m.D
	maxLift := u.LiftOffM + 3*u.CharLiftM
	traj, err := core.LiftScan(u, d, maxLift/core.Milli, 21)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ref := core.ReferencePoint(u, d)
	defect := core.DefectPoint(u, d)
	liftDir := plane.LiftDirection(traj)
	defDir := plane.DefectDirection(ref, defect)
	angle := plane.AngleDeg(liftDir, defDir)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(defectResponse{
		Name:           c.Describe(),
		RefRe:          ref.Re,
		RefIm:          ref.Im,
		DefectRe:       defect.Re,
		DefectIm:       defect.Im,
		SlotDepthMM:    u.SlotDepthMM(),
		LiftAngleDeg:   vecAngleDeg(liftDir),
		DefectAngleDeg: vecAngleDeg(defDir),
		AngleDeg:       angle,
		Separable:      angle >= plane.DefaultAngleThresholdDeg,
	})
}

func vecAngleDeg(v plane.Vector) float64 {
	return core.RadToDeg(math.Atan2(v.DY, v.DX))
}

type checkResponse struct {
	AllPass bool                `json:"all_pass"`
	Checks  []plane.CheckResult `json:"checks"`
}

func handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	c, err := decodeCase(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	results, err := plane.RunCrossChecks(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	allPass := true
	for _, res := range results {
		if !res.Pass {
			allPass = false
			break
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(checkResponse{AllPass: allPass, Checks: results})
}

type freqSweepRequest struct {
	Case  config.Case `json:"case"`
	MinHz float64     `json:"min_hz"`
	MaxHz float64     `json:"max_hz"`
	Steps int         `json:"steps"`
}

func handleFreqSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req freqSweepRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	c := req.Case.Filled()
	if err := c.Validate(); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	steps := req.Steps
	if steps == 0 {
		steps = 11
	}
	result, err := sweep.FrequencySweep(c, req.MinHz, req.MaxHz, steps)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

type liftSweepRequest struct {
	Case      config.Case `json:"case"`
	MaxLiftMM float64     `json:"max_lift_mm"`
	Steps     int         `json:"steps"`
}

func handleLiftSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req liftSweepRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	c := req.Case.Filled()
	if err := c.Validate(); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	steps := req.Steps
	if steps == 0 {
		steps = 11
	}
	maxLift := req.MaxLiftMM
	if maxLift <= 0 {
		maxLift = c.Coil.LiftOffMM + 3*c.Coil.CouplingCharMM
	}
	result, err := sweep.RunLiftSweep(c, maxLift, steps)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
