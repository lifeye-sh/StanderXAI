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
import { useQuery } from '@tanstack/react-query'
import { Download, RefreshCw } from 'lucide-react'
import { useCallback, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { SectionPageLayout } from '@/components/layout'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { toIntlLocale } from '@/i18n/languages'
import { formatNumber } from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'

import {
  downloadRevenueCSV,
  fetchAdminChannelSLA,
  fetchAdminRevenueDashboard,
} from './api'
import type { ChannelSLASummary, RevenueDashboardPayload } from './types'

function formatUSD(amount: number): string {
  return `$${Number(amount || 0).toFixed(2)}`
}

export function RevenueAnalytics() {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)

  const [daysWindow, setDaysWindow] = useState('30')
  const [exporting, setExporting] = useState(false)

  const computeWindow = useCallback((daysStr: string) => {
    const days = Math.max(1, Number.parseInt(daysStr, 10) || 30)
    const end = Math.floor(Date.now() / 1000)
    const start = end - days * 86400
    return { start, end }
  }, [])

  const analyticsQuery = useQuery({
    queryKey: ['admin-revenue-analytics', daysWindow],
    queryFn: async () => {
      const { start, end } = computeWindow(daysWindow)
      const [revRes, slaRes] = await Promise.all([
        fetchAdminRevenueDashboard(start, end),
        fetchAdminChannelSLA(start, end),
      ])
      if (!revRes.success) {
        handleServerError(revRes)
      }
      return {
        revenue: revRes.success && revRes.data ? revRes.data : null,
        slaList:
          slaRes.success && slaRes.data
            ? slaRes.data
            : ([] as ChannelSLASummary[]),
      }
    },
  })

  const data: RevenueDashboardPayload | null =
    analyticsQuery.data?.revenue ?? null
  const slaList = useMemo(
    () => analyticsQuery.data?.slaList ?? [],
    [analyticsQuery.data?.slaList]
  )
  const loading = analyticsQuery.isFetching

  const loadAnalytics = useCallback(async () => {
    await analyticsQuery.refetch()
  }, [analyticsQuery])

  const slaByChannel = useMemo(() => {
    return new Map(slaList.map((item) => [item.channel_id, item]))
  }, [slaList])

  const handleExportCSV = async () => {
    setExporting(true)
    const { start, end } = computeWindow(daysWindow)
    try {
      await downloadRevenueCSV(start, end)
    } catch (error) {
      handleServerError(error)
    } finally {
      setExporting(false)
    }
  }

  const ov = data?.overview

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>
        {t('Revenue & Margin')}
      </SectionPageLayout.Title>
      <SectionPageLayout.Content>
        <div className='mx-auto flex w-full max-w-7xl flex-col gap-5'>
          <div className='flex flex-wrap items-center justify-between gap-3'>
            <p className='text-muted-foreground text-sm'>
              {t(
                'Dual-ledger financial reconciliation: recognized paid revenue, deferred wallet liabilities, upstream COGS, and net gross margin.'
              )}
            </p>
            <div className='flex items-center gap-2'>
              <Select
                value={daysWindow}
                onValueChange={(val) => val && setDaysWindow(val)}
              >
                <SelectTrigger className='h-9 w-36'>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem value='7'>{t('Last 7 Days')}</SelectItem>
                    <SelectItem value='30'>{t('Last 30 Days')}</SelectItem>
                    <SelectItem value='90'>{t('Last 90 Days')}</SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
              <Button
                variant='outline'
                size='sm'
                onClick={() => void loadAnalytics()}
                disabled={loading}
              >
                <RefreshCw className='mr-1.5 h-3.5 w-3.5' aria-hidden='true' />
                {t('Refresh')}
              </Button>
              <Button
                size='sm'
                onClick={() => void handleExportCSV()}
                disabled={exporting}
              >
                <Download className='mr-1.5 h-3.5 w-3.5' aria-hidden='true' />
                {t('Export Accounting CSV')}
              </Button>
            </div>
          </div>

          <div className='grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4'>
            <Card>
              <CardHeader className='pb-1'>
                <CardTitle className='text-muted-foreground text-xs font-medium'>
                  {t('Gross Cash Receipts')}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <p className='text-2xl font-bold'>
                  {formatUSD(ov?.gross_cash_receipts_usd ?? 0)}
                </p>
                <p className='text-muted-foreground mt-1 text-xs'>
                  {t('Tax')}: {formatUSD(ov?.tax_collected_usd ?? 0)} ·{' '}
                  {t('Gateway Fee')}: {formatUSD(ov?.gateway_fees_usd ?? 0)}
                </p>
              </CardContent>
            </Card>

            <Card>
              <CardHeader className='pb-1'>
                <CardTitle className='text-muted-foreground text-xs font-medium'>
                  {t('Recognized Paid Revenue')}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <p className='text-2xl font-bold'>
                  {formatUSD(ov?.recognized_paid_revenue_usd ?? 0)}
                </p>
                <p className='text-muted-foreground mt-1 text-xs'>
                  {t('Bonus Consumed')}:{' '}
                  {formatUSD(ov?.bonus_marketing_cost_usd ?? 0)}
                </p>
              </CardContent>
            </Card>

            <Card>
              <CardHeader className='pb-1'>
                <CardTitle className='text-muted-foreground text-xs font-medium'>
                  {t('True Upstream COGS')}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <p className='text-2xl font-bold'>
                  {formatUSD(ov?.upstream_procurement_cost_usd ?? 0)}
                </p>
                <p className='text-muted-foreground mt-1 text-xs'>
                  {t('Deferred Liability')}:{' '}
                  {formatUSD(ov?.deferred_wallet_liability_usd ?? 0)}
                </p>
              </CardContent>
            </Card>

            <Card>
              <CardHeader className='pb-1'>
                <CardTitle className='text-muted-foreground text-xs font-medium'>
                  {t('Net Gross Profit & Margin')}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <p className='text-2xl font-bold'>
                  {formatUSD(ov?.net_gross_profit_usd ?? 0)}{' '}
                  <span className='text-sm font-semibold'>
                    ({(ov?.gross_margin_pct ?? 0).toFixed(1)}%)
                  </span>
                </p>
                <p className='text-muted-foreground mt-1 text-xs'>
                  {t('Refunds')}: {formatUSD(ov?.refunded_usd ?? 0)} ·{' '}
                  {t('Disputes')}: {ov?.disputed_orders_count ?? 0}
                </p>
              </CardContent>
            </Card>
          </div>

          <Card>
            <CardHeader className='pb-3'>
              <CardTitle className='text-base'>
                {t('Upstream Provider Cost, Margin & SLA Telemetry')}
              </CardTitle>
            </CardHeader>
            <CardContent>
              {(data?.channels || []).length === 0 ? (
                <p className='text-muted-foreground py-6 text-center text-sm'>
                  {t('No upstream channel consumption recorded in this window.')}
                </p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{t('Channel')}</TableHead>
                      <TableHead>{t('Cost Ratio')}</TableHead>
                      <TableHead>{t('Requests')}</TableHead>
                      <TableHead>{t('Success / 429')}</TableHead>
                      <TableHead>{t('Avg TTFT / TPS')}</TableHead>
                      <TableHead>{t('Paid Revenue')}</TableHead>
                      <TableHead>{t('Upstream COGS')}</TableHead>
                      <TableHead className='text-right'>
                        {t('Gross Profit')}
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {(data?.channels || []).map((ch) => {
                      const sla = slaByChannel.get(ch.channel_id)
                      return (
                        <TableRow key={ch.channel_id}>
                          <TableCell className='font-medium'>
                            {ch.channel_name || `#${ch.channel_id}`}
                          </TableCell>
                          <TableCell>{ch.cost_ratio.toFixed(2)}x</TableCell>
                          <TableCell>
                            {formatNumber(ch.request_count, locale)}
                          </TableCell>
                          <TableCell>
                            {sla
                              ? `${sla.success_rate_pct.toFixed(1)}% / ${sla.rate_429_pct.toFixed(1)}%`
                              : '-'}
                          </TableCell>
                          <TableCell>
                            {sla
                              ? `${Math.round(sla.avg_ttft_ms)}ms / ${sla.avg_tokens_per_sec.toFixed(1)}`
                              : '-'}
                          </TableCell>
                          <TableCell>
                            {formatUSD(ch.recognized_paid_revenue_usd)}
                          </TableCell>
                          <TableCell>{formatUSD(ch.upstream_cost_usd)}</TableCell>
                          <TableCell className='text-right font-medium'>
                            {formatUSD(ch.gross_profit_usd)} (
                            {ch.gross_margin_pct.toFixed(1)}%)
                          </TableCell>
                        </TableRow>
                      )
                    })}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className='pb-3'>
              <CardTitle className='text-base'>
                {t('Top Enterprise & Individual Customer Margins')}
              </CardTitle>
            </CardHeader>
            <CardContent>
              {(data?.customers || []).length === 0 ? (
                <p className='text-muted-foreground py-6 text-center text-sm'>
                  {t('No customer consumption recorded in this window.')}
                </p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{t('Customer')}</TableHead>
                      <TableHead>{t('Type')}</TableHead>
                      <TableHead>{t('Requests')}</TableHead>
                      <TableHead>{t('Paid Revenue')}</TableHead>
                      <TableHead>{t('Bonus Used')}</TableHead>
                      <TableHead>{t('Upstream COGS')}</TableHead>
                      <TableHead className='text-right'>
                        {t('Gross Profit')}
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {(data?.customers || []).map((cust) => (
                      <TableRow key={cust.billing_user_id}>
                        <TableCell className='font-medium'>
                          {cust.company_name || cust.username || `#${cust.billing_user_id}`}
                        </TableCell>
                        <TableCell>
                          <Badge
                            variant={
                              cust.account_type === 1 ? 'default' : 'secondary'
                            }
                          >
                            {cust.account_type === 1
                              ? `${t('Enterprise')} (${cust.active_seats})`
                              : t('Individual')}
                          </Badge>
                        </TableCell>
                        <TableCell>
                          {formatNumber(cust.request_count, locale)}
                        </TableCell>
                        <TableCell>
                          {formatUSD(cust.recognized_paid_revenue_usd)}
                        </TableCell>
                        <TableCell>{formatUSD(cust.bonus_consumed_usd)}</TableCell>
                        <TableCell>{formatUSD(cust.upstream_cost_usd)}</TableCell>
                        <TableCell className='text-right font-medium'>
                          {formatUSD(cust.gross_profit_usd)} (
                          {cust.gross_margin_pct.toFixed(1)}%)
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </div>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
