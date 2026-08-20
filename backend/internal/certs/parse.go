package certs

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
)

// ParseCertificateChain parses a PEM bundle into x509 certificates.
func ParseCertificateChain(pemData string) ([]*x509.Certificate, error) {
	block, rest := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, fmt.Errorf("no PEM certificate data found")
	}

	certs := []*x509.Certificate{}
	for block != nil {
		if block.Type != "CERTIFICATE" {
			block, rest = pem.Decode(rest)
			continue
		}
		parsed, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		certs = append(certs, parsed)
		block, rest = pem.Decode(rest)
	}
	if len(certs) == 0 {
		return nil, fmt.Errorf("no certificate entries decoded")
	}
	return certs, nil
}
