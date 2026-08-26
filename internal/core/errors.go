package core

import (
	"errors"
	"fmt"
)

var (
	errNilCase = errors.New("core: nil case")
)

func errNonPositive(name string, v float64) error {
	return fmt.Errorf("core: %s must be positive, got %v", name, v)
}

func errOutOfRange(name string, v, lo, hi float64) error {
	return fmt.Errorf("core: %s out of range [%v, %v]: %v", name, lo, hi, v)
}

func IsNilCaseError(err error) bool {
	return errors.Is(err, errNilCase)
}
