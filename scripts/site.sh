#!/bin/sh
set -eu
cd "$(dirname "$0")"
case "${1:-}" in
  up) docker compose config --quiet && docker compose up -d --build ;;
  check) docker compose config --quiet && docker compose exec -T nginx nginx -t ;;
  down|ps) docker compose "$1" ;;
  logs) docker compose logs --tail 80 ;;
  *) echo "Usage: $0 {up|check|ps|logs|down}" >&2; exit 2 ;;
esac
