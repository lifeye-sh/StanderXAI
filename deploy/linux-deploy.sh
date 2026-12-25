#!/usr/bin/env bash
# Stander XAI — Self-Healing One-Command Full-Stack Linux Deployment Script
# Components: Stander XAI + PostgreSQL 15 + Redis 7 + ClickHouse 24.8
# Optional:   --domain <host> (Caddy HTTPS) | --monitoring (Prometheus)
#
# Automatically detects and resolves:
#   - Missing Docker / stopped Docker daemon / sudo permissions
#   - Container / Compose project name conflicts (auto-isolates project prefix)
#   - Host & Docker port conflicts (auto-selects next free port, never kills foreign services)
#   - Port 80/443 occupied by existing Nginx/Apache (gracefully skips Caddy & prints reverse-proxy snippet)
#   - Missing directories, disk/memory warnings, firewall hints & failure diagnostics
set -euo pipefail

DOMAIN=""
ENABLE_MONITORING=false
CLI_PROJECT_NAME=""
CLI_APP_PORT=""
CLI_HTTP_PORT=""
CLI_HTTPS_PORT=""
CLI_PROM_PORT=""
SKIP_CADDY_DUE_TO_CONFLICT=false

# ── Colors (disabled when non-TTY) ────────────────────────────────────────
if [[ -t 1 ]]; then
  C_GREEN='\033[0;32m'; C_YELLOW='\033[1;33m'; C_RED='\033[0;31m'; C_CYAN='\033[0;36m'; C_RESET='\033[0m'
else
  C_GREEN=''; C_YELLOW=''; C_RED=''; C_CYAN=''; C_RESET=''
fi

info() { echo -e "${C_CYAN}==> $*${C_RESET}"; }
ok()   { echo -e "${C_GREEN}[OK] $*${C_RESET}"; }
warn() { echo -e "${C_YELLOW}[WARN] $*${C_RESET}"; }
err()  { echo -e "${C_RED}[ERROR] $*${C_RESET}" >&2; }

while [[ $# -gt 0 ]]; do
  case "$1" in
    -n|--name)
      CLI_PROJECT_NAME="${2:-}"
      shift 2
      ;;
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
  -n, --name <project>          Compose project / container name prefix (default: stander-xai)
  -p, --port <port>             External port for Stander XAI (default: 3000; auto-shifts if busy)
      --domain <host>           Enable Caddy automatic HTTPS for this domain
      --http-port <port>        External HTTP port for Caddy (default: 80)
      --https-port <port>       External HTTPS port for Caddy (default: 443)
      --monitoring              Enable Prometheus metrics scraper
      --prometheus-port <port>  Local port for Prometheus UI (default: 9090; auto-shifts if busy)
  -h, --help                    Show this help message

Examples:
  bash deploy/linux-deploy.sh
  bash deploy/linux-deploy.sh --port 8080 --name stander-prod
  bash deploy/linux-deploy.sh --domain api.yourdomain.com --monitoring
HELP
      exit 0
      ;;
    *)
      err "Unknown argument: $1"
      exit 1
      ;;
  esac
done

validate_port() {
  local name="$1"
  local val="$2"
  if [[ -n "${val}" ]] && ! [[ "${val}" =~ ^[0-9]+$ && "${val}" -ge 1 && "${val}" -le 65535 ]]; then
    err "Invalid ${name}: '${val}' (must be 1..65535)"
    exit 1
  fi
}

validate_project_name() {
  local val="$1"
  if [[ -n "${val}" ]] && ! [[ "${val}" =~ ^[a-z0-9][a-z0-9_-]{0,40}$ ]]; then
    err "Invalid --name '${val}': use lowercase letters, digits, '-' or '_'"
    exit 1
  fi
}

