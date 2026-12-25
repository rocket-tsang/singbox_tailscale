#!/usr/bin/env bash
set -euo pipefail

# 发布时替换为当前标签，避免安装过程中 latest 改变。
version=SOURCE
dest=/usr/local/bin
fail() { echo "安装失败：$*" >&2; exit 1; }
while (( $# )); do
  case $1 in
    --version) version=${2:?缺少版本号}; shift 2 ;;
    --bin-dir) dest=${2:?缺少安装目录}; shift 2 ;;
    -h|--help) echo "bash install.sh [--version vX.Y.Z] [--bin-dir /绝对路径]"; exit 0 ;;
    *) fail "未知参数 $1" ;;
  esac
done
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "请下载 Release 中的 install.sh 或指定 --version vX.Y.Z"
[[ $dest == /* ]] || fail "安装目录必须是绝对路径"
[[ $(uname -s) == Linux ]] || fail "仅支持 Linux"
case $(uname -m) in
  x86_64|amd64) asset=sbts-linux-amd64 ;;
  aarch64|arm64) asset=sbts-linux-arm64 ;;
  *) fail "不支持的 CPU 架构" ;;
esac

mkdir -p "$dest"
[[ -w $dest ]] || fail "请使用 sudo 或通过 --bin-dir 指定可写目录"
tmp=$(mktemp -d "$dest/.sbts.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
base=https://github.com/rocket-tsang/singbox_tailscale/releases/download/$version
fetch() {
  curl -q -fsSL --proto '=https' --retry 3 --connect-timeout 15 -o "$tmp/$1" "$base/$1"
}

echo "正在安装 $asset $version"
fetch checksums.txt
expected=$(awk -v file="$asset" '$2 == file || $2 == "*" file {print $1}' "$tmp/checksums.txt")
[[ $expected =~ ^[a-f0-9]{64}$ ]] || fail "校验清单缺失或无效"
target=$dest/sbts
if [[ -f $target && -x $target && ! -L $target && $(sha256sum "$target") == "$expected "* ]]; then
  echo "已安装 $version，无需更新"
  exit 0
fi
fetch "$asset"
[[ $(sha256sum "$tmp/$asset") == "$expected "* ]] || fail "SHA256 校验失败"
chmod 755 "$tmp/$asset"
[[ $("$tmp/$asset" --version) == "$version" ]] || fail "程序版本验证失败"
mv -fT "$tmp/$asset" "$target"
echo "已安装 $target $version，请运行 $target --help"
