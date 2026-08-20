package diagnostics

import "fmt"

func expiryCheck() error {
	return fmt.Errorf("certificate is expired")
}
