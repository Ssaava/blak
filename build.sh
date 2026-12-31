#!/bin/sh
# Builds blak for every system into dist/.   Usage: sh build.sh 0.1.0
set -e
cd "$(dirname "$0")"
VERSION="${1:-dev}"
rm -rf dist
mkdir dist
for os in windows mac linux; do
  goos=$os; [ $os = mac ] && goos=darwin
  ext=""; [ $os = windows ] && ext=.exe
  for cpu in intel arm; do
    arch=amd64; [ $cpu = arm ] && arch=arm64
    CGO_ENABLED=0 GOOS=$goos GOARCH=$arch go build -trimpath \
      -ldflags "-s -w -X main.version=$VERSION" -o "dist/blak-$os-$cpu$ext" .
  done
done
cd dist
if command -v sha256sum >/dev/null; then sha256sum blak-* > checksums.txt; else shasum -a 256 blak-* > checksums.txt; fi
cat checksums.txt
