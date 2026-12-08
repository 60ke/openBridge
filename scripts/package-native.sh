#!/usr/bin/env bash
set -euo pipefail
out="${1:-artifacts}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cp skills/openbridge-webbridge/SKILL.md "$tmp/"
for platform in linux darwin windows; do
  for arch in amd64 arm64; do
    name=openbridge
    [[ "$platform" != windows ]] || name=openbridge.exe
    CGO_ENABLED=0 GOOS="$platform" GOARCH="$arch" go build -trimpath -o "$tmp/$name" ./cmd/openbridge
    if [[ "$platform" == windows ]]; then
      (cd "$tmp" && zip -q "$out/openbridge-$platform-$arch.zip" "$name" SKILL.md)
    else
      tar -C "$tmp" -czf "$out/openbridge-$platform-$arch.tar.gz" "$name" SKILL.md
    fi
  done
done
(cd "$out" && sha256sum openbridge-{linux,darwin}-*.tar.gz openbridge-windows-*.zip > SHA256SUMS)
