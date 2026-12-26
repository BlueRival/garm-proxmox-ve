#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 The garm-provider-proxmox Authors
#
# Builds what a release publishes into dist: for each processor type an archive
# and a Debian package, and the checksums. The version comes from the file
# VERSION. Two builds of the same files are the same, byte for byte.
# It needs Go and the GNU tools of Debian or Ubuntu.
set -euo pipefail

cd "$(dirname "$(realpath "${BASH_SOURCE[0]}")")/.."
name=garm-proxmox-ve
version="$(cat VERSION)"
: "${version:?the file VERSION is empty}"
# The date in the archives and packages. It is fixed, so that a build of the
# same files never differs.
export SOURCE_DATE_EPOCH=1767225600
export CGO_ENABLED=0 GOOS=linux
umask 022

rm -rf ./dist
mkdir -p ./dist
work="$(mktemp -d)"
trap 'rm -rf "${work:?}"' EXIT

for arch in amd64 arm64; do
  files="$work/$arch"
  mkdir -p "$files/archive" "$files/deb/DEBIAN" "$files/deb/usr/bin" "$files/deb/usr/share/doc/$name/examples"
  GOARCH="$arch" go build -trimpath -buildvcs=false \
    -ldflags "-s -w -X github.com/BlueRival/$name/internal/version.Version=$version" \
    -o "$files/archive/$name" .

  cp -R LICENSE README.md docs examples "$files/archive/"
  tar --create --sort=name --mtime="@$SOURCE_DATE_EPOCH" --owner=0 --group=0 --numeric-owner \
    --directory "$files/archive" . | gzip --no-name --best > "dist/${name}_linux_$arch.tar.gz"

  install -m 0755 "$files/archive/$name" "$files/deb/usr/bin/$name"
  install -m 0644 LICENSE README.md "$files/deb/usr/share/doc/$name/"
  install -m 0644 "examples/$name.toml" "$files/deb/usr/share/doc/$name/examples/"
  cat > "$files/deb/DEBIAN/control" << CONTROL
Package: $name
Version: $version
Architecture: $arch
Maintainer: The $name Authors <https://github.com/BlueRival/$name>
Installed-Size: $(du --apparent-size -sk "$files/deb/usr" | cut -f1)
Section: utils
Priority: optional
Homepage: https://github.com/BlueRival/$name
Description: GARM provider for Proxmox VE
 An external provider for GARM (GitHub Actions Runner Manager). It runs each
 GitHub Actions job in a new Proxmox VE virtual machine.
CONTROL
  dpkg-deb --root-owner-group --build "$files/deb" "dist/${name}_$arch.deb" > /dev/null
done
(cd dist && sha256sum -- * > "$work/checksums")
cp "$work/checksums" "dist/${name}_checksums.txt"
