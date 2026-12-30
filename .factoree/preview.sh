#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export DB_HOST="${DB_HOST:-127.0.0.1}"
export DB_PORT="${DB_PORT:-5432}"
export DB_USER="${DB_USER:-postgres}"
export DB_PASSWORD="${DB_PASSWORD:-example}"
export HOST=0.0.0.0
export AUTH0_ISSUER_URL="${AUTH0_ISSUER_URL:-http://auth.example.test/}"
export AUTH0_AUDIENCE="${AUTH0_AUDIENCE:-movie-graph}"
export TMDB_API_KEY="${TMDB_API_KEY:-test-key}"
go build -o /tmp/movie-go-graph-preview ./cmd/main.go
exec /tmp/movie-go-graph-preview
