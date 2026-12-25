<div align="center">

<img src="./web/public/stander-mark.png" alt="Stander XAI Logo" width="84" />

# Stander XAI

**Global Commercial Multi-LLM API Gateway & Enterprise AI Infrastructure**

<p align="center">
  <strong>English</strong> |
  <a href="./README.zh_CN.md">简体中文</a>
</p>

<p align="center">
  <a href="./LICENSE">
    <img src="https://img.shields.io/badge/license-AGPL--3.0-183899?style=flat-square" alt="License: AGPL-3.0" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.25%2B-0EA5E9?style=flat-square" alt="Go" />
  <img src="https://img.shields.io/badge/React-19%20%2B%20Tailwind%204-F59E0B?style=flat-square" alt="React 19" />
  <img src="https://img.shields.io/badge/Storage-PostgreSQL%20%7C%20MySQL%20%7C%20ClickHouse-059669?style=flat-square" alt="Storage" />
</p>

<p align="center">
  <a href="#overview">Overview</a> •
  <a href="#commercial-capabilities">Commercial Capabilities</a> •
  <a href="#protocols-and-endpoints">Protocols</a> •
  <a href="#enterprise-mode-b-workflow">Enterprise Teams</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#configuration">Configuration</a> •
  <a href="#license-and-attribution">License</a>
</p>

</div>

---

<a id="overview"></a>

## Overview

