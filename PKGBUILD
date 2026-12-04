# Maintainer: vlkaz20 <vl.kaz181106@gmail.com>
pkgname=lordulator-git
pkgver=0.1.r1.g0000000
pkgrel=1
pkgdesc='Scientific terminal calculator with expressions and memory'
arch=('x86_64')
url='https://github.com/lord-laminat/Lordulator'
license=('GPL-3.0-only')
makedepends=('git' 'go>=1.24')
provides=('lordulator')
conflicts=('lordulator')
options=('!debug' '!lto')
source=('lordulator::git+https://github.com/lord-laminat/Lordulator.git#branch=main')
sha256sums=('SKIP')

pkgver() {
  cd "$srcdir/lordulator"
  printf '0.1.r%s.g%s' "$(git rev-list --count HEAD)" "$(git rev-parse --short HEAD)"
}

prepare() {
  cd "$srcdir/lordulator"
  go mod download
}

build() {
  cd "$srcdir/lordulator"
  CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags='-s -w' -o lordulator ./cmd/lordulator
}

check() {
  cd "$srcdir/lordulator"
  go test -mod=readonly ./...
}

package() {
  cd "$srcdir/lordulator"
  install -Dm755 lordulator "$pkgdir/usr/bin/lordulator"
  # Reuse the license collection routine from the source checkout.
  bash -c 'source scripts/package-common.sh 0.1.0; stage_licenses "$1"' _ "$pkgdir/usr/share/licenses/lordulator-git"
}
