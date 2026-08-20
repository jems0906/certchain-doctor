# Customer scenarios

This project models the kinds of issues seen in production certificate rollouts and mutual TLS onboarding.

## Scenario 1: Expired leaf certificate
A server certificate is renewed improperly or the timestamp is out of sync.

## Scenario 2: Untrusted root
The client does not have the issuing CA in its trust store.

## Scenario 3: Wrong SAN
The hostname requested by the client does not match the DNS names in the certificate.

## Scenario 4: Missing intermediate
The server sends only the leaf certificate and not the intermediary chain that connects to the root.

## Scenario 5: EKU mismatch
A certificate is valid but wrong for the role it is being used for, such as serverAuth vs clientAuth.
