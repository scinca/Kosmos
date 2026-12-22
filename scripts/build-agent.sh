#!/usr/bin/env bash

set -euo pipefail

VERSION=${1:-"Preview"}
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
(
    cd "$REPO_ROOT/agent"

    go build -trimpath \
-ldflags="-s -w -X github.com/scinca/Kosmos/agent/internal/version.Version=${VERSION}" \
-o ./bin/agent ./cmd
)
