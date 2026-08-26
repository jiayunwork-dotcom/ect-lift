package config

import (
	"strings"
	"testing"
)

const validJSON = `{
  "name": "al-plate",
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
    "thickness_mm": 3.0
  },
  "defect": {
    "slot_depth_mm": 0.8
  }
}`

func TestLoadCaseFromJSON(t *testing.T) {
	c, err := Parse([]byte(validJSON))
	if err != nil {
		t.Fatalf("Parse() = %v, want nil", err)
	}
	if c.Coil.FrequencyHz != 1e6 {
		t.Errorf("FrequencyHz = %v, want 1e6", c.Coil.FrequencyHz)
	}
	if c.Material.ConductivitySM != 3.5e7 {
		t.Errorf("ConductivitySM = %v, want 3.5e7", c.Material.ConductivitySM)
	}
	if c.Material.RelativePermeability != 1 {
		t.Errorf("RelativePermeability = %v, want default 1", c.Material.RelativePermeability)
	}
	if c.Defect.SlotDepthMM != 0.8 {
		t.Errorf("SlotDepthMM = %v, want 0.8", c.Defect.SlotDepthMM)
	}
	if err := c.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestLoadCaseRejectsBadJSON(t *testing.T) {
	inputs := []struct {
		name string
		data string
	}{
		{name: "not json", data: "not-json"},
		{name: "missing brace", data: `{"coil": {`},
		{name: "unknown field", data: `{"coil": {"frequency_hz": 1e6, "no_such": 1}}`},
		{name: "trailing content", data: `{"name":"x"} {}`},
		{name: "null root", data: `null`},
	}
	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.data))
			if err == nil {
				t.Errorf("Parse(%q) = nil, want error", tc.data)
			}
		})
	}
}

func TestLoadCaseInvalidValue(t *testing.T) {
	bad := strings.Replace(validJSON, `"frequency_hz": 1000000`, `"frequency_hz": 0`, 1)
	c, err := Parse([]byte(bad))
	if err != nil {
		t.Fatalf("Parse() = %v, want nil", err)
	}
	if err := c.Validate(); err == nil {
		t.Error("Validate() = nil, want error for zero frequency")
	}
}

func TestLoadFileMissingPath(t *testing.T) {
	_, err := LoadFile("example/does-not-exist.json")
	if err == nil {
		t.Error("LoadFile() = nil, want error for missing file")
	}
}

func TestReadFromStdinEmpty(t *testing.T) {
	_, err := ReadFrom(strings.NewReader(""))
	if err == nil {
		t.Error("ReadFrom(empty) = nil, want error")
	}
}
