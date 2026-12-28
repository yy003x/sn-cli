#!/bin/sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# 发布包将安装脚本与两个命令放在同一目录，源码树使用构建产物。
if [ -f "$root/sn-cli" ]; then
  cli_source="$root/sn-cli"
  commit_source="$root/commit"
else
  root=$(dirname "$root")
  cli_source="$root/build/sn-cli"
  commit_source="$root/bin/commit"
fi
prefix=${PREFIX:-"$HOME/.local"}
bin_dir="$prefix/bin"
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

install_defaults() (
  # 用本次构建的 sn-cli 解析路径，不依赖 PATH 上已有的版本。
  sn_home=$("$cli_source" __install-home)
  config_dir="${sn_home:?}/configs"
  state_dir="$sn_home/state"
  for dir in "$config_dir" "$state_dir"; do
    if [ -L "$dir" ] || { [ -e "$dir" ] && [ ! -d "$dir" ]; }; then
      printf 'Expected a directory, not a file or symlink: %s\n' "$dir" >&2
      exit 1
    fi
  done

  # 先检查两个目标，只暂存缺失的配置。已有文件即使与示例不同也保留。
  set --
  for name in cc.json cx.json; do
    target="$config_dir/$name"
    if [ -L "$target" ] || { [ -e "$target" ] && [ ! -f "$target" ]; }; then
      printf 'Refusing non-regular profile: %s\n' "$target" >&2
      exit 1
    elif [ -f "$target" ]; then
      printf 'Kept existing profile %s\n' "$target"
    else
      set -- "$@" "$name"
    fi
  done
  umask 077
  # 显式指定 CODEX_HOME 时 Codex 需要目录已存在。重装也能修复旧版安装的默认 cx。
  if [ ! -f "$config_dir/cx.json" ] || cmp -s "$root/configs/cx.json" "$config_dir/cx.json"; then
    mkdir -p "${HOME:?}/.codex-aip"
  fi
  [ "$#" -gt 0 ] || exit 0
  # Profile 加载会严格检查 configs 的每个条目，暂存文件只能放在扫描范围外。
  mkdir -p "$config_dir" "$state_dir"
  config_stage=$(mktemp -d "$state_dir/.sn-cli-install.XXXXXX")
  trap 'rm -rf "$config_stage"' EXIT HUP INT TERM
  for name do
    cp "$root/configs/$name" "$config_stage/$name"
  done
  for name do
    # 硬链接一次发布完整文件，即使此时出现同名配置也不会覆盖。
    ln "$config_stage/$name" "$config_dir/"
    printf 'Installed profile %s/%s\n' "$config_dir" "$name"
  done
)

mkdir -p "$bin_dir"
stage=$(mktemp -d "$bin_dir/.sn-cli-install.XXXXXX")
trap 'rm -rf "$stage"' EXIT HUP INT TERM
cp "$cli_source" "$stage/sn-cli"
cp "$commit_source" "$stage/commit"
chmod 755 "$stage/sn-cli" "$stage/commit"
install_defaults
mv -f "$stage/sn-cli" "$bin_dir/sn-cli"
mv -f "$stage/commit" "$bin_dir/commit"
printf 'Installed %s (standalone Go binary)\n' "$bin_dir/sn-cli"
printf 'Installed %s (standalone Bash script)\n' "$bin_dir/commit"
