#!/usr/bin/env bash
# Mac / Linux 打包机执行。输出固定为 Ubuntu x86_64 使用的离线包。
set -euo pipefail
cd "$(dirname "$0")/.."
export COPYFILE_DISABLE=1
name=ddf-linux-amd64
mkdir -p dist
work=$(mktemp -d "$PWD/dist/.build.XXXXXX")
trap 'rm -rf -- "$work"' EXIT
pkg="$work/$name"
mkdir -p "$work/build" "$pkg/static/resources"

echo '[1/4] Go 测试与 Linux x86_64 交叉编译'
(
  cd go
  go test ./...
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/build/auth" .
)
cp scripts/ubuntu/Dockerfile "$work/build/"
docker build --platform linux/amd64 -t ddf-auth:linux-amd64 "$work/build"

echo '[2/4] 准备 NGINX 与认证镜像'
base=nginx:1.30-alpine
if [[ $(docker image inspect -f '{{.Os}}/{{.Architecture}}' "$base" 2>/dev/null || true) != linux/amd64 ]]; then
  docker pull --platform linux/amd64 "$base"
fi
docker tag "$base" ddf-nginx:linux-amd64
for image in ddf-auth:linux-amd64 ddf-nginx:linux-amd64; do
  [[ $(docker image inspect -f '{{.Os}}/{{.Architecture}}' "$image") == linux/amd64 ]] || exit 1
done
docker save -o "$pkg/images.tar" ddf-auth:linux-amd64 ddf-nginx:linux-amd64

echo '[3/4] 复制网页、媒体与部署文件'
cp scripts/ubuntu/{deploy.sh,compose.yaml,README.md} scripts/{default.conf,host-nginx.conf} "$pkg/"
cp static/{index.html,login.html,library.js,player.js} "$pkg/static/"
for path in static/resources/*/photos/*.jpg static/resources/*/clips/*.{mp3,mp4}; do
  [[ -f $path ]] || continue
  mkdir -p "$pkg/${path%/*}"
  cp "$path" "$pkg/$path"
done
chmod -R a+rX "$pkg/static"
chmod 644 "$pkg/default.conf"
chmod 755 "$pkg/deploy.sh"
echo '[4/4] 生成离线包'
tar -czf "$work/$name.tar.gz" -C "$work" "$name"
mv "$work/$name.tar.gz" dist/
(cd dist; if command -v sha256sum >/dev/null; then sha256sum "$name.tar.gz"; else shasum -a 256 "$name.tar.gz"; fi > "$name.tar.gz.sha256")
ls -lh "dist/$name.tar.gz"
