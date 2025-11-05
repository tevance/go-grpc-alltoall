#!/bin/bash
echo "Wellcome..."
set -e
trap 'kill 0' EXIT

echo "Starting nodes..."
go run node/main.go node1 &
go run node/main.go node2 &
go run node/main.go node3 &

wait
