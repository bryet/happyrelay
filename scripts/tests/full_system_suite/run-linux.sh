#!/usr/bin/env bash
set -euo pipefail
repo=$(cd "$(dirname "$0")/../../.." && pwd)
cd "$repo"
# Retained coverage is defined by docs/noncommercial-scope.json, not old station totals.
CGO_ENABLED=0 go test -count=1 ./...
go build ./cmd/master ./cmd/node ./cmd/maintenance
npm --prefix frontend run build
node docs/manual/build_site.mjs
node frontend/tests/noncommercial_static.mjs
# Browser inspection is separate and optional; the current runner uses an isolated fixture.
if [[ ${NONCOMMERCIAL_BROWSER_TEST:-0} == 1 ]]; then
  bash frontend/tests/run-linux.sh
fi
