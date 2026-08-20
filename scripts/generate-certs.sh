#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-./tmp/certs}"
mkdir -p "$OUT_DIR"

openssl req -x509 -newkey rsa:2048 -nodes -keyout "$OUT_DIR/root.key" -out "$OUT_DIR/root.crt" -days 3650 -subj "/CN=Demo Root CA"
openssl req -new -newkey rsa:2048 -nodes -keyout "$OUT_DIR/intermediate.key" -out "$OUT_DIR/intermediate.csr" -subj "/CN=Demo Intermediate CA"
openssl x509 -req -in "$OUT_DIR/intermediate.csr" -CA "$OUT_DIR/root.crt" -CAkey "$OUT_DIR/root.key" -CAcreateserial -out "$OUT_DIR/intermediate.crt" -days 1825
openssl req -new -newkey rsa:2048 -nodes -keyout "$OUT_DIR/server.key" -out "$OUT_DIR/server.csr" -subj "/CN=api.local.dev"
openssl x509 -req -in "$OUT_DIR/server.csr" -CA "$OUT_DIR/intermediate.crt" -CAkey "$OUT_DIR/intermediate.key" -CAcreateserial -out "$OUT_DIR/server.crt" -days 365 -extfile <(printf "subjectAltName=DNS:api.local.dev,DNS:localhost\nkeyUsage=digitalSignature,keyEncipherment\nextendedKeyUsage=serverAuth")
openssl req -new -newkey rsa:2048 -nodes -keyout "$OUT_DIR/client.key" -out "$OUT_DIR/client.csr" -subj "/CN=client.local.dev"
openssl x509 -req -in "$OUT_DIR/client.csr" -CA "$OUT_DIR/intermediate.crt" -CAkey "$OUT_DIR/intermediate.key" -CAcreateserial -out "$OUT_DIR/client.crt" -days 365 -extfile <(printf "keyUsage=digitalSignature,keyEncipherment\nextendedKeyUsage=clientAuth")

cat "$OUT_DIR/intermediate.crt" "$OUT_DIR/server.crt" > "$OUT_DIR/server-chain.crt"
cat "$OUT_DIR/intermediate.crt" "$OUT_DIR/client.crt" > "$OUT_DIR/client-chain.crt"

echo "Generated certificates in $OUT_DIR"
