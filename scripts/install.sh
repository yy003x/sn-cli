#!/bin/sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
prefix=${PREFIX:-"$HOME/.local"}
bin_dir="$prefix/bin"
cli_source="$root/build/sn-cli"
commit_source="$root/bin/commit"
test -x "$cli_source" || {
  printf '%s\n' 'Build first: make build' >&2
  exit 1
}
test -x "$commit_source" || {
  printf 'Missing bundled command: %s\n' "$commit_source" >&2
  exit 1
}

# 只替换本产品的 Go 二进制；不以通用版本输出判断文件归属。
owns_cli() {
  go version -m "$1" 2>/dev/null | awk '$1 == "path" && $2 == "github.com/yy003x/sn-cli/cmd/sn-cli" { found=1 } END { exit !found }'
}

# commit 是 Bash 脚本，按脚本内的固定标记行判断归属。
owns_commit() {
  grep -qx '# sn-cli-bundled-command: commit' "$1"
}

# 写入前检查全部目标，任一冲突都不安装，避免只装上一个命令。
check_target() {
  target="$bin_dir/$1"
  if [ -L "$target" ]; then
    printf 'Refusing to replace symlink: %s\n' "$target" >&2
    exit 1
  elif [ -e "$target" ] && ! "$2" "$target"; then
    printf 'Refusing unrelated command: %s\n' "$target" >&2
    exit 1
  fi
}
check_target sn-cli owns_cli
check_target commit owns_commit

mkdir -p "$bin_dir"
stage=$(mktemp -d "$bin_dir/.sn-cli-install.XXXXXX")
trap 'rm -rf "$stage"' EXIT HUP INT TERM
cp "$cli_source" "$stage/sn-cli"
cp "$commit_source" "$stage/commit"
chmod 755 "$stage/sn-cli" "$stage/commit"
mv -f "$stage/sn-cli" "$bin_dir/sn-cli"
mv -f "$stage/commit" "$bin_dir/commit"
printf 'Installed %s (standalone Go binary)\n' "$bin_dir/sn-cli"
printf 'Installed %s (standalone Bash script)\n' "$bin_dir/commit"
