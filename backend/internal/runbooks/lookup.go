package runbooks

import (
	"fmt"

	"certchain-doctor/internal/diagnostics"
)

// LookupCategory returns a runbook path for a failure type.
func LookupCategory(ft diagnostics.FailureType) string {
	switch ft {
	case diagnostics.ExpiredCertificate:
		return "docs/runbooks/expired-cert.md"
	case diagnostics.MissingIntermediate:
		return "docs/runbooks/missing-intermediate.md"
	case diagnostics.WrongSAN:
		return "docs/runbooks/wrong-san.md"
	case diagnostics.UntrustedRoot:
		return "docs/runbooks/untrusted-root.md"
	case diagnostics.ClockSkew:
		return "docs/runbooks/clock-skew.md"
	default:
		return "docs/runbooks/overview.md"
	}
}

// RenderInstruction returns a short runbook snippet.
func RenderInstruction(ft diagnostics.FailureType) string {
	return fmt.Sprintf("Runbook for %s: %s", ft, LookupCategory(ft))
}
