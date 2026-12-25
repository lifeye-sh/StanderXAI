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
import {
  Activity,
  Building2,
  CreditCard,
  Gauge,
  Globe,
  Layers,
  Lock,
  ShieldCheck,
  Zap,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'

interface FeaturesProps {
  className?: string
}

const ROUTING_CHANNELS = [
  { name: 'OpenAI Tier-5', latency: '264ms', sla: '99.96%', ratio: '0.70x' },
  { name: 'Anthropic Direct', latency: '312ms', sla: '99.93%', ratio: '0.78x' },
  { name: 'Vertex Gemini', latency: '228ms', sla: '99.97%', ratio: '0.72x' },
]

export function Features(_props: FeaturesProps) {
  const { t } = useTranslation()

  const additionalFeatures = [
    {
      icon: <Gauge className='text-primary size-4' />,
      title: t('Performance Monitoring'),
      desc: t('Real-time TTFT, throughput, and per-channel SLA telemetry'),
    },
    {
      icon: <CreditCard className='text-warning size-4' />,
      title: t('Cost Control'),
      desc: t('Dual-ledger billing, Stripe tax invoices & auto-recharge'),
    },
    {
      icon: <Building2 className='text-info size-4' />,
      title: t('Team Collaboration'),
      desc: t('Pooled enterprise quota with per-seat caps & instant scaling'),
    },
    {
      icon: <ShieldCheck className='text-success size-4' />,
      title: t('Security & Access'),
      desc: t('AES-256-GCM encrypted upstream keys & RPM/TPM guardrails'),
    },
  ]

  return (
    <section className='relative z-10 px-4 py-20 sm:px-6 md:py-28'>
      <div className='mx-auto max-w-7xl'>
        {/* Section Heading */}
        <AnimateInView className='mb-12 flex flex-col gap-3 md:mb-16 md:flex-row md:items-end md:justify-between'>
          <div className='max-w-2xl'>
            <div className='text-primary mb-2 inline-flex items-center gap-2 font-mono text-xs font-semibold tracking-widest uppercase'>
              <span className='bg-warning inline-block h-[2px] w-5' />
              <span>{t('Core Features')}</span>
            </div>
            <h2 className='text-2xl font-bold tracking-tight sm:text-3xl md:text-4xl'>
              {t('Everything you need for AI API management')}
            </h2>
          </div>
          <p className='text-muted-foreground max-w-md text-sm leading-relaxed'>
            {t(
              'Built for global developers and enterprise teams demanding predictable latency, transparent billing, and zero vendor lock-in.'
            )}
          </p>
        </AnimateInView>

        {/* Scheme C Asymmetric Bento Grid */}
        <div className='grid grid-cols-1 gap-4 lg:grid-cols-12'>
          {/* Bento 01: Multi-Model Smart Routing (7 cols) */}
          <AnimateInView
            delay={40}
            animation='fade-up'
            className='border-border bg-card relative overflow-hidden rounded-[8px] border p-6 shadow-xs lg:col-span-7'
          >
            <div
              aria-hidden
              className='absolute inset-x-0 top-0 h-[2px]'
              style={{
                background:
                  'linear-gradient(90deg, #15338E 0%, #3B82F6 60%, #F59E0B 100%)',
              }}
            />
            <div className='flex items-start justify-between gap-3'>
              <div className='space-y-1.5'>
                <div className='text-primary inline-flex items-center gap-2 font-mono text-xs font-semibold'>
                  <Zap className='size-3.5' />
                  <span>01 · INTELLIGENT ROUTING</span>
                </div>
                <h3 className='text-lg font-semibold tracking-tight'>
                  {t('Lightning Fast')}
                </h3>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'Optimized network architecture ensures millisecond response times'
                  )}
                </p>
              </div>
              <span className='bg-primary/10 text-primary shrink-0 rounded px-2 py-0.5 font-mono text-[11px] font-semibold'>
                Auto Failover
              </span>
            </div>

            <div className='mt-5 space-y-2'>
              {ROUTING_CHANNELS.map((ch) => (
                <div
                  key={ch.name}
                  className='border-border/70 bg-background/70 flex flex-wrap items-center justify-between gap-2 rounded-[6px] border px-3.5 py-2.5 text-xs'
                >
                  <div className='flex items-center gap-2.5'>
                    <span className='bg-success size-2 rounded-full' />
                    <span className='font-semibold'>{ch.name}</span>
                  </div>
                  <div className='flex items-center gap-3 font-mono tabular-nums'>
                    <span className='text-muted-foreground'>{ch.latency}</span>
                    <span className='text-success font-semibold'>{ch.sla}</span>
                    <span className='bg-warning/15 text-warning-foreground dark:text-warning rounded px-1.5 py-0.5 text-[11px] font-semibold'>
                      {ch.ratio}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </AnimateInView>

          {/* Bento 02: Enterprise Team Seats Mode B (5 cols) */}
          <AnimateInView
            delay={110}
            animation='fade-up'
            className='stander-cobalt-grid relative overflow-hidden rounded-[8px] border border-blue-400/25 p-6 text-white shadow-sm lg:col-span-5'
            style={{
              background:
                'linear-gradient(150deg, #081330 0%, #10245e 60%, #173791 100%)',
            }}
          >
            <div className='flex items-start justify-between gap-3'>
              <div className='space-y-1.5'>
                <div className='inline-flex items-center gap-2 font-mono text-xs font-semibold text-amber-300'>
                  <Building2 className='size-3.5' />
                  <span>02 · ENTERPRISE MODE B</span>
                </div>
                <h3 className='text-lg font-semibold tracking-tight text-white'>
                  {t('Team Seats')}
                </h3>
                <p className='text-sm text-blue-100/80'>
                  {t(
                    'Admin + Seat workspace with pooled team quota, per-seat caps & Stripe seat scaling.'
                  )}
                </p>
              </div>
            </div>

            <div className='mt-5 space-y-3 rounded-[7px] border border-white/15 bg-white/[0.06] p-4'>
              <div className='flex items-center justify-between text-xs'>
                <span className='text-blue-100/80'>Pooled Team Quota</span>
                <span className='font-mono font-semibold text-white tabular-nums'>
                  12 / 15 Seats
                </span>
              </div>
              <div className='h-2 overflow-hidden rounded-full bg-white/10'>
                <div
                  className='h-full rounded-full'
                  style={{
                    width: '72%',
                    background:
                      'linear-gradient(90deg, #38BDF8 0%, #F59E0B 100%)',
                  }}
                />
              </div>
              <div className='flex items-center justify-between font-mono text-[11px] text-blue-200/80'>
                <span>Per-seat cycle cap</span>
                <span className='text-amber-300'>Stripe Proration</span>
              </div>
            </div>
          </AnimateInView>

          {/* Bento 03: Security & Key Vault (5 cols) */}
          <AnimateInView
            delay={180}
            animation='fade-up'
            className='border-border bg-card relative overflow-hidden rounded-[8px] border p-6 shadow-xs lg:col-span-5'
          >
            <div className='space-y-1.5'>
              <div className='text-success inline-flex items-center gap-2 font-mono text-xs font-semibold'>
                <Lock className='size-3.5' />
                <span>03 · BANK-GRADE VAULT</span>
              </div>
              <h3 className='text-lg font-semibold tracking-tight'>
                {t('Secure & Reliable')}
              </h3>
              <p className='text-muted-foreground text-sm'>
                {t(
                  'Enterprise-grade security with comprehensive permission management'
                )}
              </p>
            </div>

            <div className='mt-5 grid grid-cols-2 gap-2.5 font-mono text-xs'>
              <div className='border-border/70 bg-background/80 rounded-[6px] border p-3'>
                <div className='text-muted-foreground text-[10px] uppercase'>
                  Upstream Keys
                </div>
                <div className='text-primary mt-1 font-semibold'>
                  AES-256-GCM
                </div>
              </div>
              <div className='border-border/70 bg-background/80 rounded-[6px] border p-3'>
                <div className='text-muted-foreground text-[10px] uppercase'>
                  Rate Controls
                </div>
                <div className='text-foreground mt-1 font-semibold'>
                  RPM / TPM
                </div>
              </div>
              <div className='border-border/70 bg-background/80 rounded-[6px] border p-3'>
                <div className='text-muted-foreground text-[10px] uppercase'>
                  Auth &amp; SSO
                </div>
                <div className='text-foreground mt-1 font-semibold'>
                  Google OAuth
                </div>
              </div>
              <div className='border-border/70 bg-background/80 rounded-[6px] border p-3'>
                <div className='text-muted-foreground text-[10px] uppercase'>
                  Dispute Guard
                </div>
                <div className='text-success mt-1 font-semibold'>
                  Auto Freeze
                </div>
              </div>
            </div>
          </AnimateInView>

          {/* Bento 04: Dual-Ledger Billing & Telemetry (7 cols) */}
          <AnimateInView
            delay={250}
            animation='fade-up'
            className='border-border bg-card relative overflow-hidden rounded-[8px] border p-6 shadow-xs lg:col-span-7'
          >
            <div className='flex items-start justify-between gap-3'>
              <div className='space-y-1.5'>
                <div className='text-info inline-flex items-center gap-2 font-mono text-xs font-semibold'>
                  <Activity className='size-3.5' />
                  <span>04 · DUAL-LEDGER &amp; OBSERVABILITY</span>
                </div>
                <h3 className='text-lg font-semibold tracking-tight'>
                  {t('Global Coverage')}
                </h3>
                <p className='text-muted-foreground text-sm'>
                  {t('Multi-region deployment for stable global access')}
                </p>
              </div>
              <span className='bg-muted text-muted-foreground shrink-0 rounded px-2 py-0.5 font-mono text-[11px]'>
                ClickHouse Ready
              </span>
            </div>

            <div className='mt-5 grid grid-cols-1 gap-3 sm:grid-cols-3'>
              <div className='border-border/70 bg-background/80 rounded-[6px] border p-3.5'>
                <div className='text-muted-foreground flex items-center gap-1.5 text-[11px]'>
                  <Layers className='text-primary size-3.5' />
                  <span>Dual Ledger</span>
                </div>
                <div className='mt-1.5 font-mono text-sm font-bold'>
                  Bonus → Paid
                </div>
                <div className='text-muted-foreground mt-1 text-[11px]'>
                  Accrual revenue &amp; margin tracking
                </div>
              </div>
              <div className='border-border/70 bg-background/80 rounded-[6px] border p-3.5'>
                <div className='text-muted-foreground flex items-center gap-1.5 text-[11px]'>
                  <CreditCard className='text-warning size-3.5' />
                  <span>Stripe Tax</span>
                </div>
                <div className='mt-1.5 font-mono text-sm font-bold'>
                  PDF / VAT / EIN
                </div>
                <div className='text-muted-foreground mt-1 text-[11px]'>
                  Customer portal &amp; auto-recharge
                </div>
              </div>
              <div className='border-border/70 bg-background/80 rounded-[6px] border p-3.5'>
                <div className='text-muted-foreground flex items-center gap-1.5 text-[11px]'>
                  <Globe className='text-success size-3.5' />
                  <span>Prometheus</span>
                </div>
                <div className='mt-1.5 font-mono text-sm font-bold'>
                  /api/metrics
                </div>
                <div className='text-muted-foreground mt-1 text-[11px]'>
                  Per-channel SLA &amp; CSV export
                </div>
              </div>
            </div>
          </AnimateInView>
        </div>

        {/* Bottom 4-Column Capability Strip */}
        <div className='mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4'>
          {additionalFeatures.map((item, idx) => (
            <AnimateInView
              key={item.title}
              delay={idx * 60}
              animation='fade-up'
              className='border-border/80 bg-card/70 hover:border-primary/40 flex flex-col gap-2 rounded-[7px] border p-4 transition-colors'
            >
              <div className='bg-muted/80 flex size-8 items-center justify-center rounded-[6px]'>
                {item.icon}
              </div>
              <h4 className='text-sm font-semibold'>{item.title}</h4>
              <p className='text-muted-foreground text-xs leading-relaxed'>
                {item.desc}
              </p>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
