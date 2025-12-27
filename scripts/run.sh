#!/usr/bin/env bash
set -euo pipefail

echo "[run] starting replica1..."
go run ./cmd/replica -config=config/replica1.json &
PID_R1=$!

echo "[run] starting replica2..."
go run ./cmd/replica -config=config/replica2.json &
PID_R2=$!

cleanup() {
  echo
  echo "[run] stopping replicas..."
  kill -9 $PID_R1 2>/dev/null || true
  kill -9 $PID_R2 2>/dev/null || true
}
trap cleanup EXIT

echo "[run] starting master..."
go run ./cmd/master -config=config/master.json
