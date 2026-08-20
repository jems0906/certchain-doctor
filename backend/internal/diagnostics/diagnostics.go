package diagnostics

import (
	"fmt"
	"time"
)

// FailureType identifies a common TLS certificate issue.
type FailureType string

const (
	ExpiredCertificate     FailureType = "expired_certificate"
	MissingIntermediate    FailureType = "missing_intermediate"
	WrongSAN               FailureType = "wrong_san"
	WrongEKU               FailureType = "wrong_eku"
	UntrustedRoot          FailureType = "untrusted_root"
	ServerCertUsedAsClient FailureType = "server_cert_used_as_client"
	ClientCertMissing      FailureType = "client_cert_missing"
	ClockSkew              FailureType = "clock_skew"
)

// Diagnosis contains output returned to the UI and runbooks.
type Diagnosis struct {
	FailureType FailureType `json:"failureType"`
	Title       string      `json:"title"`
	Summary     string      `json:"summary"`
	Explanation string      `json:"explanation"`
	Commands    []string    `json:"commands"`
	Fixes       []string    `json:"fixes"`
	Timestamp   time.Time   `json:"timestamp"`
}

// DefaultDiagnosis builds a diagnosis payload for a failure scenario.
func DefaultDiagnosis(ft FailureType) Diagnosis {
	return Diagnosis{
		FailureType: ft,
		Title:       string(ft),
		Summary:     "Certificate validation failed.",
		Explanation: "The certificate chain or usage constraints do not satisfy the expected TLS or mTLS policy.",
		Commands:    []string{"openssl s_client -connect host:443 -showcerts"},
		Fixes:       []string{"Inspect the certificate chain and trust policy."},
		Timestamp:   time.Now().UTC(),
	}
}

// DetailedDiagnosis returns a human-readable description tailored to the failure mode.
func DetailedDiagnosis(ft FailureType) Diagnosis {
	d := DefaultDiagnosis(ft)
	switch ft {
	case ExpiredCertificate:
		d.Title = "Expired certificate"
		d.Summary = "The certificate is no longer valid for the current time."
		d.Explanation = "The certificate validity window has ended, so the TLS stack rejects it before the handshake completes."
		d.Commands = []string{
			"openssl x509 -in server.crt -noout -dates",
			"openssl s_client -connect host:443 -showcerts",
		}
		d.Fixes = []string{
			"Renew or reissue the certificate before the expiry date.",
			"Check server clock drift and enforce time synchronization on all hosts.",
		}
	case MissingIntermediate:
		d.Title = "Missing intermediate certificate"
		d.Summary = "The server does not send the full chain needed to build a trust path."
		d.Explanation = "The client cannot establish a trust chain because the issuing intermediate certificate is missing from the bundle."
		d.Commands = []string{
			"openssl s_client -connect host:443 -showcerts",
			"openssl verify -verbose -untrusted intermediate.crt server.crt",
		}
		d.Fixes = []string{
			"Bundle the leaf certificate and intermediates together in the server certificate chain.",
			"Verify the server certificate file includes all required intermediates in the correct order.",
		}
	case WrongSAN:
		d.Title = "SAN mismatch"
		d.Summary = "The certificate subject alternative names do not match the requested hostname."
		d.Explanation = "The server certificate is valid but is only issued for a different DNS name, so hostname verification fails."
		d.Commands = []string{
			"openssl x509 -in server.crt -noout -text | grep -A1 'Subject Alternative Name'",
			"curl -v https://host.example.com",
		}
		d.Fixes = []string{
			"Reissue the certificate with the correct DNS names in the SAN extension.",
			"Use the exact hostname the client is connecting to, including the correct public name.",
		}
	case WrongEKU:
		d.Title = "Wrong Extended Key Usage"
		d.Summary = "The certificate does not allow the intended TLS purpose."
		d.Explanation = "The certificate is issued with an incorrect key usage or EKU and therefore fails the server or client authentication policy."
		d.Commands = []string{
			"openssl x509 -in cert.pem -noout -text | egrep 'Extended Key Usage|Key Usage'",
			"openssl verify -purpose sslserver -verbose cert.pem",
		}
		d.Fixes = []string{
			"Reissue the certificate with the required EKUs such as serverAuth or clientAuth.",
			"Ensure the certificate key usage matches the deployment purpose.",
		}
	case UntrustedRoot:
		d.Title = "Untrusted root"
		d.Summary = "The issuing CA is not in the client or server trust store."
		d.Explanation = "The certificate chain builds, but the trust anchor is unknown to the connection peer. The handshake fails because the root is not trusted."
		d.Commands = []string{
			"openssl s_client -connect host:443 -showcerts",
			"step certificate inspect https://host",
		}
		d.Fixes = []string{
			"Import the root CA certificate into the client or system trust store.",
			"Ensure the server presents the full chain and the root is trusted by every endpoint.",
		}
	case ServerCertUsedAsClient:
		d.Title = "Server certificate used as client certificate"
		d.Summary = "A server certificate is being presented to the peer as the client identity."
		d.Explanation = "The peer rejects the certificate because it lacks the client authentication EKU or does not match the expected client identity policy."
		d.Commands = []string{
			"openssl x509 -in client.crt -noout -text | egrep 'Extended Key Usage|Key Usage'",
			"curl --cert client.crt --key client.key --cacert ca.crt https://host",
		}
		d.Fixes = []string{
			"Use a client certificate issued for clientAuth rather than a server leaf certificate.",
			"Ensure the correct certificate alias is selected for each side of the mTLS connection.",
		}
	case ClientCertMissing:
		d.Title = "Client certificate missing"
		d.Summary = "The server is configured for mutual TLS but the client did not present a certificate."
		d.Explanation = "The server requires a certificate from the client, but the client either did not send one or sent the wrong file."
		d.Commands = []string{
			"curl -v --cert client.crt --key client.key --cacert ca.crt https://host",
			"openssl s_client -connect host:443 -cert client.crt -key client.key -showcerts",
		}
		d.Fixes = []string{
			"Present the client certificate and private key during the TLS handshake.",
			"Check the server mTLS configuration and verify the client is using a valid clientAuth certificate.",
		}
	case ClockSkew:
		d.Title = "Clock skew"
		d.Summary = "The local system time is outside the certificate validity window."
		d.Explanation = "The machines do not agree on time, so the certificate appears expired or not yet valid even when issued correctly."
		d.Commands = []string{
			"date -u",
			"openssl x509 -in cert.pem -noout -dates",
		}
		d.Fixes = []string{
			"Synchronize time using NTP or a trusted time service.",
			"Check both server and client clocks before reissuing certificates.",
		}
	default:
		d.Title = "TLS certificate failure"
		d.Summary = "A certificate problem prevented the TLS handshake from completing."
		d.Explanation = fmt.Sprintf("The peer rejected the certificate for an undisclosed validation issue related to %s.", ft)
		d.Fixes = []string{"Validate the certificate chain, SANs, and policies using the commands below."}
	}
	return d
}
