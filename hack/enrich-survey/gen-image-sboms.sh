#!/usr/bin/env bash
# Generates SPDX SBOMs for a hand-picked set of public container images with
# Syft, for the end-of-life half of the enrich-survey research tool. The images
# mix known end-of-life and supported releases; the result is a labelled
# sample, not a fleet.
#
# usage: gen-image-sboms.sh OUTDIR
set -euo pipefail

SYFT_IMAGE="anchore/syft:v1.57.2"
IMAGES=(debian:10 debian:12 ubuntu:20.04 alpine:3.15 node:16 node:22 python:3.8 python:3.12 golang:1.20 eclipse-temurin:11)

out="${1:?usage: gen-image-sboms.sh OUTDIR}"
mkdir -p "$out"
manifest="$out/manifest.txt"
{
  echo "# generated $(date -u +%Y-%m-%dT%H:%M:%SZ) with $SYFT_IMAGE"
  echo "# image digest syft-version"
} > "$manifest"

syft_version="$(docker run --rm "$SYFT_IMAGE" version | awk '/^Version:/ {print $2}')"

for image in "${IMAGES[@]}"; do
  slug="${image//[:\/]/_}"
  docker pull --quiet "$image" > /dev/null
  digest="$(docker image inspect --format '{{index .RepoDigests 0}}' "$image")"
  docker run --rm -v /var/run/docker.sock:/var/run/docker.sock "$SYFT_IMAGE" \
    "docker:$image" -o spdx-json > "$out/$slug.spdx.json"
  echo "$image $digest $syft_version" >> "$manifest"
  echo "generated $out/$slug.spdx.json"
done
