# Client certificate missing

Symptoms:
- The server asks for a client certificate during TLS negotiation
- The handshake fails after the server hello with no client certificate presented

Checklist:
1. Confirm the client config includes `--cert` and `--key`.
2. Verify the client certificate chain is valid and signed by a trusted issuer.
3. Check server configuration for mandatory client auth.

Fix:
- Present the correct client certificate and private key.
- Confirm the server is configured for mTLS if client authentication is required.
