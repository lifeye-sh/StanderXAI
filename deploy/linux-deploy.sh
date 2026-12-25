#!/usr/bin/env bash
# Stander XAI — One-Command Full-Stack Linux Deployment Script
# Components: Stander XAI + PostgreSQL 15 + Redis 7 + ClickHouse 24.8
# Optional:   --port <port> | --domain <host> (Caddy HTTPS) | --monitoring (Prometheus)
set -euo pipefail

DOMAIN=""
ENABLE_MONITORING=false
CLI_APP_PORT=""
CLI_HTTP_PORT=""
CLI_HTTPS_PORT=""
CLI_PROM_PORT=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    -p|--port)
      CLI_APP_PORT="${2:-}"
      shift 2
      ;;
    --http-port)
      CLI_HTTP_PORT="${2:-}"
      shift 2
      ;;
    --https-port)
      CLI_HTTPS_PORT="${2:-}"
      shift 2
      ;;
    --prometheus-port)
      CLI_PROM_PORT="${2:-}"
      shift 2
      ;;
    --domain)
      DOMAIN="${2:-}"
      shift 2
      ;;
    --monitoring)
      ENABLE_MONITORING=true
      shift
      ;;
    -h|--help)
      cat <<'HELP'
Usage: bash deploy/linux-deploy.sh [options]

Options:
  -p, --port <port>             External port for Stander XAI (default: 3000)
      --domain <host>           Enable Caddy automatic HTTPS for this domain
      --http-port <port>        External HTTP port for Caddy (default: 80)
      --https-port <port>       External HTTPS port for Caddy (default: 443)
      --monitoring              Enable Prometheus metrics scraper
      --prometheus-port <port>  Local port for Prometheus UI (default: 9090)
  -h, --help                    Show this help message

Examples:
  bash deploy/linux-deploy.sh --port 8080
  bash deploy/linux-deploy.sh --port 8080 --monitoring --prometheus-port 9091
  bash deploy/linux-deploy.sh --domain api.yourdomain.com --monitoring
HELP
      exit 0
      ;;
    *)
      echo "Unknown argument: $1"
      exit 1
      ;;
  esac
done

validate_port() {
  local name="$1"
  local val="$2"
  if [[ -n "${val}" ]] && ! [[ "${val}" =~ ^[0-9]+$ && "${val}" -ge 1 && "${val}" -le 65535 ]]; then
    echo "ERROR: Invalid ${name}: '${val}' (must be 1..65535)"
    exit 1
  fi
}

validate_port "--port" "${CLI_APP_PORT}"
validate_port "--http-port" "${CLI_HTTP_PORT}"
validate_port "--https-port" "${CLI_HTTPS_PORT}"
validate_port "--prometheus-port" "${CLI_PROM_PORT}"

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

upsert_env() {
  local key="$1"
  local val="$2"
  if grep -q "^${key}=" .env; then
    sed -i.bak "s|^${key}=.*|${key}=${val}|" .env && rm -f .env.bak
  else
    echo "${key}=${val}" >> .env
  fi
}

echo "==> [2/4] Preparing .env configuration..."
if [[ ! -f .env ]]; then
  PG_PASS="$(gen_secret)"
  REDIS_PASS="$(gen_secret)"
  CH_PASS="$(gen_secret)"
  SESS_SECRET="$(gen_secret)"
  CH_KEY_SECRET="$(gen_secret)"

  APP_PORT="${CLI_APP_PORT:-3000}"
  HTTP_PORT="${CLI_HTTP_PORT:-80}"
  HTTPS_PORT="${CLI_HTTPS_PORT:-443}"
  PROM_PORT="${CLI_PROM_PORT:-9090}"

  BIND_HOST="0.0.0.0"
  COOKIE_SECURE="false"
  TRUSTED_URL=""
  SITE_DOM=":80"

  if [[ -n "${DOMAIN}" ]]; then
    BIND_HOST="127.0.0.1"
    COOKIE_SECURE="true"
    TRUSTED_URL="https://${DOMAIN}"
    if [[ "${HTTPS_PORT}" != "443" ]]; then
      TRUSTED_URL="https://${DOMAIN}:${HTTPS_PORT}"
    fi
    SITE_DOM="${DOMAIN}"
  fi

  cat > .env <<EOF
