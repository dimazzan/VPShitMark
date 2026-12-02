#!/usr/bin/env bash
set -euo pipefail
version=0.1.0
repo=https://github.com/dimazzan/VPShitMark
case "$(uname -s):$(uname -m)" in
  Linux:x86_64) arch=amd64 ;;
  Linux:aarch64|Linux:arm64) arch=arm64 ;;
  *) echo 'Supported: Linux amd64 / arm64' >&2; exit 2 ;;
esac
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
asset="vpshitmark-linux-$arch"
release="$repo/releases/download/network-v$version"
fetch() { curl --proto '=https' --proto-redir '=https' -fLsS --retry 2 --connect-timeout 10 --max-time 120 "$@"; }
echo "Downloading VPShitMark $version ($arch)..." >&2
if ! fetch "$release/$asset" -o "$asset" || ! fetch "$release/$asset.sha256" -o "$asset.sha256"; then
  echo "Release assets unavailable: $repo/releases/tag/network-v$version" >&2
  exit 1
fi
read -r digest filename extra < "$asset.sha256"
if [[ ! "$digest" =~ ^[[:xdigit:]]{64}$ || "$filename" != "$asset" || -n "$extra" ]]; then
  echo 'Invalid checksum manifest' >&2; exit 1
fi
printf '%s  %s\n' "$digest" "$asset" | sha256sum --check - >&2
chmod 700 "$asset"
"./$asset" "$@"
