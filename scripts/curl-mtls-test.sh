#!/usr/bin/env bash
set -euo pipefail

URL="${1:-https://localhost}"
CERT="${2:-client.crt}"
KEY="${3:-client.key}"
CA="${4:-ca.crt}"

curl -vk --cert "$CERT" --key "$KEY" --cacert "$CA" "$URL"