validate_port "--port" "${CLI_APP_PORT}"
validate_port "--http-port" "${CLI_HTTP_PORT}"
validate_port "--https-port" "${CLI_HTTPS_PORT}"
validate_port "--prometheus-port" "${CLI_PROM_PORT}"
validate_project_name "${CLI_PROJECT_NAME}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT_DIR}"

# ── Helper: sudo wrapper ──────────────────────────────────────────────────
SUDO=""
if [[ "$(id -u)" -ne 0 ]] && command -v sudo >/dev/null 2>&1; then
  SUDO="sudo"
fi

# ── Step 1: Environment, Tools & Docker Pre-flight ────────────────────────
info "[1/6] Checking Linux environment, Docker daemon & resources..."

# Ensure curl is available
if ! command -v curl >/dev/null 2>&1; then
  warn "curl not found; attempting to install..."
  if command -v apt-get >/dev/null 2>&1; then
    ${SUDO} apt-get update -qq && ${SUDO} apt-get install -y -qq curl ca-certificates
  elif command -v dnf >/dev/null 2>&1; then
    ${SUDO} dnf install -y -q curl ca-certificates
  elif command -v yum >/dev/null 2>&1; then
    ${SUDO} yum install -y -q curl ca-certificates
  fi
fi

# Install Docker if missing
if ! command -v docker >/dev/null 2>&1; then
  warn "Docker not found. Installing via official Docker script..."
  curl -fsSL https://get.docker.com | ${SUDO} sh
fi

# Determine whether docker requires sudo
DOCKER="docker"
if ! docker info >/dev/null 2>&1; then
  if [[ -n "${SUDO}" ]] && ${SUDO} docker info >/dev/null 2>&1; then
    DOCKER="${SUDO} docker"
  else
    warn "Docker daemon is not running; attempting to start it..."
    if command -v systemctl >/dev/null 2>&1; then
      ${SUDO} systemctl enable --now docker || true
    elif command -v service >/dev/null 2>&1; then
      ${SUDO} service docker start || true
    fi
    sleep 3
    if docker info >/dev/null 2>&1; then
      DOCKER="docker"
    elif [[ -n "${SUDO}" ]] && ${SUDO} docker info >/dev/null 2>&1; then
      DOCKER="${SUDO} docker"
    else
      err "Unable to connect to Docker daemon. Please check 'systemctl status docker'."
      exit 1
    fi
  fi
fi

# Verify Compose v2 plugin; install if missing on apt/dnf hosts
if ! ${DOCKER} compose version >/dev/null 2>&1; then
  warn "Docker Compose v2 plugin missing; attempting to install..."
  if command -v apt-get >/dev/null 2>&1; then
    ${SUDO} apt-get update -qq && ${SUDO} apt-get install -y -qq docker-compose-plugin || true
  elif command -v dnf >/dev/null 2>&1; then
    ${SUDO} dnf install -y -q docker-compose-plugin || true
  fi
  if ! ${DOCKER} compose version >/dev/null 2>&1; then
    err "Docker Compose v2 ('docker compose') is required. Please install docker-compose-plugin."
    exit 1
  fi
fi
ok "Docker ready (${DOCKER} compose $(${DOCKER} compose version --short 2>/dev/null || echo 'v2'))"

# Disk & memory sanity checks (warnings only, never hard-block unless critically low)
AVAIL_KB="$(df -Pk "${ROOT_DIR}" | awk 'NR==2 {print $4}')"
AVAIL_GB="$(( AVAIL_KB / 1024 / 1024 ))"
if [[ "${AVAIL_GB}" -lt 5 ]]; then
  warn "Low free disk space (${AVAIL_GB} GB available). Building images + databases recommends >= 10 GB."
fi
if [[ -r /proc/meminfo ]]; then
  MEM_MB="$(awk '/MemTotal:/ {printf "%d", $2/1024}' /proc/meminfo)"
  if [[ "${MEM_MB}" -lt 3000 ]]; then
    warn "Detected ${MEM_MB} MB RAM. Stander XAI + PG + Redis + ClickHouse runs best with >= 4 GB RAM (add swap if builds get OOM-killed)."
  fi
