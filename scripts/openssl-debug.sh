#!/usr/bin/env bash
set -euo pipefail

HOST="${1:-localhost:443}"
CERT_FILE="${2:-server.crt}"

openssl s_client -connect "$HOST" -showcerts </dev/null 2>/dev/null || true
openssl x509 -in "$CERT_FILE" -noout -text 2>/dev/null | grep -E "Issuer:|Subject:|DNS:|Not Before|Not After|Extended Key Usage|Key Usage" || true
