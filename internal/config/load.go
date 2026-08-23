package config

import (
	"fmt"
	"io"
	"os"
)

// 本文件提供算例的加载入口：从文件路径或任意 reader 读取并解析。
// 文件不存在、权限不足、JSON 非法都会得到带路径上下文的 error。

// maxCaseBytes 是单个算例文件的上限（1 MiB）。
const maxCaseBytes = 1 << 20

// LoadFile 从磁盘加载并解析算例。path 为 "-" 时等价于 ReadFrom(os.Stdin)。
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
		return nil, fmt.Errorf("load case %q: %w", path, err)
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("load case %q: %w", path, err)
	}
	return c, nil
}

// ReadFrom 从 reader 读取算例。用于 stdin 管道输入。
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

// LoadCase 是统一入口：path 为 "-" 读 stdin，否则读文件。
func LoadCase(path string) (*Case, error) {
	return LoadFile(path)
}
