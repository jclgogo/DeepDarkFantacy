#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ $(docker version --format '{{.Server.Os}}/{{.Server.Arch}}') != linux/amd64 ]]; then
  echo '此部署包只用于 linux/amd64 Docker 主机。' >&2
  exit 1
fi
if [[ ${VAN_PASSWORD+x} == x && ! $VAN_PASSWORD =~ [^[:space:]] ]]; then
  echo 'VAN_PASSWORD 不能为空。' >&2
  exit 1
fi
if [[ ! -f .env ]]; then
  origin=${1:-}
  if [[ ! $origin =~ ^https://[a-zA-Z0-9.-]+(:[0-9]+)?$ ]]; then
    echo '首次运行示例：./deploy.sh https://example.com（不含 /van/ 或末尾斜杠）' >&2
    exit 1
  fi
  (
    umask 077
    set -C
    if [[ ${VAN_PASSWORD+x} == x ]]; then
      printf 'PUBLIC_ORIGIN=%s\n' "$origin" > .env
      echo '使用启动环境中的 VAN_PASSWORD，未将口令写入 .env。'
    else
      secret=$(openssl rand -hex 16)
      printf 'PUBLIC_ORIGIN=%s\nVAN_PASSWORD=%s\n' "$origin" "$secret" > .env
      echo '已生成 .env，查看 VAN_PASSWORD 获取口令。后续部署保留此文件。'
    fi
  )
elif [[ $# -gt 0 ]] && ! grep -Fqx "PUBLIC_ORIGIN=$1" .env; then
  echo '已有 .env，请直接修改其中的 PUBLIC_ORIGIN 后无参数运行。' >&2
  exit 1
fi
unset PUBLIC_ORIGIN
docker compose config --quiet
docker load -i images.tar
docker compose up -d --no-build --pull never --force-recreate
docker compose exec -T nginx nginx -t
for attempt in {1..20}; do
  status=$(curl --noproxy '*' -s --max-time 2 -o /dev/null -w '%{http_code}' http://127.0.0.1:18080/van/library.js || true)
  if [[ $status == 401 ]]; then
    echo '认证服务正常。请检查宿主机 NGINX 的 /van/ 转发。'
    exit 0
  fi
  sleep 1
done
echo '认证检查失败，请检查 docker compose logs --tail 50' >&2
exit 1
