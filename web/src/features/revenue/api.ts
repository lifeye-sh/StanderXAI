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

import type { ChannelSLASummary, RevenueDashboardPayload } from './types'

interface ServerEnvelope<T> {
  success: boolean
  message?: string
  data?: T
}

export async function fetchAdminRevenueDashboard(
  startTs: number,
  endTs: number
): Promise<ServerEnvelope<RevenueDashboardPayload>> {
  const res = await api.get('/api/admin/revenue/dashboard', {
    params: { start_timestamp: startTs, end_timestamp: endTs },
  })
  return res.data
}

export async function fetchAdminChannelSLA(
  startTs: number,
  endTs: number
): Promise<ServerEnvelope<ChannelSLASummary[]>> {
  const res = await api.get('/api/admin/revenue/channel-sla', {
    params: { start_timestamp: startTs, end_timestamp: endTs },
  })
  return res.data
}

export async function downloadRevenueCSV(
  startTs: number,
  endTs: number
): Promise<void> {
  const res = await api.get('/api/admin/revenue/export', {
    params: { start_timestamp: startTs, end_timestamp: endTs },
    responseType: 'blob',
  })
  const blobUrl = URL.createObjectURL(new Blob([res.data]))
  const anchor = document.createElement('a')
  anchor.href = blobUrl
  anchor.download = `platform_revenue_${startTs}_${endTs}.csv`
  document.body.appendChild(anchor)
  anchor.click()
  document.body.removeChild(anchor)
  URL.revokeObjectURL(blobUrl)
}
