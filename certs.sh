#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/certs"
umask 077
if [[ -e ca-key.pem ]]; then echo 'Certificates already exist; reuse or archive them explicitly.'; exit 1; fi
cfssl gencert -initca ca-csr.json | cfssljson -bare ca
cfssl gencert -ca=ca.pem -ca-key=ca-key.pem -config=ca-config.json -profile=server server-csr.json | cfssljson -bare server
cfssl gencert -ca=ca.pem -ca-key=ca-key.pem -config=ca-config.json -profile=client client-csr.json | cfssljson -bare client
chmod 600 *-key.pem
