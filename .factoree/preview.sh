#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

export DB_HOST="${DB_HOST:-127.0.0.1}"
export DB_PORT="${DB_PORT:-5432}"
export DB_USER="${DB_USER:-postgres}"
export DB_PASSWORD="${DB_PASSWORD:-example}"
export HOST=127.0.0.1
export AUTH0_ISSUER_URL="http://localhost:3000/default"
export AUTH0_AUDIENCE="movie-graph"
export TMDB_API_KEY="${TMDB_API_KEY:-test-key}"
export TMDB__BaseUrl="http://localhost:4010/3"

go build -o /tmp/movie-go-graph-preview ./cmd/main.go
/tmp/movie-go-graph-preview >/tmp/movie-go-graph-api.log 2>&1 &
API_PID=$!

(
  cd ui
  export AUTH0_SECRET="local-test-auth0-secret-not-for-production-0123456789abcdef"
  export AUTH0_ISSUER_BASE_URL="http://localhost:3000/default"
  export AUTH0_BASE_URL="http://localhost:3000"
  export AUTH0_CLIENT_ID="movie-graph"
  export AUTH0_CLIENT_SECRET="local-test-client-secret"
  export AUTH0_SCOPE="openid profile email"
  export NEXT_PUBLIC_GRAPHQL_URL="http://localhost:3000/query"
  export NEXT_TELEMETRY_DISABLED=1
  export BROWSERSLIST_IGNORE_OLD_DATA=1
  exec ./node_modules/.bin/next dev -H 127.0.0.1 -p 3001
) >/tmp/movie-go-graph-web.log 2>&1 &
WEB_PID=$!

node .factoree/proxy.mjs >/tmp/movie-go-graph-proxy.log 2>&1 &
PROXY_PID=$!

cleanup() {
  kill "$API_PID" "$WEB_PID" "$PROXY_PID" 2>/dev/null || true
  wait "$API_PID" "$WEB_PID" "$PROXY_PID" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

wait -n "$API_PID" "$WEB_PID" "$PROXY_PID"
