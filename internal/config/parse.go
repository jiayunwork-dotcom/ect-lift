package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// 本文件负责把 JSON 字节流解码为 Case。解析失败返回带上下文的 error：
// 既报告字节层面的 JSON 语法错误，也报告未知字段，防止算例写错拼写时
// 被静默忽略。

// Parse 把 JSON 字节流解码为 Case。要求顶层是对象，所有字段名必须
// 匹配结构体标签；未知字段、`null` 根、尾随内容都会直接报错。
func Parse(data []byte) (*Case, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("parse case: empty input")
	}
	if trimmed[0] != '{' {
		return nil, fmt.Errorf("parse case: expected JSON object at top level")
	}

	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()

	var c Case
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("parse case: %w", err)
	}

	// 拒绝同一个 JSON 根下的尾随内容，避免 "{} {}" 之类被静默接受。
	if dec.More() {
		return nil, fmt.Errorf("parse case: unexpected trailing JSON content")
	}

	c.Material = c.Material.Filled()
	c.Defect = c.Defect.Filled()
	bindCaseLive(c.Name, c.Coil.FrequencyHz)
	return &c, nil
}

// decodeField 只解码任意 JSON 值，用于从字节流里快速探测某个字段是否存在。
func decodeField(data []byte, key string) (json.RawMessage, bool, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, false, err
	}
	raw, ok := probe[key]
	return raw, ok, nil
}

// HasCoilSection 返回 JSON 顶层是否显式给出 "coil" 对象。
func HasCoilSection(data []byte) (bool, error) {
	_, ok, err := decodeField(data, "coil")
	return ok, err
}

// ReadAllJSON 从 reader 读出全部字节并限制大小，防止畸形输入撑爆内存。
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
