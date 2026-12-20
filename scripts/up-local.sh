#!/bin/sh
# 有本机 Go 工具链时，可跳过下载 Go 构建镜像。仅适用于本机 Docker。
set -eu
cd "$(dirname "$0")"
docker compose config --quiet
arch=$(docker version --format '{{.Server.Arch}}')
work=$(mktemp -d)
trap 'rm -f "$work/auth" "$work/Dockerfile" "$work/local.yaml"; rmdir "$work"' EXIT
(cd ../go && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$work/auth" .)
cat > "$work/Dockerfile" <<'END'
FROM scratch
COPY auth /auth
USER 65532:65532
ENTRYPOINT ["/auth"]
END
cat > "$work/local.yaml" <<END
services:
  auth:
    build:
      context: "$work"
      dockerfile: Dockerfile
END
docker compose -f compose.yaml -f "$work/local.yaml" up -d --build
