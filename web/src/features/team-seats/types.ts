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
import type {
  SubscriptionPlan,
  UserSubscription,
} from '@/features/subscriptions/types'

export interface EnterpriseSeatMember {
  id: number
  username: string
  display_name: string
  email: string
  status: number
  seat_quota_limit: number
  seat_period_used: number
  used_quota: number
  request_count: number
  created_at: number
  last_login_at: number
}

export interface EnterpriseSeatCapacitySummary {
  account_type: number
  seat_capacity: number
  active_seats: number
  total_seats: number
  subscription?: UserSubscription
  plan?: SubscriptionPlan
  stripe_subscription_id?: string
}

export interface EnterpriseSeatsResponse {
  summary: EnterpriseSeatCapacitySummary
  seats: EnterpriseSeatMember[]
}

export interface CreateSeatPayload {
  username: string
  display_name?: string
  email?: string
  password: string
  seat_quota_limit: number
}

export interface UpdateSeatPayload {
  display_name?: string
  status?: number
  seat_quota_limit?: number
  password?: string
}

export interface SeatUsageRow {
  user_id: number
  username: string
  display_name: string
  is_admin: boolean
  request_count: number
  token_used: number
  quota_used: number
}
