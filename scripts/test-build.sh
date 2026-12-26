#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 The garm-provider-proxmox Authors
#
# Tests the files in dist as a user gets them: what they hold, their checksums,
# and that the program in them starts. With --install it also installs the Debian
# package with the commands of the home page, runs it and removes it, which
# needs sudo.
set -euo pipefail

cd "$(dirname "$(realpath "${BASH_SOURCE[0]}")")/.."
name=garm-proxmox-ve
version="$(cat VERSION)"
work="$(mktemp -d)"
trap 'rm -rf "${work:?}"' EXIT

fail() {
  echo "$1" >&2
  exit 1
}

(cd dist && sha256sum --check --quiet "${name}_checksums.txt")

want="$(cd dist && printf '%s\n' -- * | tail -n +2)"
[[ "$want" == "$(printf '%s\n' ${name}_amd64.deb ${name}_arm64.deb ${name}_checksums.txt ${name}_linux_amd64.tar.gz ${name}_linux_arm64.tar.gz)" ]] ||
  fail "dist holds other files: $want"

documents="$(find docs examples -type f | sort)"
for arch in amd64 arm64; do
  tar -tzf "dist/${name}_linux_$arch.tar.gz" | sed -n 's|^\./\(.*[^/]\)$|\1|p' | sort > "$work/files"
  printf '%s\n' LICENSE README.md "$name" "$documents" | sort | diff - "$work/files" ||
    fail "the archive for $arch holds other files"
  [[ "$(dpkg-deb --field "dist/${name}_$arch.deb" Version Architecture | tr '\n' ' ')" == "Version: $version Architecture: $arch " ]] ||
    fail "the package for $arch has another version or architecture"
done

arch="$(dpkg --print-architecture)"
tar -xzf "dist/${name}_linux_$arch.tar.gz" -C "$work" "./$name"
[[ "$("$work/$name" version)" == "$version" ]] || fail "the program in the archive does not say version $version"

if [[ "${1:-}" == --install ]]; then
  # The commands of the home page, with a mock of curl that takes the files from dist.
  mkdir "$work/bin" "$work/home"
  cat > "$work/bin/curl" << 'EOF'
#!/bin/sh
for url; do :; done
cp "$DIST/${url##*/}" .
EOF
  chmod +x "$work/bin/curl"
  awk 'index($0, "\140\140\140") == 1 { code = !code; next } code' site/pages/overview/examples/1-install.md > "$work/install"
  grep -q "${name}_amd64.deb" "$work/install" || fail "the home page has no install commands"
  sed -i "s/amd64/$arch/g" "$work/install"
  (cd "$work/home" && DIST="$OLDPWD/dist" PATH="$work/bin:$PATH" bash -euo pipefail "$work/install")
  [[ "$("/usr/bin/$name" version)" == "$version" ]] || fail "the installed program does not say version $version"
  sudo dpkg --remove "$name"
  [[ ! -e "/usr/bin/$name" ]] || fail "the program is still there after its package was removed"
fi
echo "The files in dist are correct."
