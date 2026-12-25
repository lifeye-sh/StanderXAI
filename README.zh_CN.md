<div align="center">

<img src="./web/public/stander-mark.png" alt="Stander XAI Logo" width="84" />

# Stander XAI

**面向全球业务的商业级多模型大模型网关与企业 AI 基础设施平台**

<p align="center">
  <a href="./README.md">English</a> |
  <strong>简体中文</strong>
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
  <a href="#项目简介">项目简介</a> •
  <a href="#核心商业化能力">核心能力</a> •
  <a href="#协议与接口">协议与接口</a> •
  <a href="#企业团队模式-b使用流程">企业团队</a> •
  <a href="#快速部署">快速部署</a> •
  <a href="#关键环境变量">环境变量</a> •
  <a href="#开源协议与声明">开源协议</a>
</p>

</div>

---

<a id="项目简介"></a>

## 项目简介

**Stander XAI** 是基于 [QuantumNous/new-api](https://github.com/QuantumNous/new-api) 深度定制的海外商业化多模型 API 网关平台。上游统一接入 OpenAI、Anthropic、Google Gemini / Vertex AI、Azure OpenAI、AWS Bedrock、DeepSeek、Qwen 等主流大模型供应商；下游面向海外个人开发者与企业团队提供统一接口、双账本计费、Stripe 商业发票与自动续费、企业按坐席订阅、上游加密密钥库、实时 SLA 监控以及全新重构的 **曜石蓝双极指挥舱（Scheme C）** 控制台界面。

> [!IMPORTANT]
> - 本项目仅用于合法合规的 AI API 网关路由、企业组织鉴权、多模型调度、用量分析与成本核算场景。
> - 运营方需合法获取上游模型密钥与授权，并严格遵守上游服务条款及所在司法管辖区的税务、隐私与内容合规要求。

---

<a id="核心商业化能力"></a>

## 核心商业化能力

### 1. 下游客户能力（个人用户 + 企业团队）
- **企业团队（Mode B · 管理员 + 坐席极简模式）**：企业管理员在 `/team-seats` 按坐席数订阅套餐（`seat_quantity`），团队成员共享额度池，支持为单个坐席设定周期消耗上限、随时冻结/移除坐席，以及通过 Stripe 按比例实时增减席位；企业坐席账号（`account_type = 2`）自动屏蔽钱包、团队管理与账单入口。
- **Google OAuth 与多重认证**：原生支持海外常用的 Google OAuth 一键登录，以及邮箱密码、Passkey 和 TOTP 双重认证。
- **API 密钥级 RPM / TPM 并发限流**：支持为每把 API 密钥单独设置每分钟请求数（`rpm_limit`）与每分钟 Token 限额（`tpm_limit`）。
- **Stripe 客户门户与自动续费**：内置 Stripe Customer Portal（自助绑卡、填写 VAT/EIN 税号、下载合规 PDF 发票）以及 **Off-Session 低余额自动续费**，保障线上业务不中断。
- **Stripe 退款与拒付风控**：Webhook 实时联动处理退款并按实付账本回退，遇到 Chargeback 拒付争议时自动冻结风险账号。

### 2. 上游供应商管理与监控
- **AES-256-GCM 静态加密密钥库（`enc:v1:`）**：配置 `CHANNEL_KEY_SECRET`（或 `CRYPTO_SECRET`）后，上游渠道 API Key 自动加密落库并兼容旧明文平滑升级。
- **独立采购成本核算（`cost_ratio`）**：将上游真实采购成本（`upstream_cost_quota` / `used_cost_quota`）与下游零售售价解耦，精确核算平台真实毛利。
- **分渠道小时级 SLA 与 Prometheus 暴露**：持续聚合每个渠道的成功率、429/5xx 错误数、首字延迟（TTFT）与吞吐速度（`channel_sla_metrics`），并支持通过 `GET /api/metrics` 对接 Prometheus / Grafana。

### 3. 平台运营、财务与视觉体系
- **双账本权责发生制计费**：严格分离充值实付额度（`paid_quota`）与赠送体验额度（`bonus_quota`），采用「赠送优先消费、实付优先退款」机制，精确区分已确认营收与递延负债。
- **ClickHouse 海量日志兼容**：支持通过 `LOG_SQL_DSN` 独立挂载 ClickHouse 存储海量调用日志，所有日志与财务聚合查询零跨库 `JOIN`。
- **管理员营收与毛利看板（`/revenue`）**：一站式查看已确认充值营收、递延负债、上游采购成本（COGS）、净毛利率、分渠道 SLA/毛利矩阵，并支持一键导出财务对账 CSV。
- **方案 C（曜石蓝双极指挥舱）全站视觉**：重构官网首页、左右分栏登录页、皇家蓝渐变导航侧栏与琥珀金激活光条，完整适配双极浅色与全暗黑模式，内置 7 国语言。

---

<a id="协议与接口"></a>

## 协议与接口

| 类别 | 核心路由 |
| --- | --- |
| OpenAI Chat / Responses | `POST /v1/chat/completions`, `POST /v1/responses` |
| Anthropic Messages | `POST /v1/messages` |
| Google Gemini | `POST /v1beta/models/{model}:generateContent`, `:streamGenerateContent` |
| Realtime / Responses WebSocket | `GET /v1/realtime`, `GET /v1/responses` |
| 图像 / 语音 / 向量 | `/v1/images/*`, `/v1/audio/*`, `/v1/embeddings`, `/v1/rerank` |
| 企业坐席管理 API | `GET/POST/PUT/DELETE /api/enterprise/seats`, `POST /api/enterprise/subscription/scale` |
| 海外账单与自动续费 API | `POST /api/topup/stripe/portal`, `GET/PUT /api/user/auto_recharge` |
| 平台营收与可观测性 API | `GET /api/admin/revenue/dashboard`, `/api/admin/revenue/export`, `/api/admin/channels/sla`, `GET /api/metrics` |

---

<a id="企业团队模式-b使用流程"></a>

## 企业团队（Mode B）开通流程

1. **平台管理员配置企业套餐**：进入 **管理员 → 订阅**（`/subscriptions`），新建套餐并勾选「企业按坐席订阅（Mode B）」，填写 Stripe 周期计费 Price ID、最小/最大席位数与单席额度。
2. **企业管理员购买订阅**：登录企业主账号，进入 **个人 → 钱包**（`/wallet`），选择目标席位数并完成 Stripe 支付。
3. **分配与管理团队坐席**：进入 **个人 → 团队坐席**（`/team-seats`）：
   - 创建团队成员坐席账号（可选配置单席周期消费上限）；
   - 一键启停或移除坐席；
   - 在线调整购买席位数，实时触发 Stripe 差价折算并同步扩容团队共享额度池。
4. **坐席成员使用**：成员登录各自坐席账号，在共享池内生成 API Key 调用大模型（钱包、团队与管理菜单自动隐藏）。

---

<a id="快速部署"></a>

## 快速部署

### Docker Compose（推荐：Stander XAI + PostgreSQL + Redis）

```bash
git clone https://github.com/lifeye-sh/StanderXAI.git
cd StanderXAI
```

先编辑 `docker-compose.yml` 修改数据库与 Redis 密码，设置持久化随机 `SESSION_SECRET` 与 `CHANNEL_KEY_SECRET`，随后启动：

```bash
docker compose up -d
docker compose logs -f new-api
```

浏览器打开 `http://localhost:3000` 完成 `/setup` 初始化向导创建超级管理员账号。

### 本地源码开发

后端采用 **Go + Gin**（内嵌编译后的 `web/dist`），前端采用 **React 19 + TypeScript + Rsbuild + TanStack + Tailwind CSS 4**（推荐使用 Bun）：

```bash
# 1. 构建前端静态资源
cd web
bun install --frozen-lockfile
bun run build

# 2. 回到仓库根目录启动 Go 服务
cd ..
go run .
```

前端热更新开发模式（自动代理 API 到 `3000` 端口）：

```bash
cd web
bun run dev -- --port 5173
```

---

<a id="关键环境变量"></a>

## 关键环境变量

| 变量名 | 说明 |
| --- | --- |
| `SQL_DSN` | 主业务数据库连接串（支持 PostgreSQL / MySQL，未配置默认使用 SQLite） |
| `LOG_SQL_DSN` | 独立日志数据库连接串（支持挂载 ClickHouse 存储海量日志） |
| `REDIS_CONN_STRING` | Redis 连接串（多节点共享限流与缓存必填） |
| `SESSION_SECRET` | 会话签名密钥（多节点需保持一致） |
| `CHANNEL_KEY_SECRET` | 上游渠道密钥 AES-256-GCM 静态加密主密钥（`enc:v1:`） |
| `PROMETHEUS_METRICS_ENABLED` | 设为 `true` 开启 `GET /api/metrics` Prometheus 指标暴露 |
| `SESSION_COOKIE_SECURE` | HTTPS 生产环境设为 `true` |
| `SESSION_COOKIE_TRUSTED_URL` | `SESSION_COOKIE_SECURE=true` 时的受信任 HTTPS 来源列表 |

Stripe 密钥、Webhook Secret、Customer Portal 以及 Google OAuth Client ID/Secret 可直接在后台 **系统设置** 中配置。

---

<a id="开源协议与声明"></a>

## 开源协议与声明

本项目遵循 [GNU Affero General Public License v3.0 (AGPLv3)](./LICENSE) 开源协议。

**Stander XAI** 基于 [QuantumNous/new-api](https://github.com/QuantumNous/new-api) 二次开发（原项目基于 MIT 协议的 [One API](https://github.com/songquanpeng/one-api)）。

依据 AGPLv3 第 7 条附加条款，修改版本需在法律声明与界面显著位置保留作者署名声明 `Frontend design and development by New API contributors.` 及指向原项目的可见链接：<https://github.com/QuantumNous/new-api>。

完整第三方依赖与署名声明见 [NOTICE](./NOTICE) 与 [THIRD-PARTY-LICENSES.md](./THIRD-PARTY-LICENSES.md)。
