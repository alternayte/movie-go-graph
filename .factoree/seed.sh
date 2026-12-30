#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

export DB_HOST="${DB_HOST:-127.0.0.1}"
export DB_PORT="${DB_PORT:-5432}"
export DB_USER="${DB_USER:-postgres}"
export DB_PASSWORD="${DB_PASSWORD:-example}"
export HOST=127.0.0.1
export AUTH0_ISSUER_URL="http://localhost:8081/default"
export AUTH0_AUDIENCE="movie-graph"
export TMDB_API_KEY="${TMDB_API_KEY:-test-key}"
export TMDB__BaseUrl="http://localhost:4010/3"

go build -o /tmp/movie-go-graph-seed-api ./cmd/main.go
/tmp/movie-go-graph-seed-api >/tmp/movie-go-graph-seed-api.log 2>&1 &
API_PID=$!
cleanup() {
  kill "$API_PID" 2>/dev/null || true
  wait "$API_PID" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

ready=0
for _ in $(seq 1 60); do
  if curl -fs -o /dev/null http://127.0.0.1:8181/; then
    ready=1
    break
  fi
  sleep 1
done
if [ "$ready" != 1 ]; then
  cat /tmp/movie-go-graph-seed-api.log >&2 || true
  exit 1
fi

TOKEN=$(curl -fsS -d 'grant_type=password&username=member%40example.test&password=local-password&client_id=movie-graph&scope=openid' \
  http://localhost:8081/default/token |
  node -e 'let s="";process.stdin.on("data",d=>s+=d).on("end",()=>process.stdout.write(JSON.parse(s).access_token))')

curl -fsS -o /dev/null -H "Authorization: Bearer ${TOKEN}" http://127.0.0.1:8181/me
