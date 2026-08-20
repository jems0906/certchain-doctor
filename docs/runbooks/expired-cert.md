# Expired certificate

Symptoms:
- TLS handshake fails with certificate expired or not yet valid
- `openssl s_client` reports a certificate validity error

Checklist:
1. Confirm the current system time on the server and clients.
2. Inspect certificate dates with `openssl x509 -in server.crt -noout -dates`.
3. Renew the certificate and deploy the new chain.

Fix:
- Reissue the certificate and restart the service.
- Re-check time synchronization with NTP.
