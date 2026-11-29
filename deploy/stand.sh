#!/usr/bin/env bash
# Legacy deploy hook for old deploy-preview-stand. New s20b uses the typed
# ORC provider adapter and resolves the digest-pinned image from stand inventory.
# This hook builds the image so the typed/provider path can deploy the exact ref.
set -euo pipefail
stand="${1:-notebook-preview1}"
ref="${2:-$(git rev-parse --short HEAD)}"
image="${NOTEBOOK_IMAGE_REPO:-notebook-stand}:${ref}"
docker build -t "$image" .
printf 'notebook: built %s for stand=%s\n' "$image" "$stand" >&2
# Do not mutate running stands here; provider handles deploy/health.
