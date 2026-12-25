/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
export interface PlatformRevenueOverview {
  start_timestamp: number
  end_timestamp: number
  gross_cash_receipts_usd: number
  tax_collected_usd: number
  gateway_fees_usd: number
  refunded_usd: number
  net_cash_receipts_usd: number
  deferred_wallet_liability_usd: number
  recognized_paid_revenue_usd: number
  bonus_marketing_cost_usd: number
  total_billed_usage_usd: number
  upstream_procurement_cost_usd: number
  net_gross_profit_usd: number
  gross_margin_pct: number
  disputed_orders_count: number
}

export interface DailyRevenuePoint {
  date: string
  cash_receipts_usd: number
  tax_usd: number
  gateway_fee_usd: number
  refunded_usd: number
  recognized_paid_revenue_usd: number
  bonus_marketing_cost_usd: number
  upstream_cost_usd: number
  net_gross_profit_usd: number
  gross_margin_pct: number
}

export interface ChannelProfitRow {
  channel_id: number
  channel_name: string
  channel_type: number
  cost_ratio: number
  balance_usd: number
  request_count: number
  token_used: number
  billed_usage_usd: number
  recognized_paid_revenue_usd: number
  upstream_cost_usd: number
  gross_profit_usd: number
  gross_margin_pct: number
}

export interface CustomerProfitRow {
  billing_user_id: number
  username: string
  company_name: string
  account_type: number
  active_seats: number
  request_count: number
  recognized_paid_revenue_usd: number
  bonus_consumed_usd: number
  upstream_cost_usd: number
  gross_profit_usd: number
  gross_margin_pct: number
}

export interface ChannelSLASummary {
  channel_id: number
  channel_name: string
  status: number
  request_count: number
  success_count: number
  rate_limit_429_count: number
  error_5xx_count: number
  success_rate_pct: number
  rate_429_pct: number
  avg_latency_ms: number
  avg_ttft_ms: number
  avg_tokens_per_sec: number
}

export interface RevenueDashboardPayload {
  overview: PlatformRevenueOverview
  trend: DailyRevenuePoint[]
  channels: ChannelProfitRow[]
  customers: CustomerProfitRow[]
}