APP_BIND_HOST=${BIND_HOST}
APP_PORT=${APP_PORT}
HTTP_PORT=${HTTP_PORT}
HTTPS_PORT=${HTTPS_PORT}
PROMETHEUS_BIND_HOST=127.0.0.1
PROMETHEUS_PORT=${PROM_PORT}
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
  [[ -n "${CLI_APP_PORT}" ]] && upsert_env "APP_PORT" "${CLI_APP_PORT}"
  [[ -n "${CLI_HTTP_PORT}" ]] && upsert_env "HTTP_PORT" "${CLI_HTTP_PORT}"
  [[ -n "${CLI_HTTPS_PORT}" ]] && upsert_env "HTTPS_PORT" "${CLI_HTTPS_PORT}"
  [[ -n "${CLI_PROM_PORT}" ]] && upsert_env "PROMETHEUS_PORT" "${CLI_PROM_PORT}"
  if [[ -n "${DOMAIN}" ]]; then
    upsert_env "SITE_DOMAIN" "${DOMAIN}"
    upsert_env "APP_BIND_HOST" "127.0.0.1"
    upsert_env "SESSION_COOKIE_SECURE" "true"
    CUR_HTTPS_PORT="$(grep '^HTTPS_PORT=' .env | cut -d= -f2 || echo '443')"
    if [[ -n "${CUR_HTTPS_PORT}" && "${CUR_HTTPS_PORT}" != "443" ]]; then
      upsert_env "SESSION_COOKIE_TRUSTED_URL" "https://${DOMAIN}:${CUR_HTTPS_PORT}"
    else
      upsert_env "SESSION_COOKIE_TRUSTED_URL" "https://${DOMAIN}"
    fi
  fi
fi

# Read effective ports from .env for healthcheck & output
EFFECTIVE_APP_PORT="$(grep '^APP_PORT=' .env | tail -n1 | cut -d= -f2 || echo '3000')"
EFFECTIVE_APP_PORT="${EFFECTIVE_APP_PORT:-3000}"
EFFECTIVE_HTTPS_PORT="$(grep '^HTTPS_PORT=' .env | tail -n1 | cut -d= -f2 || echo '443')"
EFFECTIVE_HTTPS_PORT="${EFFECTIVE_HTTPS_PORT:-443}"
EFFECTIVE_PROM_PORT="$(grep '^PROMETHEUS_PORT=' .env | tail -n1 | cut -d= -f2 || echo '9090')"
EFFECTIVE_PROM_PORT="${EFFECTIVE_PROM_PORT:-9090}"

PROFILES=()
if [[ -n "${DOMAIN}" ]]; then
  PROFILES+=(--profile https)
fi
if [[ "${ENABLE_MONITORING}" == "true" ]]; then
  PROFILES+=(--profile monitoring)
fi

echo "==> [3/4] Building & starting Stander XAI (port ${EFFECTIVE_APP_PORT}) + PostgreSQL + Redis + ClickHouse..."
docker compose "${PROFILES[@]}" up -d --build

echo "==> [4/4] Waiting for Stander XAI healthcheck on port ${EFFECTIVE_APP_PORT}..."
for i in $(seq 1 40); do
  if curl -fsS "http://127.0.0.1:${EFFECTIVE_APP_PORT}/api/status" | grep -q '"success":true'; then
    echo ""
    echo "============================================================"
    echo " Stander XAI full stack is UP and HEALTHY!"
    docker compose "${PROFILES[@]}" ps
    echo "------------------------------------------------------------"
    if [[ -n "${DOMAIN}" ]]; then
      if [[ "${EFFECTIVE_HTTPS_PORT}" != "443" ]]; then
        echo " Console URL : https://${DOMAIN}:${EFFECTIVE_HTTPS_PORT}  (Complete /setup on first visit)"
      else
        echo " Console URL : https://${DOMAIN}  (Complete /setup on first visit)"
      fi
    else
      echo " Console URL : http://<SERVER-IP>:${EFFECTIVE_APP_PORT}  (Complete /setup on first visit)"
    fi
    if [[ "${ENABLE_MONITORING}" == "true" ]]; then
      echo " Prometheus  : http://127.0.0.1:${EFFECTIVE_PROM_PORT}"
    fi
    echo "============================================================"
    exit 0
  fi
  sleep 3
done

echo "WARNING: Service did not respond healthy within 120s. Check logs:"
docker compose logs --tail=60 stander-xai
exit 1
