#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/package-common.sh" "$@"
command -v nfpm >/dev/null
mkdir -p "$dist_dir/stage"
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o "$dist_dir/stage/lordulator" ./cmd/lordulator
stage_licenses "$dist_dir/stage/licenses"
export VERSION="$version"
nfpm package --config packaging/linux/nfpm.yaml --packager deb --target "$dist_dir/lordulator_${version}_amd64.deb"
nfpm package --config packaging/linux/nfpm.yaml --packager rpm --target "$dist_dir/lordulator-${version}-1.x86_64.rpm"
