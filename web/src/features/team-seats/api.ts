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
import { api } from '@/lib/api'

import type {
  CreateSeatPayload,
  EnterpriseSeatCapacitySummary,
  EnterpriseSeatMember,
  EnterpriseSeatsResponse,
  SeatUsageRow,
  UpdateSeatPayload,
} from './types'

interface ServerEnvelope<T> {
  success: boolean
  message?: string
  data?: T
}

export async function fetchEnterpriseSeats(): Promise<
  ServerEnvelope<EnterpriseSeatsResponse>
> {
  const res = await api.get('/api/enterprise/seats')
  return res.data
}

export async function createEnterpriseSeat(
  payload: CreateSeatPayload
): Promise<ServerEnvelope<EnterpriseSeatMember>> {
  const res = await api.post('/api/enterprise/seats', payload)
  return res.data
}

export async function updateEnterpriseSeat(
  seatId: number,
  payload: UpdateSeatPayload
): Promise<ServerEnvelope<null>> {
  const res = await api.put(`/api/enterprise/seats/${seatId}`, payload)
  return res.data
}

export async function deleteEnterpriseSeat(
  seatId: number
): Promise<ServerEnvelope<null>> {
  const res = await api.delete(`/api/enterprise/seats/${seatId}`)
  return res.data
}

export async function scaleEnterpriseSubscriptionSeats(
  seatQuantity: number
): Promise<ServerEnvelope<EnterpriseSeatCapacitySummary>> {
  const res = await api.post('/api/enterprise/subscription/seats', {
    seat_quantity: seatQuantity,
  })
  return res.data
}

export async function fetchEnterpriseSeatUsage(): Promise<
  ServerEnvelope<SeatUsageRow[]>
> {
  const res = await api.get('/api/enterprise/usage')
  return res.data
}
