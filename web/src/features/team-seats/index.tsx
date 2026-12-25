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
import { Link } from '@tanstack/react-router'
import { Building2, Plus, Trash2, Users } from 'lucide-react'
import { useCallback, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { Dialog } from '@/components/dialog'
import { SectionPageLayout } from '@/components/layout'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Progress } from '@/components/ui/progress'
import { Switch } from '@/components/ui/switch'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { toIntlLocale } from '@/i18n/languages'
import {
  formatNumber,
  formatQuota,
  parseQuotaFromDollars,
  quotaUnitsToDollars,
} from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'

import {
  createEnterpriseSeat,
  deleteEnterpriseSeat,
  fetchEnterpriseSeats,
  fetchEnterpriseSeatUsage,
  scaleEnterpriseSubscriptionSeats,
  updateEnterpriseSeat,
} from './api'
import type {
  EnterpriseSeatCapacitySummary,
  EnterpriseSeatMember,
  SeatUsageRow,
} from './types'

export function TeamSeats() {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)

  const [targetSeatsDraft, setTargetSeatsDraft] = useState<string | null>(null)
  const [scaling, setScaling] = useState(false)

  const [createOpen, setCreateOpen] = useState(false)
  const [creating, setCreating] = useState(false)
  const [newUsername, setNewUsername] = useState('')
  const [newDisplayName, setNewDisplayName] = useState('')
  const [newEmail, setNewEmail] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [newLimitUSD, setNewLimitUSD] = useState(0)

  const [editingSeat, setEditingSeat] = useState<EnterpriseSeatMember | null>(
    null
  )
  const [editLimitUSD, setEditLimitUSD] = useState(0)
  const [savingEdit, setSavingEdit] = useState(false)

  const [deletingSeat, setDeletingSeat] = useState<EnterpriseSeatMember | null>(
    null
  )
  const [deleting, setDeleting] = useState(false)

  const seatsQuery = useQuery({
    queryKey: ['enterprise-team-seats'],
    queryFn: async () => {
      const [seatsRes, usageRes] = await Promise.all([
        fetchEnterpriseSeats(),
        fetchEnterpriseSeatUsage(),
      ])
      if (!seatsRes.success) {
        handleServerError(seatsRes)
      }
      return {
        summary:
          seatsRes.success && seatsRes.data ? seatsRes.data.summary : null,
        seats:
          seatsRes.success && seatsRes.data
            ? seatsRes.data.seats || []
            : ([] as EnterpriseSeatMember[]),
        usageRows:
          usageRes.success && usageRes.data
            ? usageRes.data
            : ([] as SeatUsageRow[]),
      }
    },
  })

  const summary: EnterpriseSeatCapacitySummary | null =
    seatsQuery.data?.summary ?? null
  const seats: EnterpriseSeatMember[] = seatsQuery.data?.seats ?? []
  const usageRows: SeatUsageRow[] = seatsQuery.data?.usageRows ?? []
  const loading = seatsQuery.isLoading
  const defaultSeats = Math.max(1, summary?.seat_capacity || 1)
  const targetSeatsInput = targetSeatsDraft ?? String(defaultSeats)
  const parsedDraft = Number.parseInt(targetSeatsInput, 10)
  const targetSeats =
    Number.isFinite(parsedDraft) && parsedDraft >= 1
      ? parsedDraft
      : defaultSeats

  const loadData = useCallback(async () => {
    setTargetSeatsDraft(null)
    await seatsQuery.refetch()
  }, [seatsQuery])

  const handleScaleSeats = async () => {
    if (!summary?.subscription) return
    setScaling(true)
    try {
      const res = await scaleEnterpriseSubscriptionSeats(targetSeats)
      if (res.success) {
        toast.success(t('Enterprise seat capacity updated'))
        await loadData()
      } else {
        handleServerError(res)
      }
    } catch (error) {
      handleServerError(error)
    } finally {
      setScaling(false)
    }
  }

  const handleCreateSeat = async () => {
    setCreating(true)
    try {
      const res = await createEnterpriseSeat({
        username: newUsername.trim(),
        display_name: newDisplayName.trim(),
        email: newEmail.trim(),
        password: newPassword,
        seat_quota_limit:
          newLimitUSD > 0 ? parseQuotaFromDollars(newLimitUSD) : 0,
      })
      if (res.success) {
        toast.success(t('Seat member created'))
        setCreateOpen(false)
        setNewUsername('')
        setNewDisplayName('')
        setNewEmail('')
        setNewPassword('')
        setNewLimitUSD(0)
        await loadData()
      } else {
        handleServerError(res)
      }
    } catch (error) {
      handleServerError(error)
    } finally {
      setCreating(false)
    }
  }

  const handleToggleSeatStatus = async (seat: EnterpriseSeatMember) => {
    const nextStatus = seat.status === 1 ? 2 : 1
    try {
      const res = await updateEnterpriseSeat(seat.id, { status: nextStatus })
      if (res.success) {
        toast.success(t('Seat status updated'))
        await loadData()
      } else {
        handleServerError(res)
      }
    } catch (error) {
      handleServerError(error)
    }
  }

  const handleSaveSeatLimit = async () => {
    if (!editingSeat) return
    setSavingEdit(true)
    try {
      const res = await updateEnterpriseSeat(editingSeat.id, {
        seat_quota_limit:
          editLimitUSD > 0 ? parseQuotaFromDollars(editLimitUSD) : 0,
      })
      if (res.success) {
        toast.success(t('Seat quota limit updated'))
        setEditingSeat(null)
        await loadData()
      } else {
        handleServerError(res)
      }
    } catch (error) {
      handleServerError(error)
    } finally {
      setSavingEdit(false)
    }
  }

  const handleDeleteSeat = async () => {
    if (!deletingSeat) return
    setDeleting(true)
    try {
      const res = await deleteEnterpriseSeat(deletingSeat.id)
      if (res.success) {
        toast.success(t('Seat member removed'))
        setDeletingSeat(null)
        await loadData()
      } else {
        handleServerError(res)
      }
    } catch (error) {
      handleServerError(error)
    } finally {
      setDeleting(false)
    }
  }

  const hasEnterprisePlan = Boolean(
    summary?.subscription && summary.seat_capacity > 0
  )
  const capacityPct =
    summary && summary.seat_capacity > 0
      ? Math.min(
          100,
          Math.round((summary.active_seats / summary.seat_capacity) * 100)
        )
      : 0

  return (
    <>
      <SectionPageLayout>
        <SectionPageLayout.Title>{t('Team Seats')}</SectionPageLayout.Title>
        <SectionPageLayout.Content>
        <div className='mx-auto flex w-full max-w-7xl flex-col gap-5'>
          <Card>
            <CardHeader className='flex flex-row flex-wrap items-center justify-between gap-3 pb-3'>
              <CardTitle className='flex items-center gap-2 text-base'>
                <Building2 className='h-4 w-4' aria-hidden='true' />
                {t('Enterprise Seat Subscription & Shared Pool')}
              </CardTitle>
              {hasEnterprisePlan && (
                <Button size='sm' onClick={() => setCreateOpen(true)}>
                  <Plus className='mr-1.5 h-4 w-4' aria-hidden='true' />
                  {t('Add Seat Member')}
                </Button>
              )}
            </CardHeader>
            <CardContent className='space-y-4'>
              {!loading && !hasEnterprisePlan ? (
                <div className='bg-muted/40 flex flex-col items-start justify-between gap-3 rounded-lg border p-4 sm:flex-row sm:items-center'>
                  <div>
                    <p className='text-sm font-medium'>
                      {t('No Active Enterprise Per-Seat Plan')}
                    </p>
                    <p className='text-muted-foreground text-xs'>
                      {t(
                        'Purchase an Enterprise Per-Seat subscription in Wallet to provision team seats that share your pooled quota and unified billing.'
                      )}
                    </p>
                  </div>
                  <Button
                    size='sm'
                    variant='outline'
                    nativeButton={false}
                    render={<Link to='/wallet' />}
                  >
                    {t('Go to Wallet Plans')}
                  </Button>
                </div>
              ) : (
                <div className='grid grid-cols-1 gap-4 md:grid-cols-3'>
                  <div className='space-y-2 rounded-lg border p-3.5'>
                    <div className='flex items-center justify-between text-sm'>
                      <span className='text-muted-foreground'>
                        {t('Active Seats')}
                      </span>
                      <span className='font-semibold'>
                        {summary?.active_seats ?? 0} /{' '}
                        {summary?.seat_capacity ?? 0}
                      </span>
                    </div>
                    <Progress value={capacityPct} />
                  </div>

                  <div className='space-y-1 rounded-lg border p-3.5'>
                    <p className='text-muted-foreground text-sm'>
                      {t('Shared Subscription Pool')}
                    </p>
                    <p className='text-base font-semibold'>
                      {formatQuota(summary?.subscription?.amount_used ?? 0)} /{' '}
                      {formatQuota(summary?.subscription?.amount_total ?? 0)}
                    </p>
                  </div>

                  <div className='flex items-end gap-2 rounded-lg border p-3.5'>
                    <div className='flex-1 space-y-1'>
                      <label
                        htmlFor='scale-seat-input'
                        className='text-muted-foreground text-xs'
                      >
                        {t('Adjust Purchased Seats')}
                      </label>
                      <Input
                        id='scale-seat-input'
                        type='number'
                        min={Math.max(1, summary?.plan?.min_seats ?? 1)}
                        value={targetSeatsInput}
                        onChange={(e) => setTargetSeatsDraft(e.target.value)}
                        className='h-8'
                      />
                    </div>
                    <Button
                      size='sm'
                      variant='outline'
                      onClick={handleScaleSeats}
                      disabled={
                        scaling ||
                        !Number.isFinite(parsedDraft) ||
                        parsedDraft < 1 ||
                        targetSeats === summary?.seat_capacity
                      }
                    >
                      {t('Update Seats')}
                    </Button>
                  </div>
                </div>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className='pb-3'>
              <CardTitle className='flex items-center gap-2 text-base'>
                <Users className='h-4 w-4' aria-hidden='true' />
                {t('Seat Members')}
              </CardTitle>
            </CardHeader>
            <CardContent>
              {seats.length === 0 ? (
                <p className='text-muted-foreground py-6 text-center text-sm'>
                  {t('No seat members added yet.')}
                </p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{t('Member')}</TableHead>
                      <TableHead>{t('Email')}</TableHead>
                      <TableHead>{t('Cycle Usage / Limit')}</TableHead>
                      <TableHead>{t('Total Requests')}</TableHead>
                      <TableHead>{t('Status')}</TableHead>
                      <TableHead className='text-right'>{t('Actions')}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {seats.map((seat) => (
                      <TableRow key={seat.id}>
                        <TableCell className='font-medium'>
                          {seat.display_name || seat.username}
                          <span className='text-muted-foreground ml-1.5 text-xs'>
                            @{seat.username}
                          </span>
                        </TableCell>
                        <TableCell>{seat.email || '-'}</TableCell>
                        <TableCell>
                          {formatQuota(seat.seat_period_used)} /{' '}
                          {seat.seat_quota_limit > 0
                            ? formatQuota(seat.seat_quota_limit)
                            : t('Shared Pool')}
                        </TableCell>
                        <TableCell>
                          {formatNumber(seat.request_count, locale)}
                        </TableCell>
                        <TableCell>
                          <Switch
                            checked={seat.status === 1}
                            onCheckedChange={() => void handleToggleSeatStatus(seat)}
                            aria-label={t('Toggle seat status')}
                          />
                        </TableCell>
                        <TableCell className='space-x-2 text-right'>
                          <Button
                            size='sm'
                            variant='outline'
                            onClick={() => {
                              setEditingSeat(seat)
                              setEditLimitUSD(
                                quotaUnitsToDollars(seat.seat_quota_limit)
                              )
                            }}
                          >
                            {t('Set Limit')}
                          </Button>
                          <Button
                            size='sm'
                            variant='ghost'
                            onClick={() => setDeletingSeat(seat)}
                            aria-label={t('Remove seat')}
                          >
                            <Trash2 className='h-4 w-4 text-destructive' />
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className='pb-3'>
              <CardTitle className='text-base'>
                {t('Team Consumption Breakdown')}
              </CardTitle>
            </CardHeader>
            <CardContent>
              {usageRows.length === 0 ? (
                <p className='text-muted-foreground py-4 text-center text-sm'>
                  {t('No team consumption recorded in the selected window.')}
                </p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{t('Account')}</TableHead>
                      <TableHead>{t('Role')}</TableHead>
                      <TableHead>{t('Requests')}</TableHead>
                      <TableHead>{t('Tokens')}</TableHead>
                      <TableHead className='text-right'>{t('Consumed')}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {usageRows.map((row) => (
                      <TableRow key={row.user_id}>
                        <TableCell className='font-medium'>
                          {row.display_name || row.username || `#${row.user_id}`}
                        </TableCell>
                        <TableCell>
                          <Badge variant={row.is_admin ? 'default' : 'secondary'}>
                            {row.is_admin ? t('Admin') : t('Seat')}
                          </Badge>
                        </TableCell>
                        <TableCell>
                          {formatNumber(row.request_count, locale)}
                        </TableCell>
                        <TableCell>
                          {formatNumber(row.token_used, locale)}
                        </TableCell>
                        <TableCell className='text-right font-medium'>
                          {formatQuota(row.quota_used)}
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

      <Dialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        title={t('Add Seat Member')}
        contentClassName='sm:max-w-md'
        contentHeight='auto'
        bodyClassName='space-y-3'
      >
        <div className='space-y-3'>
          <div className='space-y-1'>
            <label htmlFor='seat-username' className='text-sm font-medium'>
              {t('Username')}
            </label>
            <Input
              id='seat-username'
              value={newUsername}
              onChange={(e) => setNewUsername(e.target.value)}
              placeholder='alice_dev'
            />
          </div>
          <div className='space-y-1'>
            <label htmlFor='seat-display' className='text-sm font-medium'>
              {t('Display Name')}
            </label>
            <Input
              id='seat-display'
              value={newDisplayName}
              onChange={(e) => setNewDisplayName(e.target.value)}
              placeholder='Alice'
            />
          </div>
          <div className='space-y-1'>
            <label htmlFor='seat-email' className='text-sm font-medium'>
              {t('Email')}
            </label>
            <Input
              id='seat-email'
              type='email'
              value={newEmail}
              onChange={(e) => setNewEmail(e.target.value)}
              placeholder='alice@company.com'
            />
          </div>
          <div className='space-y-1'>
            <label htmlFor='seat-password' className='text-sm font-medium'>
              {t('Initial Password')}
            </label>
            <Input
              id='seat-password'
              type='password'
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder={t('At least 8 characters')}
            />
          </div>
          <div className='space-y-1'>
            <label htmlFor='seat-limit-usd' className='text-sm font-medium'>
              {t('Cycle Quota Cap in USD (0 = Unlimited Shared Pool)')}
            </label>
            <Input
              id='seat-limit-usd'
              type='number'
              min={0}
              step='1'
              value={newLimitUSD}
              onChange={(e) =>
                setNewLimitUSD(Math.max(0, Number(e.target.value) || 0))
              }
            />
          </div>
          <div className='flex justify-end gap-2 pt-2'>
            <Button variant='outline' onClick={() => setCreateOpen(false)}>
              {t('Cancel')}
            </Button>
            <Button
              onClick={handleCreateSeat}
              disabled={creating || !newUsername.trim() || newPassword.length < 8}
            >
              {t('Create Seat')}
            </Button>
          </div>
        </div>
      </Dialog>

      <Dialog
        open={Boolean(editingSeat)}
        onOpenChange={(open) => !open && setEditingSeat(null)}
        title={t('Update Seat Quota Cap')}
        contentClassName='sm:max-w-sm'
        contentHeight='auto'
        bodyClassName='space-y-3'
      >
        <div className='space-y-3'>
          <div className='space-y-1'>
            <label htmlFor='edit-seat-limit' className='text-sm font-medium'>
              {t('Cycle Quota Cap in USD (0 = Unlimited Shared Pool)')}
            </label>
            <Input
              id='edit-seat-limit'
              type='number'
              min={0}
              step='1'
              value={editLimitUSD}
              onChange={(e) =>
                setEditLimitUSD(Math.max(0, Number(e.target.value) || 0))
              }
            />
          </div>
          <div className='flex justify-end gap-2'>
            <Button variant='outline' onClick={() => setEditingSeat(null)}>
              {t('Cancel')}
            </Button>
            <Button onClick={handleSaveSeatLimit} disabled={savingEdit}>
              {t('Save')}
            </Button>
          </div>
        </div>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deletingSeat)}
        onOpenChange={(open) => !open && setDeletingSeat(null)}
        title={t('Remove Seat Member')}
        desc={t(
          'Removing this seat immediately revokes all active login sessions and API keys belonging to this member.'
        )}
        destructive
        isLoading={deleting}
        handleConfirm={handleDeleteSeat}
      />
    </>
  )
}
