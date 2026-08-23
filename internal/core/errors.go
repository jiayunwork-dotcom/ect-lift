package core

import (
	"errors"
	"fmt"
)

// 本文件集中 core 包的错误定义。core 的错误都来自调用契约被破坏
// （nil 算例、物理量非正导致发散），而不是算例字段本身——字段校验
// 已由 internal/config 完成。

var (
	// errNilCase 表示 Build 收到了 nil 算例。
	errNilCase = errors.New("core: nil case")
)

// errNonPositive 构造「物理量必须为正」类错误。
func errNonPositive(name string, v float64) error {
	return fmt.Errorf("core: %s must be positive, got %v", name, v)
}

// errOutOfRange 构造「参数越界」类错误。
func errOutOfRange(name string, v, lo, hi float64) error {
	return fmt.Errorf("core: %s out of range [%v, %v]: %v", name, lo, hi, v)
}

// IsNilCaseError 报告 err 是否来自 nil 算例。
func IsNilCaseError(err error) bool {
	return errors.Is(err, errNilCase)
}