fi

# Ensure persistent host dirs exist
mkdir -p "${ROOT_DIR}/data" "${ROOT_DIR}/logs"

# ── Helpers for .env, project names & port probing ────────────────────────
gen_secret() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 24
  else
    head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n'
  fi
}

read_env() {
  local key="$1"
  local fallback="${2:-}"
  if [[ -f .env ]] && grep -q "^${key}=" .env; then
    local val
    val="$(grep "^${key}=" .env | tail -n1 | cut -d= -f2-)"
    echo "${val:-${fallback}}"
  else
    echo "${fallback}"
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

# Returns 0 if a container name exists AND does NOT belong to this exact ROOT_DIR
has_foreign_container() {
  local cname="$1"
  if ! ${DOCKER} ps -a --format '{{.Names}}' | grep -Fxq "${cname}"; then
    return 1
  fi
  local owner_dir
  owner_dir="$(${DOCKER} inspect -f '{{index .Config.Labels "com.docker.compose.project.working_dir"}}' "${cname}" 2>/dev/null || true)"
  if [[ "${owner_dir}" == "${ROOT_DIR}" ]]; then
    return 1 # Owned by this directory — safe for compose to upgrade in place
  fi
  return 0
}

project_has_name_conflict() {
  local proj="$1"
  local suffixes=("app" "postgres" "redis" "clickhouse" "caddy" "prometheus")
  for s in "${suffixes[@]}"; do
    if has_foreign_container "${proj}-${s}"; then
      return 0
    fi
  done
  return 1
}

resolve_project_name() {
  local base="$1"
  if ! project_has_name_conflict "${base}"; then
    echo "${base}"
    return 0
  fi
  warn "Container name conflict detected for project prefix '${base}' (occupied by another deployment)."
  local idx=2
  while [[ "${idx}" -le 99 ]]; do
    local candidate="${base}-${idx}"
    if ! project_has_name_conflict "${candidate}"; then
      warn "Auto-switching Compose project prefix to '${candidate}' to avoid conflict."
      echo "${candidate}"
      return 0
    fi
    idx=$((idx + 1))
  done
  err "Could not find a free container name prefix after 99 attempts."
  exit 1
}

# Collect host ports currently published by THIS directory's own containers
OWN_PUBLISHED_PORTS=""
refresh_own_ports() {
  OWN_PUBLISHED_PORTS="$(
    ${DOCKER} ps --filter "label=com.docker.compose.project.working_dir=${ROOT_DIR}" --format '{{.Ports}}' 2>/dev/null \
      | grep -Eo ':[0-9]+->' | tr -d ':->' | sort -u || true
  )"
}

is_own_port() {
  local port="$1"
  [[ -n "${OWN_PUBLISHED_PORTS}" ]] && echo "${OWN_PUBLISHED_PORTS}" | grep -Fxq "${port}"
}

is_port_busy_foreign() {
  local port="$1"
  if is_own_port "${port}"; then
    return 1 # Already held by our own running container — keep it!
  fi
  # Check host TCP/UDP listeners
  if command -v ss >/dev/null 2>&1; then
    if ss -H -tuln 2>/dev/null | awk '{print $5}' | grep -Eq "(:|\])${port}$"; then
      return 0
    fi
  elif command -v netstat >/dev/null 2>&1; then
    if netstat -tuln 2>/dev/null | awk '{print $4}' | grep -Eq "(:|\.)${port}$"; then
      return 0
    fi
  else
    # Pure bash TCP connect fallback
    if (echo >/dev/tcp/127.0.0.1/"${port}") >/dev/null 2>&1; then
      return 0
    fi
  fi
  # Also check Docker published port mappings across all running containers
  if ${DOCKER} ps --format '{{.Ports}}' 2>/dev/null | grep -Eq ":${port}->"; then
    return 0
  fi
  return 1
}

