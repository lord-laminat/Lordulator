#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export EXPECTED_SHA=${1:-$(git rev-parse HEAD)}
docker run --rm -e EXPECTED_SHA -v "$PWD:/work:ro" archlinux:base-devel bash -euc '
  pacman -Syu --noconfirm git go
  useradd -m builder
  cp /work/packaging/arch/PKGBUILD /home/builder/PKGBUILD
  sed -i "s/#branch=main/#commit=$EXPECTED_SHA/" /home/builder/PKGBUILD
  chown builder:builder /home/builder/PKGBUILD
  su builder -c "cd /home/builder && makepkg --force --noconfirm"
  pacman -U --noconfirm /home/builder/lordulator-git-*.pkg.tar.zst
  test -x /usr/bin/lordulator
  test -f /usr/share/licenses/lordulator-git/LICENSE
  pacman -R --noconfirm lordulator-git
  test ! -e /usr/bin/lordulator
'
