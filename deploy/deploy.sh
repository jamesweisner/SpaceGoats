#!/usr/bin/env bash
# Runs on the server: pulls the latest code, checks and builds it, publishes the client,
# and restarts the game. See docs/deployment.md.
set -euo pipefail
cd "$(dirname "$0")/.."

git pull --ff-only
(cd server && go vet . && go test . && go build -o server .)
(cd client && npm ci && npm run build)
cp -r client/dist/. ~/spacegoats.app/
systemctl --user restart spacegoats
