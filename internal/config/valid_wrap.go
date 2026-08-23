package config

import "fmt"

func flattenValidErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("case rejected")
}
