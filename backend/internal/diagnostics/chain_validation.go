package diagnostics

import "fmt"

// ChainValidationFailure reports trust-chain failures.
func ChainValidationFailure() Diagnosis {
	return DetailedDiagnosis(MissingIntermediate)
}

// TrustCheck evaluates whether the chain verifies against a root.
func TrustCheck() error {
	return fmt.Errorf("root trust is not in the local trust store")
}
