#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/package-common.sh" "$@"
command -v dpkg-deb >/dev/null
root="$build_dir/root"
mkdir -p "$root/DEBIAN" "$root/usr/bin"
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o "$root/usr/bin/lordulator" ./cmd/lordulator
chmod 0755 "$root/usr/bin/lordulator"
stage_licenses "$root/usr/share/doc/lordulator"
cat > "$root/DEBIAN/control" <<CONTROL
Package: lordulator
Version: $version
Section: math
Priority: optional
Architecture: amd64
Maintainer: lord-laminat <rychkin06@gmail.com>
Homepage: https://github.com/lord-laminat/Lordulator
Description: Scientific calculator for the terminal
 A Go TUI calculator with expressions, trigonometry and memory operations.
Installed-Size: $(du -sk "$root/usr" | cut -f1)
CONTROL
chmod 0755 "$root/DEBIAN"
chmod 0644 "$root/DEBIAN/control"
dpkg-deb --root-owner-group --build "$root" "$dist_dir/lordulator_${version}_amd64.deb"
