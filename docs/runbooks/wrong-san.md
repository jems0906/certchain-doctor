# Wrong SAN

Symptoms:
- Hostname verification fails in curl or browser
- Certificate is valid but does not match the requested DNS name

Checklist:
1. Compare the certificate SANs with the requested hostname.
2. Inspect the certificate with `openssl x509 -text`.
3. Verify the DNS record and reverse proxy target alias.

Fix:
- Reissue the certificate with the exact hostname in the SAN extension.
- Ensure the service is presented on the expected public name.
