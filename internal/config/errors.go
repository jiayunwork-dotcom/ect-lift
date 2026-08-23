package config

import "fmt"

// 本文件定义算例层错误。错误文案面向终端用户，CLI 会原样写入 stderr。
// 每个错误都对应提问中必须可见的失败现象：f≤0、提离<0、σ<0、线圈半径≤0。

// ValidationError 描述单个字段的校验失败。Field 用 JSON 路径表示，
// 便于用户在算例文件里定位。
type ValidationError struct {
	// Field 是出错的字段路径，如 "coil.frequency_hz"。
	Field string

	// Reason 是失败原因，如 "must be positive"。
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

// MultiError 聚合一次校验中收集到的所有字段错误。
type MultiError struct {
	// Errors 是字段级错误列表，顺序稳定。
	Errors []*ValidationError
}

func (e *MultiError) Error() string {
	if len(e.Errors) == 0 {
		return "invalid case: no detail"
	}
	if len(e.Errors) == 1 {
		return e.Errors[0].Error()
	}
	return fmt.Sprintf("invalid case: %d field errors (first: %s)",
		len(e.Errors), e.Errors[0].Error())
}

// Add 追加一个字段错误。
func (e *MultiError) Add(field, reason string) {
	e.Errors = append(e.Errors, &ValidationError{Field: field, Reason: reason})
}

// Len 返回收集到的字段错误数量。
func (e *MultiError) Len() int {
	return len(e.Errors)
}

// JoinValidationErrors 把若干错误合并为单个 error；都为空时返回 nil。
// 用于 load 流程把「解析失败」与「校验失败」统一出口。
func JoinValidationErrors(errs ...error) error {
	var out *MultiError
	for _, err := range errs {
		if err == nil {
			continue
		}
		if me, ok := err.(*MultiError); ok {
			for _, ve := range me.Errors {
				if out == nil {
					out = &MultiError{}
				}
				out.Add(ve.Field, ve.Reason)
			}
			continue
		}
		if out == nil {
			out = &MultiError{}
		}
		out.Add("?", err.Error())
	}
	return out
}

// NewFieldError 构造单个字段错误，供校验函数内部使用。
func NewFieldError(field, reason string) *ValidationError {
	return &ValidationError{Field: field, Reason: reason}
}
