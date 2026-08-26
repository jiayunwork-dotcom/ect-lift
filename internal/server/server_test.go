package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const sampleCase = `{
  "name": "al-plate-1mhz-lift1mm",
  "coil": {
    "frequency_hz": 1000000,
    "lift_off_mm": 1.0,
    "radius_mm": 8.0,
    "turns": 100,
    "l0_h": 0.0002,
    "k0": 0.35,
    "coupling_char_mm": 2.0
  },
  "material": {
    "conductivity_sm": 35000000,
    "relative_permeability": 1.0,
    "thickness_mm": 3.0
  },
  "defect": {
    "slot_depth_mm": 0.8
  }
}`

func TestHealthEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d", rr.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("%v", body)
	}
}

func TestPlaneEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodPost, "/api/plane", strings.NewReader(sampleCase))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp planeResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Re <= 0 {
		t.Fatalf("re=%v", resp.Re)
	}
	if !resp.IsDeviated {
		t.Fatal("expected deviation with slot")
	}
}

func TestPlaneBadMethod(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodGet, "/api/plane", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code=%d", rr.Code)
	}
}

func TestScanEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodPost, "/api/scan", strings.NewReader(sampleCase))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp scanResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Points) < 2 {
		t.Fatalf("points=%d", len(resp.Points))
	}
}

func TestDefectEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodPost, "/api/defect", strings.NewReader(sampleCase))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp defectResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.AngleDeg <= 0 {
		t.Fatalf("angle=%v", resp.AngleDeg)
	}
}

func TestCheckEndpoint(t *testing.T) {
	mux := New()
	req := httptest.NewRequest(http.MethodPost, "/api/check", strings.NewReader(sampleCase))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
	var resp checkResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if !resp.AllPass {
		t.Fatalf("checks=%v", resp.Checks)
	}
}
