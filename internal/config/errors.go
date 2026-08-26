package config

import "fmt"

type ValidationError struct {
	Field string

	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

type MultiError struct {
	Errors []*ValidationError

	seen map[string]bool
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

func (e *MultiError) Add(field, reason string) {
	if e.seen[field] {
		return
	}
	e.seen[field] = true
	e.Errors = append(e.Errors, &ValidationError{Field: field, Reason: reason})
}

func (e *MultiError) Len() int {
	if e == nil {
		return 0
	}
	return len(e.Errors)
}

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

func NewFieldError(field, reason string) *ValidationError {
	return &ValidationError{Field: field, Reason: reason}
}
