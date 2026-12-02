#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
sudo apt-get update
sudo apt-get install -y golang-go protobuf-compiler golang-cfssl nginx python3-venv
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements.txt
export PATH="$(go env GOPATH)/bin:$PATH"
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.5
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
protoc -I proto --go_out=. --go_opt=module=python_go_grpc --go-grpc_out=. --go-grpc_opt=module=python_go_grpc proto/api.proto
.venv/bin/python -m grpc_tools.protoc -I proto --python_out=client/api --grpc_python_out=client/api proto/api.proto
sed -i 's/^import api_pb2 as/from . import api_pb2 as/' client/api/api_pb2_grpc.py
go mod tidy
go build -o bin/dice-server ./server
mkdir -p logs
if [[ ! -r certs/server.pem || ! -r certs/client.pem ]]; then
    bash certs.sh
fi
.venv/bin/python manage.py check
nginx -t -p "$PWD/" -c nginx.conf
