# Portfolio notes

## Why this project matters

This project demonstrates a real operational competency: understanding how certificate chains, trust anchors, hostname verification, and key usage policies affect TLS and mTLS handshakes in a production environment.

## What an interviewer should see

- The app can generate a demo CA hierarchy.
- It can explain common TLS/mTLS failure modes in plain English.
- It provides runbooks and commands an engineer would use in a live incident.
- It documents the difference between a portfolio demo and a real public mTLS deployment behind a load balancer.

## Use in a live demo

1. Start the backend with `go run ./cmd/api`.
2. Open the app on `http://localhost:8080`.
3. Select a failure scenario such as expired certificate or wrong SAN.
4. Explain the trust failure path and the remediation steps.
5. Reference the relevant runbook in `docs/runbooks/`.

## Production caveat

Publicly reachable mTLS is uncommon behind managed load balancers because TLS often terminates before the application receives traffic. This project is therefore designed as a local lab and portfolio demonstration rather than a direct production mTLS service.
