package diagnostics

import "fmt"

func sanMismatch() error {
	return fmt.Errorf("certificate SAN does not match the requested hostname")
}
