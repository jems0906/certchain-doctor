# Wrong EKU / key usage

Symptoms:
- The certificate is accepted by OpenSSL but rejected by mTLS policy
- Server or client auth is denied because the EKU is mismatched

Checklist:
1. Inspect the certificate with `openssl x509 -in cert.pem -noout -text`.
2. Check whether serverAuth or clientAuth is required for the connection.
3. Confirm the private key matches the certificate presented to the peer.

Fix:
- Reissue the certificate with the proper EKU for the endpoint role.
- Ensure the key usage matches the intended function of that certificate.