find_free_port() {
  local start_port="$1"
  local avoid_csv="${2:-}"
  local port="${start_port}"
  local attempts=0
  while [[ "${attempts}" -lt 200 ]]; do
    local excluded=false
    if [[ -n "${avoid_csv}" ]] && echo ",${avoid_csv}," | grep -Fq ",${port},"; then
      excluded=true
    fi
    if [[ "${excluded}" == "false" ]] && ! is_port_busy_foreign "${port}"; then
      echo "${port}"
      return 0
    fi
    port=$((port + 1))
    if [[ "${port}" -gt 65535 ]]; then
      port=10000
    fi
    attempts=$((attempts + 1))
  done
  err "Could not find an available port starting from ${start_port}."
  exit 1
}

# ── Step 2: Resolve Container Name & Project Prefix Conflicts ─────────────
info "[2/6] Checking for container & project name conflicts..."
refresh_own_ports

DESIRED_PROJECT="${CLI_PROJECT_NAME:-$(read_env COMPOSE_PROJECT_NAME stander-xai)}"
RESOLVED_PROJECT="$(resolve_project_name "${DESIRED_PROJECT}")"
ok "Using Compose project prefix: ${RESOLVED_PROJECT}"

# ── Step 3: Resolve Port Conflicts Automatically ──────────────────────────
info "[3/6] Checking for host & Docker port conflicts..."

DESIRED_HTTP_PORT="${CLI_HTTP_PORT:-$(read_env HTTP_PORT 80)}"
DESIRED_HTTPS_PORT="${CLI_HTTPS_PORT:-$(read_env HTTPS_PORT 443)}"
RESOLVED_HTTP_PORT="${DESIRED_HTTP_PORT}"
RESOLVED_HTTPS_PORT="${DESIRED_HTTPS_PORT}"
CADDYFILE_REL="./deploy/Caddyfile"
RESERVED_PORTS=""

if [[ -n "${DOMAIN}" ]]; then
  if [[ "${DESIRED_HTTP_PORT}" == "80" && "${DESIRED_HTTPS_PORT}" == "443" ]]; then
    # Standard 80/443: skip built-in Caddy only if an external Nginx/Apache already holds 80 or 443
    if is_port_busy_foreign "80" || is_port_busy_foreign "443"; then
      warn "Standard port 80 or 443 is occupied by an existing host reverse proxy (e.g. Nginx/Apache)."
      warn "Skipping built-in Caddy; Stander XAI will bind on 127.0.0.1 for your existing reverse proxy."
      SKIP_CADDY_DUE_TO_CONFLICT=true
    else
      ok "Standard HTTPS ports 80/443 are available for Caddy (auto Let's Encrypt SSL)"
      RESERVED_PORTS="80,443"
    fi
  else
    # Custom non-80/443 Caddy ports: auto-shift if busy and use custom-ports Caddyfile (no broken ACME redirect to 443)
    CADDYFILE_REL="./deploy/Caddyfile.custom-ports"
    RESOLVED_HTTP_PORT="$(find_free_port "${DESIRED_HTTP_PORT}" "")"
    if [[ "${RESOLVED_HTTP_PORT}" != "${DESIRED_HTTP_PORT}" ]]; then
      warn "HTTP port ${DESIRED_HTTP_PORT} is already in use -> auto-switched Caddy HTTP port to ${RESOLVED_HTTP_PORT}"
    fi
    RESOLVED_HTTPS_PORT="$(find_free_port "${DESIRED_HTTPS_PORT}" "${RESOLVED_HTTP_PORT}")"
    if [[ "${RESOLVED_HTTPS_PORT}" != "${DESIRED_HTTPS_PORT}" ]]; then
      warn "HTTPS port ${DESIRED_HTTPS_PORT} is already in use -> auto-switched Caddy HTTPS port to ${RESOLVED_HTTPS_PORT}"
    fi
    ok "Caddy custom ports ready: HTTP=${RESOLVED_HTTP_PORT}, HTTPS=${RESOLVED_HTTPS_PORT}"
    warn "Note: Non-80/443 ports cannot use Let's Encrypt HTTP-01 directly; Caddy will serve HTTP on :${RESOLVED_HTTP_PORT} and internal-TLS HTTPS on :${RESOLVED_HTTPS_PORT}."
    RESERVED_PORTS="${RESOLVED_HTTP_PORT},${RESOLVED_HTTPS_PORT}"
  fi
