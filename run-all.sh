#!/usr/bin/env bash

set -Eeuo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_DIR"

export APP_ENV="${APP_ENV:-dev}"
export COMPOSE_MENU="${COMPOSE_MENU:-false}"

if ! command -v docker >/dev/null 2>&1; then
  echo "Error: Docker no está instalado o no está disponible en PATH." >&2
  exit 1
fi

if ! docker info >/dev/null 2>&1; then
  if [[ "$(uname -s)" != "Darwin" ]]; then
    echo "Error: Docker no está iniciado." >&2
    exit 1
  fi

  echo "Docker está apagado. Iniciando Docker Desktop en segundo plano..."
  if ! open -gj -a Docker; then
    echo "Error: no fue posible iniciar Docker Desktop." >&2
    exit 1
  fi

  docker_ready=false
  for attempt in {1..60}; do
    if docker info >/dev/null 2>&1; then
      docker_ready=true
      break
    fi
    sleep 1
  done

  if [[ "$docker_ready" != "true" ]]; then
    echo "Error: Docker no estuvo disponible después de 60 segundos." >&2
    exit 1
  fi
fi

cleanup() {
  trap - EXIT INT TERM
  echo
  echo "Deteniendo servicios de Dalibra..."
  docker compose down
}

trap cleanup EXIT INT TERM

echo "Iniciando Dalibra API en ambiente: $APP_ENV"
echo "API: http://127.0.0.1:${SERVER_PORT:-8080}"
echo "Health: http://127.0.0.1:${SERVER_PORT:-8080}/health"
echo

docker compose up --build --remove-orphans
