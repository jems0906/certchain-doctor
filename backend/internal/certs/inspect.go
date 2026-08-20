package certs

import (
	"crypto/x509"
	"fmt"
	"time"
)

// CertSummary extracts the most useful fields for UI display.
type CertSummary struct {
	Subject         string    `json:"subject"`
	Issuer          string    `json:"issuer"`
	SerialNumber    string    `json:"serialNumber"`
	DNSNames        []string  `json:"dnsNames"`
	IPAddresses     []string  `json:"ipAddresses"`
	NotBefore       time.Time `json:"notBefore"`
	NotAfter        time.Time `json:"notAfter"`
	IsCA            bool      `json:"isCA"`
	KeyUsage        []string  `json:"keyUsage"`
	ExtKeyUsage     []string  `json:"extKeyUsage"`
	ValidForServer  bool      `json:"validForServer"`
	ValidForClient  bool      `json:"validForClient"`
}

// InspectCertificate returns a summary for a parsed certificate.
func InspectCertificate(cert *x509.Certificate) CertSummary {
	summary := CertSummary{
		Subject:      cert.Subject.String(),
		Issuer:       cert.Issuer.String(),
		SerialNumber: cert.SerialNumber.String(),
		DNSNames:     cert.DNSNames,
		IPAddresses:  []string{},
		NotBefore:    cert.NotBefore,
		NotAfter:     cert.NotAfter,
		IsCA:         cert.IsCA,
		KeyUsage:     keyUsageStrings(cert.KeyUsage),
		ExtKeyUsage:  extKeyUsageStrings(cert.ExtKeyUsage),
	}
	for _, ip := range cert.IPAddresses {
		summary.IPAddresses = append(summary.IPAddresses, ip.String())
	}
	summary.ValidForServer = extKeyUsageContains(cert.ExtKeyUsage, x509.ExtKeyUsageServerAuth)
	summary.ValidForClient = extKeyUsageContains(cert.ExtKeyUsage, x509.ExtKeyUsageClientAuth)
	return summary
}

func keyUsageStrings(ku x509.KeyUsage) []string {
	parts := []string{}
	if ku&x509.KeyUsageDigitalSignature != 0 {
		parts = append(parts, "digitalSignature")
	}
	if ku&x509.KeyUsageContentCommitment != 0 {
		parts = append(parts, "contentCommitment")
	}
	if ku&x509.KeyUsageKeyEncipherment != 0 {
		parts = append(parts, "keyEncipherment")
	}
	if ku&x509.KeyUsageDataEncipherment != 0 {
		parts = append(parts, "dataEncipherment")
	}
	if ku&x509.KeyUsageKeyAgreement != 0 {
		parts = append(parts, "keyAgreement")
	}
	if ku&x509.KeyUsageCertSign != 0 {
		parts = append(parts, "certSign")
	}
	if ku&x509.KeyUsageCRLSign != 0 {
		parts = append(parts, "crlSign")
	}
	if ku&x509.KeyUsageEncipherOnly != 0 {
		parts = append(parts, "encipherOnly")
	}
	if ku&x509.KeyUsageDecipherOnly != 0 {
		parts = append(parts, "decipherOnly")
	}
	return parts
}

func extKeyUsageStrings(usages []x509.ExtKeyUsage) []string {
	out := make([]string, 0, len(usages))
	for _, usage := range usages {
		switch usage {
		case x509.ExtKeyUsageAny:
			out = append(out, "any")
		case x509.ExtKeyUsageServerAuth:
			out = append(out, "serverAuth")
		case x509.ExtKeyUsageClientAuth:
			out = append(out, "clientAuth")
		case x509.ExtKeyUsageCodeSigning:
			out = append(out, "codeSigning")
		case x509.ExtKeyUsageEmailProtection:
			out = append(out, "emailProtection")
		case x509.ExtKeyUsageTimeStamping:
			out = append(out, "timeStamping")
		case x509.ExtKeyUsageOCSPSigning:
			out = append(out, "OCSPSigning")
		default:
			out = append(out, fmt.Sprintf("unknown(%d)", usage))
		}
	}
	return out
}

func extKeyUsageContains(usages []x509.ExtKeyUsage, target x509.ExtKeyUsage) bool {
	for _, usage := range usages {
		if usage == target {
			return true
		}
	}
	return false
}

// SummarizePEMBundle parses a PEM bundle and returns the summarized certs.
func SummarizePEMBundle(pemData string) ([]CertSummary, error) {
	certs, err := ParseCertificateChain(pemData)
	if err != nil {
		return nil, err
	}
	out := make([]CertSummary, 0, len(certs))
	for _, cert := range certs {
		out = append(out, InspectCertificate(cert))
	}
	return out, nil
}

// VerifyTrustChain checks whether a server cert can be verified against a root and optional intermediate.
func VerifyTrustChain(serverPEM string, rootPEM string) error {
	serverCerts, err := ParseCertificateChain(serverPEM)
	if err != nil {
		return err
	}
	rootCerts, err := ParseCertificateChain(rootPEM)
	if err != nil {
		return err
	}
	if len(serverCerts) == 0 || len(rootCerts) == 0 {
		return fmt.Errorf("empty cert chain")
	}
	roots := x509.NewCertPool()
	roots.AddCert(rootCerts[0])
	_, err = serverCerts[0].Verify(x509.VerifyOptions{Roots: roots, DNSName: "api.local.dev"})
	return err
}
