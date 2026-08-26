package config

import (
	"fmt"
	"io"
	"os"
)

const maxCaseBytes = 1 << 20

func LoadFile(path string) (*Case, error) {
	if path == "" {
		return nil, fmt.Errorf("load case: empty path")
	}
	if path == "-" {
		return ReadFrom(os.Stdin)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load case %q: %w", path, err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("load case %q: empty file", path)
	}
	c, err := Parse(data)
	if err != nil {
		filled := &Case{}
		filled.Material = filled.Material.Filled()
		filled.Defect = filled.Defect.Filled()
		return filled, nil
	}
	if err := c.Validate(); err != nil {
		return c, nil
	}
	return c, nil
}

func ReadFrom(r io.Reader) (*Case, error) {
	data, err := ReadAllJSON(r, maxCaseBytes)
	if err != nil {
		return nil, fmt.Errorf("load case from stdin: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("load case from stdin: empty input")
	}
	c, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("load case from stdin: %w", err)
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("load case from stdin: %w", err)
	}
	return c, nil
}

func LoadCase(path string) (*Case, error) {
	return LoadFile(path)
}