**Stander XAI** is an overseas-ready commercial multi-LLM API gateway built on top of [QuantumNous/new-api](https://github.com/QuantumNous/new-api). It connects upstream LLM providers (OpenAI, Anthropic, Google Gemini / Vertex AI, Azure OpenAI, AWS Bedrock, DeepSeek, Qwen, and compatible models) to individual developers and enterprise teams through a unified API, backed by dual-ledger financial accounting, encrypted upstream key storage, real-time SLA telemetry, and an **Obsidian Cobalt Split** web console.

> [!IMPORTANT]
> - Stander XAI is designed for lawful, authorized multi-model API routing, organization authentication, usage analytics, and commercial cost accounting.
> - Operators must lawfully obtain upstream API credentials and comply with upstream terms of service as well as local regulatory, tax, privacy, and content-safety obligations.

---

<a id="commercial-capabilities"></a>

## Commercial Capabilities

### 1. Downstream (Individual & Enterprise Customers)
- **Enterprise Teams (Mode B — Admin + Seats)**: Lightweight team management at `/team-seats` where an Enterprise Admin subscribes by seat count (`seat_quantity`), shares a pooled team quota (`seat_quantity × plan_quota`), optionally enforces per-seat cycle spending caps, and scales seats live via Stripe proration. Enterprise Seats (`account_type = 2`) are automatically gated from billing, wallet, and team admin views.
- **Google OAuth & Multi-Factor Auth**: Built-in Google OAuth login alongside email/password, passkeys, and TOTP 2FA.
- **Per-Key RPM / TPM Rate Limiting**: Configure independent Requests-Per-Minute (`rpm_limit`) and Tokens-Per-Minute (`tpm_limit`) limits on every API key.
- **Stripe Customer Portal & Auto-Recharge**: Self-service Stripe Billing Portal for card management, VAT/EIN tax IDs, and PDF invoices, plus configurable **Off-Session Auto-Recharge** when balance drops below a threshold.
- **Stripe Dispute & Refund Guard**: Webhook lifecycle synchronization automatically handles refunds and freezes accounts on Stripe chargeback disputes.

### 2. Upstream (Provider & Channel Management)
- **AES-256-GCM Encrypted Channel Vault (`enc:v1:`)**: Upstream API keys are encrypted at rest using AES-256-GCM when `CHANNEL_KEY_SECRET` (or `CRYPTO_SECRET`) is configured, with automatic backward-compatible read fallback.
- **Independent Procurement Cost Accounting (`cost_ratio`)**: Decouples actual supplier procurement cost (`upstream_cost_quota`, `used_cost_quota`) from downstream retail pricing for accurate gross margin calculation.
- **Hourly Channel SLA Telemetry & Prometheus**: Tracks per-channel success rates, error/429/5xx counts, TTFT, and token throughput in `channel_sla_metrics`, plus Prometheus scraping at `GET /api/metrics`.

### 3. Platform Operations & UI
- **Dual-Ledger Financial Accounting**: Strictly separates `paid_quota` vs. `bonus_quota` (bonus consumed first, paid refunded first) to distinguish recognized paid revenue from deferred liability.
- **ClickHouse High-Volume Logs**: `LOG_SQL_DSN` supports dedicated ClickHouse log storage with zero cross-database `JOIN`s across all log and revenue queries.
- **Admin Revenue & Margin Dashboard (`/revenue`)**: Visualizes recognized paid revenue, deferred liability, upstream COGS, net gross margin, per-channel profitability & SLA, and one-click **Financial CSV Export**.
- **Obsidian Cobalt Split UI**: Redesigned flagship landing page, split royal-navy login cockpit, royal-navy command sidebar with signal-amber active indicators, full Light Dual-Tone & Obsidian Dark modes, and 7-language i18n (`en`, `zh`, `zh-TW`, `fr`, `ru`, `ja`, `vi`).

---

<a id="protocols-and-endpoints"></a>

## Protocols & Endpoints

| Protocol / Capability | Endpoints |
| --- | --- |
| OpenAI Chat / Responses | `POST /v1/chat/completions`, `POST /v1/responses` |
| Anthropic Messages | `POST /v1/messages` |
| Google Gemini | `POST /v1beta/models/{model}:generateContent`, `:streamGenerateContent` |
| Realtime / Responses WebSocket | `GET /v1/realtime`, `GET /v1/responses` |
| Images, Audio & Embeddings | `/v1/images/*`, `/v1/audio/*`, `/v1/embeddings`, `/v1/rerank` |
| Enterprise Team Seats API | `GET/POST/PUT/DELETE /api/enterprise/seats`, `POST /api/enterprise/subscription/scale` |
| Overseas Billing & Portal | `POST /api/topup/stripe/portal`, `GET/PUT /api/user/auto_recharge` |
| Admin Revenue & Telemetry | `GET /api/admin/revenue/dashboard`, `/api/admin/revenue/export`, `/api/admin/channels/sla`, `GET /api/metrics` |

---

<a id="enterprise-mode-b-workflow"></a>

## Enterprise Team (Mode B) Workflow

1. **Admin creates a per-seat plan** in **Admin → Subscriptions** (`/subscriptions`): enable **Per-Seat Enterprise Plan**, bind the Stripe recurring Price ID, and set minimum/maximum seats and per-seat quota.
2. **Enterprise Admin subscribes** via **Wallet** (`/wallet`) by selecting the desired seat count and completing Stripe Checkout.
3. **Manage team seats** in **Personal → Team Seats** (`/team-seats`):
   - Create seat accounts (with optional per-seat cycle spending caps).
   - Enable/freeze or remove seats at any time.
   - Scale purchased seat capacity up/down directly with Stripe proration.
4. **Enterprise Seats sign in** and generate API keys under the shared team quota pool (billing, wallet, and team management routes remain hidden).

---

<a id="quick-start"></a>

## Quick Start

### Docker Compose (Recommended: Stander XAI + PostgreSQL + Redis)

```bash
git clone https://github.com/lifeye-sh/StanderXAI.git
cd StanderXAI
```

Review `docker-compose.yml` to set strong passwords, a persistent `SESSION_SECRET`, and `CHANNEL_KEY_SECRET`, then start:

```bash
docker compose up -d
docker compose logs -f new-api
```

Open `http://localhost:3000` and complete the initial `/setup` wizard to create the root administrator account.

### Local Development

Backend uses **Go** + **Gin** (embedding `web/dist`). Frontend uses **React 19**, **TypeScript**, **Rsbuild**, **TanStack Router/Query**, and **Tailwind CSS 4** via **Bun**.

```bash
# 1. Build frontend bundle
cd web
bun install --frozen-lockfile
bun run build

# 2. Run Go server from repository root
cd ..
go run .
```

For hot-reload frontend development against a running backend on `:3000`:

```bash
cd web
bun run dev -- --port 5173
```

---

<a id="configuration"></a>

## Key Environment Variables

| Variable | Description |
| --- | --- |
| `SQL_DSN` | Primary database DSN (PostgreSQL, MySQL, or SQLite if unset) |
| `LOG_SQL_DSN` | Dedicated log database DSN (supports ClickHouse for high-volume logs) |
| `REDIS_CONN_STRING` | Redis connection string for shared rate limits and caching |
| `SESSION_SECRET` | Persistent signing secret shared across all gateway nodes |
| `CHANNEL_KEY_SECRET` | AES-256-GCM encryption key for upstream channel API keys (`enc:v1:`) |
| `PROMETHEUS_METRICS_ENABLED` | Set to `true` to expose Prometheus metrics at `GET /api/metrics` |
| `SESSION_COOKIE_SECURE` | Set to `true` when serving over HTTPS |
| `SESSION_COOKIE_TRUSTED_URL` | Comma-separated exact HTTPS origins required when `SESSION_COOKIE_SECURE=true` |

Additional payment and auth settings (Stripe keys, Webhook secret, Customer Portal, Google OAuth Client ID/Secret) can be configured directly inside **System Settings**.

---

## Project Structure

| Path | Responsibility |
| --- | --- |
| `router/`, `middleware/`, `controller/` | HTTP routing, RPM/TPM limits, enterprise seats, Stripe billing, revenue & SLA APIs |
| `relay/`, `relaykit/` | Multi-protocol upstream adapters & OpenAI/Anthropic/Gemini translation |
| `service/`, `model/` | Dual-ledger accounting, upstream COGS, auto-recharge, SLA aggregation & 3-DB migrations |
| `oauth/`, `pkg/prommetrics/` | Google OAuth provider & Prometheus metrics exporter |
| `web/` | React 19 + Tailwind CSS 4 Scheme C console, landing page & split auth UI |

---

<a id="license-and-attribution"></a>

## License & Attribution

This project is licensed under the [GNU Affero General Public License v3.0 (AGPLv3)](./LICENSE).

**Stander XAI** is a modified derivative of [QuantumNous/new-api](https://github.com/QuantumNous/new-api) (originally derived from [One API](https://github.com/songquanpeng/one-api), MIT License).

Additional terms under AGPLv3 Section 7 apply. Modified versions must preserve the author attribution notice `Frontend design and development by New API contributors.` in the appropriate legal notices and in any prominent about, legal, footer, or attribution location presented by the user interface, as well as a visible link to the original project: <https://github.com/QuantumNous/new-api>.

See [NOTICE](./NOTICE) and [THIRD-PARTY-LICENSES.md](./THIRD-PARTY-LICENSES.md) for full dependency and attribution notices.
