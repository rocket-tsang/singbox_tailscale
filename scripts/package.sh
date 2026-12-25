#!/usr/bin/env bash
set -euo pipefail

tag=${1:?请指定版本 vX.Y.Z}
[[ $tag =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] || {
  echo "仅支持正式版本 vX.Y.Z" >&2
  exit 1
}
out=dist/release
mkdir -p "$out"
flags="-s -w -X main.version=$tag -X main.commit=$(git rev-parse HEAD) -X main.buildTime=$(date -u +%FT%TZ)"
for target in linux-amd64 linux-arm64 windows-amd64; do
  name=sbts-$target
  if [[ $target == windows-* ]]; then name+=.exe; fi
  CGO_ENABLED=0 GOOS=${target%-*} GOARCH=${target#*-} \
    go build -trimpath -ldflags "$flags" -o "$out/$name" ./cmd/sbts
done
cp config-web/dist/index.html "$out/config-web.html"
sed "s/^version=SOURCE$/version=$tag/" scripts/install.sh > "$out/install.sh"
grep -qx "version=$tag" "$out/install.sh"
cd "$out"
sha256sum sbts-linux-amd64 sbts-linux-arm64 sbts-windows-amd64.exe config-web.html install.sh > checksums.txt
sha256sum -c checksums.txt
