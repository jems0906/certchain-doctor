# Untrusted root

Symptoms:
- Chain builds but certificate is rejected as untrusted
- Client trust store does not contain the root CA

Checklist:
1. Confirm the root CA is installed on the client or system trust store.
2. Inspect the issuer chain.
3. Verify the server is presenting a complete chain.

Fix:
- Import the root CA into the OS trust store.
- Reissue or redistribute the chain to all clients.
