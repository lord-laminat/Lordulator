#!/usr/bin/env bash
# Shared setup for native package builders. Source from a package script.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
version=${1:?Pass a version such as 0.1.1}
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo 'Version must have the form MAJOR.MINOR.PATCH' >&2
  exit 1
fi
mkdir -p dist
dist_dir="$PWD/dist"
build_dir=$(mktemp -d "${TMPDIR:-/tmp}/lordulator-package.XXXXXX")
trap 'rm -rf "$build_dir"' EXIT
export CGO_ENABLED=0

stage_licenses() {
  local destination=$1 module directory name
  mkdir -p "$destination"
  cp LICENSE "$destination/LICENSE"
  # Include the license notices of the linked Go dependencies.
  while read -r module directory; do
    [[ -n "$module" ]] || continue
    for name in LICENSE LICENSE.txt LICENSE.md COPYING COPYING.txt; do
      if [[ -f "$directory/$name" ]]; then
        mkdir -p "$destination/${module//\//_}"
        cp "$directory/$name" "$destination/${module//\//_}/$name"
      fi
    done
  done < <(go list -m -f '{{if not .Main}}{{.Path}} {{.Dir}}{{end}}' all)
}
