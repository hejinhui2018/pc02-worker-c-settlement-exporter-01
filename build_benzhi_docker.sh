#!/bin/sh
set -eu

platform="${1:-linux/amd64}"
tag="${2:-pc02-worker-c-settlement-exporter:benzhi}"

docker buildx build --platform "$platform" -f benzhi.Dockerfile -t "$tag" --load .
