# Server certificate used as client certificate

Symptoms:
- The server certificate is presented by the client during mTLS handshake
- The peer refuses the certificate because it is not marked for clientAuth

Checklist:
1. Inspect the certificate EKU values.
2. Confirm the client is using a unique client certificate instead of the server leaf.
3. Validate the certificate chain for the client identity.

Fix:
- Reissue a dedicated client certificate with `clientAuth` EKU.
- Ensure the client file set contains the proper certificate and private key pair.
