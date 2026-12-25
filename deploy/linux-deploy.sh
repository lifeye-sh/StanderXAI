#!/usr/bin/env bash
# Stander XAI — One-Command Full-Stack Linux Deployment Script
# Components: Stander XAI + PostgreSQL 15 + Redis 7 + ClickHouse 24.8
# Optional:   --domain <host> (Caddy Auto-HTTPS) | --monitoring (Prometheus)
set -euo pipefail

DOMAIN=""
ENABLE_MONITORING=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --domain)
      DOMAIN="${2:-}"
      shift 2
      ;;
    --monitoring)
      ENABLE_MONITORING=true
      shift
      ;;
    -h|--help)
      echo "Usage: bash deploy/linux-deploy.sh [--domain api.yourdomain.com] [--monitoring]"
      exit 0
      ;;
    *)
      echo "Unknown argument: $1"
      exit 1
      ;;
  esac
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT_DIR}"

echo "==> [1/4] Checking Docker & Docker Compose..."
if ! command -v docker >/dev/null 2>&1; then
  echo "Docker not found. Installing via official script..."
  curl -fsSL https://get.docker.com | sh
  sudo systemctl enable --now docker || true
fi

if ! docker compose version >/dev/null 2>&1; then
  echo "ERROR: Docker Compose v2 plugin ('docker compose') is required."
  exit 1
fi

gen_secret() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 24
  else
    head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n'
  fi
}

echo "==> [2/4] Preparing .env configuration..."
if [[ ! -f .env ]]; then
  PG_PASS="$(gen_secret)"
  REDIS_PASS="$(gen_secret)"
  CH_PASS="$(gen_secret)"
  SESS_SECRET="$(gen_secret)"
  CH_KEY_SECRET="$(gen_secret)"

  BIND_HOST="0.0.0.0"
  COOKIE_SECURE="false"
  TRUSTED_URL=""
  SITE_DOM=":80"

  if [[ -n "${DOMAIN}" ]]; then
    BIND_HOST="127.0.0.1"
    COOKIE_SECURE="true"
    TRUSTED_URL="https://${DOMAIN}"
    SITE_DOM="${DOMAIN}"
  fi

  cat > .env <<EOF
APP_BIND_HOST=${BIND_HOST}
APP_PORT=3000
TZ=UTC
NODE_NAME=stander-xai-node-1

SESSION_SECRET=${SESS_SECRET}
CHANNEL_KEY_SECRET=${CH_KEY_SECRET}

POSTGRES_USER=root
POSTGRES_PASSWORD=${PG_PASS}
POSTGRES_DB=stander_xai

REDIS_PASSWORD=${REDIS_PASS}

CLICKHOUSE_USER=default
CLICKHOUSE_PASSWORD=${CH_PASS}
CLICKHOUSE_DB=stander_xai_logs
LOG_SQL_CLICKHOUSE_TTL_DAYS=90

PROMETHEUS_METRICS_ENABLED=true
STREAMING_TIMEOUT=300

SITE_DOMAIN=${SITE_DOM}
SESSION_COOKIE_SECURE=${COOKIE_SECURE}
SESSION_COOKIE_TRUSTED_URL=${TRUSTED_URL}
TRUSTED_PROXIES=
EOF
  chmod 600 .env
  echo "Created .env with auto-generated secrets (chmod 600)."
  echo "IMPORTANT: Back up CHANNEL_KEY_SECRET from .env safely!"
else
  echo "Existing .env detected; preserving current credentials."
fi

PROFILES=()
if [[ -n "${DOMAIN}" ]]; then
  PROFILES+=(--profile https)
fi
if [[ "${ENABLE_MONITORING}" == "true" ]]; then
  PROFILES+=(--profile monitoring)
fi

echo "==> [3/4] Building & starting Stander XAI + PostgreSQL + Redis + ClickHouse..."
docker compose "${PROFILES[@]}" up -d --build

echo "==> [4/4] Waiting for Stander XAI healthcheck..."
for i in $(seq 1 40); do
  if curl -fsS http://127.0.0.1:3000/api/status | grep -q '"success":true'; then
    echo ""
    echo "============================================================"
    echo " Stander XAI full stack is UP and HEALTHY!"
    docker compose "${PROFILES[@]}" ps
    echo "------------------------------------------------------------"
    if [[ -n "${DOMAIN}" ]]; then
      echo " Console URL : https://${DOMAIN}  (Complete /setup on first visit)"
    else
      echo " Console URL : http://<SERVER-IP>:3000  (Complete /setup on first visit)"
    fi
    if [[ "${ENABLE_MONITORING}" == "true" ]]; then
      echo " Prometheus  : http://127.0.0.1:9090"
    fi
    echo "============================================================"
    exit 0
  fi
  sleep 3
done

echo "WARNING: Service did not respond healthy within 120s. Check logs:"
docker compose logs --tail=60 stander-xai
exit 1
