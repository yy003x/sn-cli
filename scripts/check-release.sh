#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
version=${VERSION:?Set VERSION}
out="$root/release/$version"
test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT HUP INT TERM
(
  cd "$out"
  if command -v sha256sum >/dev/null 2>&1; then sha256sum -c checksums.txt; else shasum -a 256 -c checksums.txt; fi
)
test "$(find "$out" -name '*.tar.gz' | wc -l | tr -d ' ')" = 4
os=$(go env GOOS)
arch=$(go env GOARCH)
name="sn-cli-$version-$os-$arch"
tar -xzf "$out/$name.tar.gz" -C "$test_root"
export HOME="$test_root"
unset SN_CLI_HOME PREFIX
sh "$test_root/$name/install.sh"
"$HOME/.local/bin/sn-cli" --version | grep -F "$version"
"$HOME/.local/bin/sn-cli" --help >/dev/null
"$HOME/.local/bin/commit" --help >/dev/null
cmp "$root/configs/cc.json" "$HOME/.sn/configs/cc.json"
cmp "$root/configs/cx.json" "$HOME/.sn/configs/cx.json"
test -d "$HOME/.codex-aip"
"$HOME/.local/bin/sn-cli" --json profile list >/dev/null
printf '%s\n' 'Release checksums, four targets and native installation passed'
