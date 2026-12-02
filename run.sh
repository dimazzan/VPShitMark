#!/usr/bin/env bash
# No package installation; prefer a published binary, otherwise build in a temporary directory.
set -euo pipefail
repo=https://github.com/dimazzan/VPShitMark
raw=https://raw.githubusercontent.com/dimazzan/VPShitMark/main
case "$(uname -s):$(uname -m)" in
  Linux:x86_64) arch=amd64; go_sha=7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840 ;;
  Linux:aarch64|Linux:arm64) arch=arm64; go_sha=3392582988a273a87ab5043ee1b2c9c17a2c3c00580bf9326c47a2e0aaaeac92 ;;
  *) echo "Supported: Linux amd64 / arm64" >&2; exit 2 ;;
esac
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
fetch() { curl --proto '=https' -fLsS --retry 2 --connect-timeout 10 --max-time 180 "$@"; }
asset="vpshitmark-linux-$arch"
# Version-specific release avoids running stale binaries from a previous revision.
release="$repo/releases/download/network-v0.1.0"
if fetch "$release/$asset" -o "$asset" 2>/dev/null && fetch "$release/$asset.sha256" -o "$asset.sha256" 2>/dev/null; then
  sha256sum -c "$asset.sha256" >&2
else
  echo "Release binary unavailable; building temporary executable." >&2
  fetch "$raw/network/main.go" -o main.go
  if command -v go >/dev/null 2>&1 && go version >/dev/null 2>&1; then
    compiler=$(command -v go)
  else
    ver=go1.27.4
    echo "Downloading official Go toolchain temporarily (about 67 MB)..." >&2
    fetch "https://go.dev/dl/$ver.linux-$arch.tar.gz" -o go.tar.gz
    printf '%s  go.tar.gz\n' "$go_sha" | sha256sum -c - >&2
    tar -xzf go.tar.gz
    compiler="$tmp/go/bin/go"
  fi
  env GO111MODULE=off CGO_ENABLED=0 GOTOOLCHAIN=local GOCACHE="$tmp/cache" "$compiler" build -trimpath -o "$asset" main.go
fi
chmod 700 "$asset"
"./$asset" "$@"
