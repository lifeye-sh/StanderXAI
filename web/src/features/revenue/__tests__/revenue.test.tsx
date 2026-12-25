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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { RevenueAnalytics } from '../index'

function renderRevenueAnalytics() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const router = createRouter({
    routeTree: createRootRoute({ component: RevenueAnalytics }),
    history: createMemoryHistory({ initialEntries: ['/revenue'] }),
  })
  return render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('RevenueAnalytics', () => {
  it('renders dual-ledger revenue KPIs, upstream COGS & SLA rows, and triggers CSV export', async () => {
    const user = userEvent.setup()

    vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:mock-csv')
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    const getSpy = vi.spyOn(api, 'get').mockImplementation(async (url) => {
      if (url === '/api/admin/revenue/dashboard') {
        return {
          data: {
            success: true,
            data: {
              overview: {
                start_timestamp: 1_700_000_000,
                end_timestamp: 1_702_592_000,
                gross_cash_receipts_usd: 1250.0,
                tax_collected_usd: 75.0,
                gateway_fees_usd: 39.25,
                refunded_usd: 20.0,
                disputed_orders_count: 1,
                deferred_wallet_liability_usd: 420.5,
                recognized_paid_revenue_usd: 810.0,
                bonus_marketing_cost_usd: 45.0,
                upstream_procurement_cost_usd: 310.0,
                net_gross_profit_usd: 460.75,
                gross_margin_pct: 56.88,
              },
              daily: [],
              channels: [
                {
                  channel_id: 7,
                  channel_name: 'OpenAI Enterprise Tier-5',
                  channel_type: 1,
                  cost_ratio: 0.7,
                  request_count: 18_400,
                  recognized_paid_revenue_usd: 600.0,
                  bonus_consumed_usd: 30.0,
                  upstream_cost_usd: 210.0,
                  gross_profit_usd: 390.0,
                  gross_margin_pct: 65.0,
                },
              ],
              customers: [
                {
                  billing_user_id: 10,
                  username: 'acme_admin',
                  company_name: 'Acme AI Corp',
                  account_type: 1,
                  active_seats: 5,
                  request_count: 12_000,
                  recognized_paid_revenue_usd: 500.0,
                  bonus_consumed_usd: 10.0,
                  upstream_cost_usd: 175.0,
                  gross_profit_usd: 325.0,
                  gross_margin_pct: 65.0,
                },
              ],
            },
          },
        } as never
      }

      if (url === '/api/admin/revenue/channel-sla') {
        return {
          data: {
            success: true,
            data: [
              {
                channel_id: 7,
                channel_name: 'OpenAI Enterprise Tier-5',
                total_requests: 18_400,
                success_count: 18_290,
                error_429_count: 37,
                error_5xx_count: 12,
                timeout_count: 4,
                success_rate_pct: 99.4,
                rate_429_pct: 0.2,
                avg_latency_ms: 1450,
                avg_ttft_ms: 420,
                avg_tokens_per_sec: 68.5,
              },
            ],
          },
        } as never
      }

      if (url === '/api/admin/revenue/export') {
        return {
          data: 'date,paid_revenue_usd,upstream_cost_usd\n2026-12-24,810.00,310.00\n',
        } as never
      }

      return { data: { success: true, data: {} } } as never
    })

    renderRevenueAnalytics()

    // Dual-ledger KPI cards
    expect(await screen.findByText('$1250.00')).toBeVisible()
    expect(screen.getByText('$810.00')).toBeVisible()
    expect(screen.getByText('$310.00')).toBeVisible()
    expect(screen.getByText(/\$460\.75/)).toBeVisible()
    expect(screen.getByText(/\(56\.9%\)/)).toBeVisible()

    // Upstream channel COGS & SLA row
    expect(screen.getByText('OpenAI Enterprise Tier-5')).toBeVisible()
    expect(screen.getByText('0.70x')).toBeVisible()
    expect(screen.getByText('99.4% / 0.2%')).toBeVisible()
    expect(screen.getByText('420ms / 68.5')).toBeVisible()

    // Customer margin row
    expect(screen.getByText('Acme AI Corp')).toBeVisible()
    expect(screen.getByText('Enterprise (5)')).toBeVisible()

    // Trigger CSV export
    await user.click(
      screen.getByRole('button', { name: /Export Accounting CSV/i })
    )

    await waitFor(() => {
      expect(getSpy).toHaveBeenCalledWith(
        '/api/admin/revenue/export',
        expect.objectContaining({
          responseType: 'blob',
        })
      )
    })
  })
})
