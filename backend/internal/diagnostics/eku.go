package diagnostics

import "fmt"

func ekuMismatch() error {
	return fmt.Errorf("certificate does not include the required extended key usage")
}
