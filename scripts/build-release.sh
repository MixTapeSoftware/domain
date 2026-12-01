#!/bin/sh
# Builds the domain-index program for every platform into dist/, and writes their
# SHA-256 sums to bin/checksums.txt.
#
# The launcher (bin/domain-index) only runs a download that matches
# bin/checksums.txt, so that file is committed before a release is tagged, and
# the release workflow fails if what it builds differs. The build is
# reproducible: the same commit gives the same bytes on any machine, because the
# Go version is the one go.mod names and nothing about the machine goes in.
#
# To release: set bin/VERSION and the plugin manifests' version, run this, commit,
# then push the tag v<version>.
set -eu
cd "$(dirname "$0")/.."

GOTOOLCHAIN="go$(sed -n 's/^go //p' go.mod)"
export GOTOOLCHAIN CGO_ENABLED=0 GOFLAGS=-mod=readonly

rm -rf dist
mkdir dist
for target in darwin-amd64 darwin-arm64 linux-amd64 linux-arm64; do
  GOOS=${target%-*} GOARCH=${target#*-} \
    go build -trimpath -buildvcs=false -ldflags='-s -w -buildid=' -o "dist/domain-index-$target" ./cmd/domain-index
done

if command -v sha256sum >/dev/null 2>&1; then
  (cd dist && sha256sum domain-index-*) >bin/checksums.txt
else
  (cd dist && shasum -a 256 domain-index-*) >bin/checksums.txt
fi
cat bin/checksums.txt
