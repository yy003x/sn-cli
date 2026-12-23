#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT HUP INT TERM

# 冲突前缀下安装必须失败，且已有文件与另一个命令都保持原样。
expect_refused() {
  prefix="$test_root/$1"
  if PREFIX="$prefix" sh "$root/scripts/install.sh" >/dev/null 2>&1; then
    printf 'Installer replaced %s in %s\n' "$2" "$prefix" >&2
    exit 1
  fi
  test ! -e "$prefix/bin/$3"
}

PREFIX="$test_root/prefix" sh "$root/scripts/install.sh"
test ! -L "$test_root/prefix/bin/sn-cli"
test ! -L "$test_root/prefix/bin/commit"
PREFIX="$test_root/prefix" sh "$root/scripts/install.sh"
HOME="$test_root" "$test_root/prefix/bin/sn-cli" --help >/dev/null
HOME="$test_root" "$test_root/prefix/bin/commit" --help >/dev/null
test -z "$(find "$test_root/prefix/bin" -name '.sn-cli-install.*')"

for name in sn-cli commit; do
  other=commit
  test "$name" = sn-cli || other=sn-cli
  mkdir -p "$test_root/unrelated-$name/bin" "$test_root/symlink-$name/bin"
  printf '%s\n' 'unrelated command' > "$test_root/unrelated-$name/bin/$name"
  expect_refused "unrelated-$name" "an unrelated $name" "$other"
  test "$(cat "$test_root/unrelated-$name/bin/$name")" = 'unrelated command'
  ln -s "$test_root/unrelated-$name/bin/$name" "$test_root/symlink-$name/bin/$name"
  expect_refused "symlink-$name" "a $name symlink" "$other"
  test -L "$test_root/symlink-$name/bin/$name"
  test "$(cat "$test_root/unrelated-$name/bin/$name")" = 'unrelated command'
done
test ! -e "$test_root/.sn"
printf '%s\n' 'Install: fresh installation, idempotence, executable isolation and collision protection passed'
