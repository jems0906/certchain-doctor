# CertChain Doctor

CertChain Doctor is a Go-based TLS and mTLS troubleshooting workbench for identifying and explaining common certificate failures the way a Smallstep-style forward deployed engineer would in a live customer deployment.

## Highlights

- Generates a demo PKI hierarchy with root, intermediate, server, and client certificates.
- Models realistic TLS and mTLS failure modes such as expired certs, SAN mismatch, EKU problems, untrusted roots, missing intermediates, and clock skew.
- Produces human-readable diagnosis guidance and actionable fix steps.
- Provides command snippets for `openssl`, `curl`, and `step`-style inspection workflows.
- Includes runbooks for common deployment issues.
- Runs locally as a single Go service and serves the dashboard from the same process.

## Architecture

- Backend: Go API with x509 certificate generation, parsing, and diagnosis helpers.
- Frontend: static dashboard served from the Go app for this environment.
- Local lab: a simple local HTTP demo designed for diagnosis workflows and portfolio presentation.

## Quick start

### Run the app

```bash
cd backend
go run ./cmd/api
```

Then open:

```text
http://localhost:8080
```

### Health check

```bash
Invoke-WebRequest -UseBasicParsing http://localhost:8080/health
```

### Diagnose a scenario

```bash
Invoke-WebRequest -UseBasicParsing -Method Post -Headers @{ 'Content-Type'='application/json' } -Body '{"failureType":"expired_certificate"}' http://localhost:8080/api/diagnose
```

## Failure modes supported

- expired_certificate
- missing_intermediate
- wrong_san
- wrong_eku
- untrusted_root
- server_cert_used_as_client
- client_cert_missing
- clock_skew

## Notes on deployment

This project is intentionally built for a portfolio demo and local lab reproduction. True inbound mutual TLS is best demonstrated in a dedicated Docker Compose or local Kubernetes lab because public load balancers often terminate TLS before the app receives it.

> In this environment, the standard Vite/esbuild frontend install hit a Windows-specific EPERM issue, so the dashboard is served as a static page from the Go app to keep the project fully runnable and testable.

## License

MIT
