#!/usr/bin/env bash
set -euo pipefail
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
export work
export PATH="$work:$PATH"
cat > "$work/uname" <<'EOF'
#!/usr/bin/env bash
if [[ $1 == -s ]]; then echo Linux; else echo "${CPU:-x86_64}"; fi
EOF
cat > "$work/curl" <<'EOF'
#!/usr/bin/env bash
set -eu
url=${!#}
file=${url##*/}
[[ $url == "https://github.com/rocket-tsang/singbox_tailscale/releases/download/$TAG/$file" ]]
while [[ $1 != -o ]]; do shift; done
cp "$work/$file" "$2"
EOF
chmod +x "$work/uname" "$work/curl"
export TAG=v1.0.0
dest="$work/my bin"
sed "s/^version=SOURCE$/version=$TAG/" scripts/install.sh > "$work/install.sh"
run() { bash "$work/install.sh" --bin-dir "$dest" "$@"; }
reject() {
  if run "$@"; then echo "预期安装失败" >&2; exit 1; fi
  [[ $("$dest/sbts" --version) == v1.0.0 ]]
}
fixture() {
  printf '#!/usr/bin/env bash\necho %s\n' "$TAG" > "$work/sbts-linux-$1"
  (cd "$work" && sha256sum "sbts-linux-$1" > checksums.txt)
}
fixture amd64
run
[[ $("$dest/sbts" --version) == "$TAG" ]]
rm "$work/sbts-linux-amd64"
run
CPU=riscv64 reject
reject --version ../bad
export TAG=v1.1.0 CPU=aarch64
TAG=v0.9.0 fixture arm64
reject --version "$TAG"
fixture arm64
echo bad >> "$work/sbts-linux-arm64"
reject --version "$TAG"
: > "$work/checksums.txt"
reject --version "$TAG"
fixture arm64
run --version "$TAG"
[[ $("$dest/sbts" --version) == "$TAG" ]]
[[ -z $(find "$dest" -name '.sbts.*') ]]