fi

# Resolve internal/direct Stander XAI app port (always distinct from Caddy HTTP/HTTPS ports)
DESIRED_APP_PORT="${CLI_APP_PORT:-$(read_env APP_PORT 3000)}"
if [[ -n "${DOMAIN}" && "${SKIP_CADDY_DUE_TO_CONFLICT}" == "false" ]]; then
  if [[ -z "${CLI_APP_PORT}" ]] && echo ",${RESERVED_PORTS}," | grep -Fq ",${DESIRED_APP_PORT},"; then
    DESIRED_APP_PORT="3000"
  fi
fi
RESOLVED_APP_PORT="$(find_free_port "${DESIRED_APP_PORT}" "${RESERVED_PORTS}")"
if [[ "${RESOLVED_APP_PORT}" != "${DESIRED_APP_PORT}" ]]; then
  warn "Port ${DESIRED_APP_PORT} is busy or reserved for Caddy -> auto-switched Stander XAI backend port to ${RESOLVED_APP_PORT}"
else
  ok "Stander XAI backend port ${RESOLVED_APP_PORT} is available"
fi
RESERVED_PORTS="${RESERVED_PORTS:+${RESERVED_PORTS},}${RESOLVED_APP_PORT}"

DESIRED_PROM_PORT="${CLI_PROM_PORT:-$(read_env PROMETHEUS_PORT 9090)}"
RESOLVED_PROM_PORT="${DESIRED_PROM_PORT}"
if [[ "${ENABLE_MONITORING}" == "true" ]]; then
  RESOLVED_PROM_PORT="$(find_free_port "${DESIRED_PROM_PORT}" "${RESERVED_PORTS}")"
  if [[ "${RESOLVED_PROM_PORT}" != "${DESIRED_PROM_PORT}" ]]; then
    warn "Port ${DESIRED_PROM_PORT} is already in use -> auto-switched Prometheus port to ${RESOLVED_PROM_PORT}"
  else
    ok "Prometheus port ${RESOLVED_PROM_PORT} is available"
  fi
fi

# ── Step 4: Prepare / Update .env Safely ──────────────────────────────────
info "[4/6] Writing .env configuration..."
USE_SECURE_COOKIE="false"
TRUSTED_URL=""
if [[ -n "${DOMAIN}" ]]; then
  if [[ "${RESOLVED_HTTP_PORT}" == "80" && "${RESOLVED_HTTPS_PORT}" == "443" ]]; then
    USE_SECURE_COOKIE="true"
    TRUSTED_URL="https://${DOMAIN}"
  else
    # Custom HTTP port access requires Secure cookie=false so http://domain:port login works
    USE_SECURE_COOKIE="false"
    TRUSTED_URL=""
  fi
fi

if [[ ! -f .env ]]; then
  PG_PASS="$(gen_secret)"
  REDIS_PASS="$(gen_secret)"
  CH_PASS="$(gen_secret)"
  SESS_SECRET="$(gen_secret)"
  CH_KEY_SECRET="$(gen_secret)"

  BIND_HOST="0.0.0.0"
  SITE_DOM=":80"
  if [[ -n "${DOMAIN}" ]]; then
    BIND_HOST="127.0.0.1"
    SITE_DOM="${DOMAIN}"
  fi

  cat > .env <<EOF
