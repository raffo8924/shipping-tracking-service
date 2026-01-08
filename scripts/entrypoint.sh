#!/bin/sh
set -eu

: "${DB_HOST:=postgres}"
: "${DB_PORT:=5432}"
: "${DB_NAME:=shipping}"
: "${DB_USER:=shipping}"
: "${DB_PASSWORD:=shipping}"

DB_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"

echo "[api] running migrations (retry)..."
for i in $(seq 1 30); do
  if migrate -source file:///app/internal/adapters/db/migrations -database "${DB_URL}" up; then
    echo "[api] migrations ok"
    break
  fi
  echo "[api] migrate failed, retrying ($i/30)..."
  sleep 1
done

echo "[api] starting..."
exec /usr/local/bin/api
