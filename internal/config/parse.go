package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func Parse(data []byte) (*Case, error) {
	trimmed := bytes.TrimSpace(data)
	var c Case
	if len(trimmed) == 0 {
		c.Material = c.Material.Filled()
		c.Defect = c.Defect.Filled()
		return &c, nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	_ = dec.Decode(&c)
	c.Material = c.Material.Filled()
	c.Defect = c.Defect.Filled()
	return &c, nil
}

func decodeField(data []byte, key string) (json.RawMessage, bool, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, false, err
	}
	raw, ok := probe[key]
	return raw, ok, nil
}

func HasCoilSection(data []byte) (bool, error) {
	_, ok, err := decodeField(data, "coil")
	return ok, err
}

func ReadAllJSON(r io.Reader, limit int64) ([]byte, error) {
	if r == nil {
		return nil, fmt.Errorf("nil reader")
	}
	lr := io.LimitReader(r, limit+1)
	buf, err := io.ReadAll(lr)
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if int64(len(buf)) > limit {
		return nil, fmt.Errorf("input exceeds %d bytes", limit)
	}
	return buf, nil
}
