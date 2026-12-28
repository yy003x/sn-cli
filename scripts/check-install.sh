#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT HUP INT TERM
export HOME="$test_root"
unset SN_CLI_HOME

# 命令冲突时，配置也不应写入。
expect_refused() {
  prefix="$test_root/$1"
  if SN_CLI_HOME="$prefix/home" PREFIX="$prefix" sh "$root/scripts/install.sh" >/dev/null 2>&1; then
    printf 'Installer replaced %s in %s\n' "$2" "$prefix" >&2
    exit 1
  fi
  test ! -e "$prefix/bin/$3"
  test ! -e "$prefix/home"
}

expect_home_refused() {
  if SN_CLI_HOME="$1" PREFIX="$test_root/refused" sh "$root/scripts/install.sh" >/dev/null 2>&1; then
    printf 'Installer accepted unsafe home: %s\n' "$1" >&2
    exit 1
  fi
  test ! -e "$test_root/refused/bin/sn-cli"
  test ! -e "$test_root/refused/bin/commit"
}

PREFIX="$test_root/prefix" sh "$root/scripts/install.sh"
test ! -L "$test_root/prefix/bin/sn-cli"
test ! -L "$test_root/prefix/bin/commit"
configs="$HOME/.sn/configs"
cli="$test_root/prefix/bin/sn-cli"
test "$("$cli" profile list)" = "$(printf 'cc\ncx')"
"$cli" profile check
cmp "$root/configs/cc.json" "$configs/cc.json"
cmp "$root/configs/cx.json" "$configs/cx.json"
test -d "$HOME/.codex-aip"

# 旧安装已有默认 cx 但缺少 CODEX_HOME。重装应补目录，保留改过的 cc。
rmdir "$HOME/.codex-aip"
cp "$root/configs/cc-glm.json" "$configs/cc.json"
PREFIX="$test_root/prefix" sh "$root/scripts/install.sh"
test -d "$HOME/.codex-aip"
cmp "$root/configs/cc-glm.json" "$configs/cc.json"
"$cli" --help >/dev/null
"$test_root/prefix/bin/commit" --help >/dev/null
test -z "$(find "$test_root/prefix/bin" -name '.sn-cli-install.*')"

# 即使安装中断且暂存目录残留，严格加载也能读取所有 Profile。
test -z "$(find "$HOME/.sn" -name '.sn-cli-install.*')"
mkdir "$HOME/.sn/state/.sn-cli-install.interrupted"
"$cli" --json profile list >/dev/null

# 保留自定义 cx 和非默认配置，且不为自定义 cx 创建默认 Codex 目录。
custom="$test_root/custom home"
mkdir -p "$custom/configs" "$test_root/custom-user"
cp "$root/configs/cx-lite.json" "$custom/configs/cx.json"
cp "$root/configs/sn-code.json" "$custom/configs/sn-code.json"
HOME="$test_root/custom-user" SN_CLI_HOME="$custom" PREFIX="$test_root/prefix" sh "$root/scripts/install.sh"
test ! -e "$test_root/custom-user/.codex-aip"
cmp "$root/configs/cc.json" "$custom/configs/cc.json"
cmp "$root/configs/cx-lite.json" "$custom/configs/cx.json"
cmp "$root/configs/sn-code.json" "$custom/configs/sn-code.json"

# 先按运行时规则清理路径段，再检查最终 home。父目录别名不能改变 .. 的含义。
mkdir -p "$test_root/physical/home"
ln -s "$test_root/physical/home" "$test_root/home-link"
expect_home_refused "$test_root/home-link/."
expect_home_refused "$test_root/home-link/child/.."
test ! -e "$test_root/physical/home/configs"
normalized="$test_root/home-link/../normalized"
SN_CLI_HOME="$normalized" PREFIX="$test_root/prefix" sh "$root/scripts/install.sh"
test -f "$test_root/normalized/configs/cx.json"
test ! -e "$test_root/physical/normalized"
SN_CLI_HOME="$normalized" "$cli" --json profile list >/dev/null

# 配置和暂存目录都不能通过软链接重定向。
mkdir "$test_root/redirect" "$test_root/outside-dir"
for dir in configs state; do
  mkdir "$test_root/redirect/$dir"
  ln -s "$test_root/outside-dir" "$test_root/redirect/$dir/$dir"
  expect_home_refused "$test_root/redirect/$dir"
done
test ! -e "$test_root/redirect/state/configs/cc.json"
test ! -e "$test_root/outside-dir/cc.json"

# 不跟随悬空的配置软链接，也不提前写入另一份配置。
mkdir -p "$test_root/linked/configs"
ln -s "$test_root/outside" "$test_root/linked/configs/cx.json"
expect_home_refused "$test_root/linked"
test -L "$test_root/linked/configs/cx.json"
test ! -e "$test_root/outside"
test ! -e "$test_root/linked/configs/cc.json"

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
printf '%s\n' 'Install: default profiles, custom home, updates and collision protection passed'
