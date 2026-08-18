#!/usr/bin/env bash
set -euo pipefail

platform="${1:-linux/amd64}"
tag="${2:-pc02-go-inventoryflow-01:benzhi-${platform#linux/}}"

case "$platform" in
  linux/amd64|linux/arm64) ;;
  *)
    echo "unsupported platform: $platform" >&2
    echo "usage: $0 [linux/amd64|linux/arm64] [image-tag]" >&2
    exit 2
    ;;
esac

docker build \
  --platform "$platform" \
  --file benzhi.Dockerfile \
  --tag "$tag" \
  .
