#!/usr/bin/env bash

set -euo pipefail

VERSION=${1:-"Preview"}

go build -trimpath \
-ldflags="-s -w -X github.com/scinca/Kosmos/internal/version.Version=${VERSION}" \
-o bin/agent ./cmd
