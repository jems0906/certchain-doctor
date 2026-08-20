# Missing intermediate certificate

Symptoms:
- Clients report unable to get local issuer certificate
- Chain validation fails even though the leaf is valid

Checklist:
1. Verify the server bundle includes the leaf + intermediate(s).
2. Test with `openssl s_client -showcerts`.
3. Confirm the intermediate is trusted by the client.

Fix:
- Rebuild the server certificate bundle in correct order.
- Restart the TLS endpoint after redeploying the chain.