COMPOSE_PROJECT_NAME=${RESOLVED_PROJECT}
APP_IMAGE=${RESOLVED_PROJECT}:latest
APP_BIND_HOST=${BIND_HOST}
APP_PORT=${RESOLVED_APP_PORT}
HTTP_PORT=${RESOLVED_HTTP_PORT}
HTTPS_PORT=${RESOLVED_HTTPS_PORT}
CADDYFILE_PATH=${CADDYFILE_REL}
PROMETHEUS_BIND_HOST=127.0.0.1
PROMETHEUS_PORT=${RESOLVED_PROM_PORT}
TZ=UTC
NODE_NAME=${RESOLVED_PROJECT}-node-1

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
SESSION_COOKIE_SECURE=${USE_SECURE_COOKIE}
SESSION_COOKIE_TRUSTED_URL=${TRUSTED_URL}
TRUSTED_PROXIES=
EOF
  chmod 600 .env
  ok "Created .env with auto-generated strong secrets (chmod 600)."
  warn "IMPORTANT: Back up CHANNEL_KEY_SECRET in .env safely!"
else
  ok "Existing .env preserved; syncing resolved project name & ports."
  upsert_env "COMPOSE_PROJECT_NAME" "${RESOLVED_PROJECT}"
  upsert_env "APP_IMAGE" "${RESOLVED_PROJECT}:latest"
  upsert_env "APP_PORT" "${RESOLVED_APP_PORT}"
  upsert_env "HTTP_PORT" "${RESOLVED_HTTP_PORT}"
  upsert_env "HTTPS_PORT" "${RESOLVED_HTTPS_PORT}"
  upsert_env "CADDYFILE_PATH" "${CADDYFILE_REL}"
  upsert_env "PROMETHEUS_PORT" "${RESOLVED_PROM_PORT}"
  if [[ -n "${DOMAIN}" ]]; then
    upsert_env "SITE_DOMAIN" "${DOMAIN}"
    upsert_env "APP_BIND_HOST" "127.0.0.1"
    upsert_env "SESSION_COOKIE_SECURE" "${USE_SECURE_COOKIE}"
    upsert_env "SESSION_COOKIE_TRUSTED_URL" "${TRUSTED_URL}"
  else
    upsert_env "APP_BIND_HOST" "0.0.0.0"
    upsert_env "SESSION_COOKIE_SECURE" "false"
    upsert_env "SESSION_COOKIE_TRUSTED_URL" ""
  fi
fi

# ── Step 5: Build & Start Full Stack ──────────────────────────────────────
PROFILES=()
if [[ -n "${DOMAIN}" && "${SKIP_CADDY_DUE_TO_CONFLICT}" == "false" ]]; then
  PROFILES+=(--profile https)
fi
if [[ "${ENABLE_MONITORING}" == "true" ]]; then
  PROFILES+=(--profile monitoring)
fi

info "[5/6] Building & starting ${RESOLVED_PROJECT} (App:${RESOLVED_APP_PORT} + PostgreSQL + Redis + ClickHouse)..."
if ! ${DOCKER} compose ${PROFILES[@]+"${PROFILES[@]}"} up -d --build --remove-orphans; then
  err "docker compose up failed. Dumping service status & recent logs:"
  ${DOCKER} compose ${PROFILES[@]+"${PROFILES[@]}"} ps || true
  ${DOCKER} compose ${PROFILES[@]+"${PROFILES[@]}"} logs --tail=40 || true
  exit 1
fi

# ── Step 6: Health Verification & Post-Deploy Guidance ────────────────────
info "[6/6] Waiting for Stander XAI healthcheck on http://127.0.0.1:${RESOLVED_APP_PORT}/api/status ..."
HEALTHY=false
for i in $(seq 1 45); do
  if curl -fsS "http://127.0.0.1:${RESOLVED_APP_PORT}/api/status" | grep -q '"success":true'; then
    HEALTHY=true
    break
  fi
  sleep 3
