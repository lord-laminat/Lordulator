#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/package-common.sh" "$@"
: "${ISCC_PATH:?Set ISCC_PATH to the Inno Setup compiler}"
mkdir -p "$build_dir/stage"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o "$build_dir/stage/lordulator.exe" ./cmd/lordulator
stage_licenses "$build_dir/stage/licenses"
MSYS_NO_PATHCONV=1 "$ISCC_PATH" "/DVersion=$version" "/DStageDir=$(cygpath -w "$build_dir/stage")" "/DOutputPath=$(cygpath -w "$dist_dir")" "$(cygpath -w packaging/windows/lordulator.iss)"
