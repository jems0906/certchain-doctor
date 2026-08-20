# Architecture

The CertChain Doctor project uses a simple two-tier architecture designed for portfolio demos and TLS troubleshooting labs.

## Backend

The Go API is responsible for:
- generating a demo root/intermediate/server/client PKI hierarchy
- parsing PEM bundles and x509 metadata
- diagnosing common certificate failures
- exposing JSON to the dashboard and shell scripts

## Frontend

The webpage presents the diagnosis results to an operator, including the generated certificate chain and the selected failure scenario.

## Diagnostics

The diagnosis layer maps a specific failure mode to a human-readable explanation, suggested commands, and remediation steps. This mirrors the operational workflow used during real TLS or mTLS customer incidents.

## Local lab model

The app is intended to demonstrate certificate troubleshooting in a local or Docker-led lab. Production-grade public mTLS is not typically possible behind L4 load balancers that terminate TLS upstream, so the local lab is the relevant demonstration path.
