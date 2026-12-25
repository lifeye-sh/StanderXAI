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
import { ExternalLink, FileSpreadsheet, RefreshCcw } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'
import { parseQuotaFromDollars, quotaUnitsToDollars } from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'

import type { UserWalletData } from '../types'

interface OverseasBillingCardProps {
  user: UserWalletData | null
  enableStripe?: boolean
  onSaved?: () => void | Promise<void>
}

export function OverseasBillingCard(props: OverseasBillingCardProps) {
  const { t } = useTranslation()
  const initialThreshold = quotaUnitsToDollars(
    Number(props.user?.auto_recharge_threshold || 0)
  )
  const initialAmount = Number(props.user?.auto_recharge_amount_usd || 0)

  const [companyName, setCompanyName] = useState(
    () => props.user?.company_name || ''
  )
  const [taxId, setTaxId] = useState(() => props.user?.tax_id || '')
  const [autoRecharge, setAutoRecharge] = useState(() =>
    Boolean(props.user?.auto_recharge_enabled)
  )
  const [thresholdUSD, setThresholdUSD] = useState(() =>
    initialThreshold > 0 ? initialThreshold : 10
  )
  const [amountUSD, setAmountUSD] = useState(() =>
    initialAmount > 0 ? initialAmount : 50
  )
  const [saving, setSaving] = useState(false)
  const [openingPortal, setOpeningPortal] = useState(false)

  const handleSaveProfile = async () => {
    setSaving(true)
    try {
      const res = await api.put('/api/user/billing_profile', {
        company_name: companyName.trim(),
        tax_id: taxId.trim(),
        auto_recharge_enabled: autoRecharge,
        auto_recharge_threshold: parseQuotaFromDollars(thresholdUSD),
        auto_recharge_amount_usd: amountUSD,
      })
      if (res.data?.success) {
        toast.success(t('Billing preferences saved'))
        await props.onSaved?.()
      } else {
        handleServerError(res.data, t('Update failed'))
      }
    } catch (error) {
      handleServerError(error, t('Update failed'))
    } finally {
      setSaving(false)
    }
  }

  const handleOpenStripePortal = async () => {
    setOpeningPortal(true)
    try {
      const res = await api.post('/api/user/stripe/portal')
      const portalUrl = res.data?.data?.url as string | undefined
      if (res.data?.success && portalUrl) {
        window.open(portalUrl, '_blank', 'noopener,noreferrer')
      } else {
        handleServerError(res.data, t('Failed to open Stripe billing portal'))
      }
    } catch (error) {
      handleServerError(error, t('Failed to open Stripe billing portal'))
    } finally {
      setOpeningPortal(false)
    }
  }

  return (
    <Card>
      <CardHeader className='flex flex-row flex-wrap items-center justify-between gap-2 pb-3'>
        <CardTitle className='flex items-center gap-2 text-base'>
          <FileSpreadsheet className='h-4 w-4' aria-hidden='true' />
          {t('Tax Profile, Invoices & Auto-Recharge')}
        </CardTitle>
        {props.enableStripe && (
          <Button
            variant='outline'
            size='sm'
            onClick={handleOpenStripePortal}
            disabled={openingPortal}
          >
            <ExternalLink className='mr-1.5 h-3.5 w-3.5' aria-hidden='true' />
            {t('Invoices & Payment Methods (Stripe Portal)')}
          </Button>
        )}
      </CardHeader>
      <CardContent className='space-y-4'>
        <div className='grid grid-cols-1 gap-3 sm:grid-cols-2'>
          <div className='space-y-1.5'>
            <label htmlFor='billing-company' className='text-sm font-medium'>
              {t('Company / Organization Name')}
            </label>
            <Input
              id='billing-company'
              value={companyName}
              onChange={(e) => setCompanyName(e.target.value)}
              placeholder={t('Acme Corp Inc.')}
            />
          </div>
          <div className='space-y-1.5'>
            <label htmlFor='billing-tax-id' className='text-sm font-medium'>
              {t('Tax ID (VAT / EIN / GST)')}
            </label>
            <Input
              id='billing-tax-id'
              value={taxId}
              onChange={(e) => setTaxId(e.target.value)}
              placeholder={t('EU123456789 / US-EIN')}
            />
          </div>
        </div>

        <div className='flex flex-col gap-3 rounded-lg border p-3'>
          <div className='flex items-center justify-between gap-3'>
            <div>
              <p className='flex items-center gap-1.5 text-sm font-medium'>
                <RefreshCcw className='h-3.5 w-3.5' aria-hidden='true' />
                {t('Automatic Balance Recharge')}
              </p>
              <p className='text-muted-foreground text-xs'>
                {t(
                  'Automatically charge your default Stripe card when wallet balance drops below threshold'
                )}
              </p>
            </div>
            <Switch
              checked={autoRecharge}
              onCheckedChange={setAutoRecharge}
              aria-label={t('Automatic Balance Recharge')}
            />
          </div>

          {autoRecharge && (
            <div className='grid grid-cols-1 gap-3 pt-1 sm:grid-cols-2'>
              <div className='space-y-1'>
                <label
                  htmlFor='auto-recharge-threshold'
                  className='text-muted-foreground text-xs'
                >
                  {t('Trigger When Balance Below (USD)')}
                </label>
                <Input
                  id='auto-recharge-threshold'
                  type='number'
                  min={1}
                  step='1'
                  value={thresholdUSD}
                  onChange={(e) =>
                    setThresholdUSD(Math.max(1, Number(e.target.value) || 1))
                  }
                />
              </div>
              <div className='space-y-1'>
                <label
                  htmlFor='auto-recharge-amount'
                  className='text-muted-foreground text-xs'
                >
                  {t('Auto-Recharge Amount (USD)')}
                </label>
                <Input
                  id='auto-recharge-amount'
                  type='number'
                  min={5}
                  max={10000}
                  step='5'
                  value={amountUSD}
                  onChange={(e) =>
                    setAmountUSD(Math.max(5, Number(e.target.value) || 5))
                  }
                />
              </div>
            </div>
          )}
        </div>

        <div className='flex justify-end'>
          <Button size='sm' onClick={handleSaveProfile} disabled={saving}>
            {t('Save Billing Settings')}
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