done

if [[ "${HEALTHY}" != "true" ]]; then
  err "Stander XAI did not become healthy within 135s. Diagnostic snapshot:"
  ${DOCKER} compose ${PROFILES[@]+"${PROFILES[@]}"} ps || true
  ${DOCKER} compose ${PROFILES[@]+"${PROFILES[@]}"} logs --tail=60 stander-xai || true
  exit 1
fi

echo ""
echo "============================================================"
ok "Stander XAI full stack is UP and HEALTHY!"
${DOCKER} compose ${PROFILES[@]+"${PROFILES[@]}"} ps
echo "------------------------------------------------------------"
echo " Project Name : ${RESOLVED_PROJECT}"
if [[ -n "${DOMAIN}" ]]; then
  if [[ "${SKIP_CADDY_DUE_TO_CONFLICT}" == "true" ]]; then
    echo " Local App    : http://127.0.0.1:${RESOLVED_APP_PORT}"
    echo " Public URL   : https://${DOMAIN} (point your existing reverse proxy to 127.0.0.1:${RESOLVED_APP_PORT})"
  elif [[ "${RESOLVED_HTTP_PORT}" != "80" || "${RESOLVED_HTTPS_PORT}" != "443" ]]; then
    echo " HTTP URL     : http://${DOMAIN}:${RESOLVED_HTTP_PORT}"
    echo " HTTPS URL    : https://${DOMAIN}:${RESOLVED_HTTPS_PORT} (internal self-signed TLS)"
    echo " Backend Port : 127.0.0.1:${RESOLVED_APP_PORT}"
  else
    echo " Console URL  : https://${DOMAIN}"
  fi
else
  echo " Console URL  : http://<SERVER-IP>:${RESOLVED_APP_PORT}"
fi
if [[ "${ENABLE_MONITORING}" == "true" ]]; then
  echo " Prometheus   : http://127.0.0.1:${RESOLVED_PROM_PORT}"
fi
echo " Setup Wizard : Visit the URL above to complete /setup"
echo "============================================================"

# Helpful firewall hint if ufw or firewalld is active
if command -v ufw >/dev/null 2>&1 && ${SUDO} ufw status 2>/dev/null | grep -q "Status: active"; then
  if [[ -n "${DOMAIN}" && "${SKIP_CADDY_DUE_TO_CONFLICT}" == "false" ]]; then
    warn "UFW firewall is active. Ensure ports are open: sudo ufw allow ${RESOLVED_HTTP_PORT}/tcp && sudo ufw allow ${RESOLVED_HTTPS_PORT}/tcp"
  elif [[ -z "${DOMAIN}" ]]; then
    warn "UFW firewall is active. Ensure port is open: sudo ufw allow ${RESOLVED_APP_PORT}/tcp"
  fi
elif command -v firewall-cmd >/dev/null 2>&1 && ${SUDO} firewall-cmd --state >/dev/null 2>&1; then
  if [[ -z "${DOMAIN}" ]]; then
    warn "firewalld is active. Ensure port is open: sudo firewall-cmd --permanent --add-port=${RESOLVED_APP_PORT}/tcp && sudo firewall-cmd --reload"
  fi
fi

if [[ "${SKIP_CADDY_DUE_TO_CONFLICT}" == "true" ]]; then
  echo ""
  echo "Suggested Nginx location block for your existing reverse proxy:"
  cat <<NGINX
  location / {
      proxy_pass http://127.0.0.1:${RESOLVED_APP_PORT};
      proxy_http_version 1.1;
      proxy_set_header Host \$host;
      proxy_set_header X-Real-IP \$remote_addr;
      proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
      proxy_set_header X-Forwarded-Proto \$scheme;
      proxy_set_header Upgrade \$http_upgrade;
      proxy_set_header Connection "upgrade";
      proxy_buffering off;
      proxy_read_timeout 300s;
  }
NGINX
fi
