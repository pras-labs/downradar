#!/usr/bin/env bash
# Thin wrapper so every command uses the right compose file and the repo-root
# .env, from any directory:  deploy/vm/dr.sh up -d --build | ps | logs -f api
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
[ -f "$root/.env" ] || { echo "missing $root/.env (cp deploy/vm/env.example .env)" >&2; exit 1; }
exec docker compose -f "$root/deploy/vm/compose.yml" --env-file "$root/.env" "$@"
