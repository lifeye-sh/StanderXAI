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

import { Toaster } from '@/components/ui/sonner'
import { useSidebarView } from '@/hooks/use-sidebar-view'
import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import { TeamSeats } from '../index'

function renderTeamSeats() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const router = createRouter({
    routeTree: createRootRoute({ component: TeamSeats }),
    history: createMemoryHistory({ initialEntries: ['/team-seats'] }),
  })
  return render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
      <Toaster />
    </QueryClientProvider>
  )
}

afterEach(() => {
  vi.restoreAllMocks()
  useAuthStore.getState().auth.reset()
})

describe('TeamSeats', () => {
  it('renders enterprise seat capacity, creates a seat member, and scales purchased seats', async () => {
    const user = userEvent.setup()
    const getSpy = vi.spyOn(api, 'get').mockImplementation(async (url) => {
      if (url === '/api/enterprise/seats') {
        return {
          data: {
            success: true,
            data: {
              summary: {
                subscription: {
                  id: 101,
                  plan_id: 9,
                  seat_count: 5,
                  amount_total: 25_000_000,
                  amount_used: 5_000_000,
                  start_time: 1_700_000_000,
                  end_time: 1_702_592_000,
                  status: 'active',
                },
                plan: {
                  id: 9,
                  title: 'Enterprise Pro',
                  is_enterprise: true,
                  price_per_seat: 29,
                  quota_per_seat: 5_000_000,
                  min_seats: 2,
                  max_seats: 100,
                },
                seat_capacity: 5,
                active_seats: 2,
              },
              seats: [
                {
                  id: 201,
                  username: 'bob_eng',
                  display_name: 'Bob Engineer',
                  email: 'bob@acme.io',
                  status: 1,
                  seat_quota_limit: 2_500_000,
                  seat_period_used: 500_000,
                  used_quota: 500_000,
                  request_count: 42,
                },
              ],
            },
          },
        } as never
      }
      if (url === '/api/enterprise/usage') {
        return {
          data: {
            success: true,
            data: [
              {
                user_id: 201,
                username: 'bob_eng',
                display_name: 'Bob Engineer',
                is_admin: false,
                request_count: 42,
                quota_used: 500_000,
                token_used: 128_000,
              },
            ],
          },
        } as never
      }
      return { data: { success: true, data: {} } } as never
    })

    const postSpy = vi.spyOn(api, 'post').mockResolvedValue({
      data: { success: true, data: { id: 202 } },
    } as never)

    renderTeamSeats()

    expect(await screen.findByText('2 / 5')).toBeVisible()
    expect(screen.getAllByText('Bob Engineer').length).toBeGreaterThan(0)
    expect(getSpy).toHaveBeenCalledWith('/api/enterprise/seats')

    // Create a new seat member
    await user.click(screen.getByRole('button', { name: /Add Seat Member/i }))
    await user.type(await screen.findByLabelText(/Username/i), 'alice_dev')
    await user.type(screen.getByLabelText(/Display Name/i), 'Alice Dev')
    await user.type(screen.getByLabelText(/^Email$/i), 'alice@acme.io')
    await user.type(
      screen.getByLabelText(/Initial Password/i),
      'SecurePass123!'
    )
    const limitInput = screen.getByLabelText(/Cycle Quota Cap in USD/i)
    await user.clear(limitInput)
    await user.type(limitInput, '20')

    await user.click(screen.getByRole('button', { name: /Create Seat/i }))

    await waitFor(() => {
      expect(postSpy).toHaveBeenCalledWith('/api/enterprise/seats', {
        username: 'alice_dev',
        display_name: 'Alice Dev',
        email: 'alice@acme.io',
        password: 'SecurePass123!',
        seat_quota_limit: 10_000_000,
      })
    })

    // Scale enterprise seat subscription quantity from 5 to 8
    const scaleInput = screen.getByLabelText(/Adjust Purchased Seats/i)
    await user.clear(scaleInput)
    await user.type(scaleInput, '8')
    await user.click(screen.getByRole('button', { name: /Update Seats/i }))

    await waitFor(() => {
      expect(postSpy).toHaveBeenCalledWith(
        '/api/enterprise/subscription/seats',
        { seat_quantity: 8 }
      )
    })
  })

  it('hides /wallet and /team-seats sidebar items for account_type === 2 seat sub-accounts', async () => {
    function SidebarUrlsProbe() {
      const view = useSidebarView()
      const urls = view.navGroups.flatMap((g) =>
        g.items.map((item) => item.url).filter(Boolean)
      )
      return <div data-testid='sidebar-urls'>{urls.join(',')}</div>
    }

    // Enterprise Admin (account_type === 1) sees Wallet and Team Seats
    useAuthStore.getState().auth.setUser({
      id: 10,
      username: 'acme_admin',
      display_name: 'Acme Admin',
      role: 1,
      status: 1,
      email: 'admin@acme.io',
      quota: 5_000_000,
      used_quota: 0,
      group: 'default',
      account_type: 1,
    })

    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    const router = createRouter({
      routeTree: createRootRoute({ component: SidebarUrlsProbe }),
      history: createMemoryHistory({ initialEntries: ['/keys'] }),
    })

    const { unmount } = render(
      <QueryClientProvider client={client}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    )

    const adminProbe = await screen.findByTestId('sidebar-urls')
    const adminUrls = (adminProbe.textContent || '').split(',')
    expect(adminUrls).toContain('/wallet')
    expect(adminUrls).toContain('/team-seats')

    // Enterprise Seat Member (account_type === 2) does NOT see Wallet or Team Seats
    useAuthStore.getState().auth.setUser({
      id: 11,
      username: 'acme_seat',
      display_name: 'Acme Seat',
      role: 1,
      status: 1,
      email: 'seat@acme.io',
      quota: 0,
      used_quota: 0,
      group: 'default',
      account_type: 2,
      parent_user_id: 10,
    })

    await waitFor(() => {
      const seatUrls = (
        screen.getByTestId('sidebar-urls').textContent || ''
      ).split(',')
      expect(seatUrls).not.toContain('/wallet')
      expect(seatUrls).not.toContain('/team-seats')
      expect(seatUrls).toContain('/keys')
    })

    unmount()
  })
})
