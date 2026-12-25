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
import { BarChart3, KeyRound, Zap } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'

export function HowItWorks() {
  const { t } = useTranslation()

  const steps = [
    {
      num: '01',
      title: t('Configure'),
      desc: t(
        'Add your API keys, set up channels and configure access permissions'
      ),
      snippet: 'sk-stander-xai-•••••••• · RPM/TPM Ready',
      icon: <KeyRound className='text-primary size-5' strokeWidth={1.75} />,
    },
    {
      num: '02',
      title: t('Connect'),
      desc: t(
        'Connect through OpenAI, Claude, Gemini, and other compatible API routes'
      ),
      snippet: 'baseURL: "https://api.standerxai.com/v1"',
      icon: <Zap className='text-warning size-5' strokeWidth={1.75} />,
    },
    {
      num: '03',
      title: t('Monitor'),
      desc: t('Track usage, costs and performance with real-time analytics'),
      snippet: 'TTFT · Dual-Ledger · Margin CSV',
      icon: <BarChart3 className='text-info size-5' strokeWidth={1.75} />,
    },
  ]

  return (
    <section className='border-border/70 bg-muted/25 relative z-10 border-t px-4 py-20 sm:px-6 md:py-28'>
      <div className='mx-auto max-w-7xl'>
        <AnimateInView className='mb-14 text-center md:mb-16'>
          <div className='text-primary mb-2 inline-flex items-center gap-2 font-mono text-xs font-semibold tracking-widest uppercase'>
            <span className='bg-warning inline-block h-[2px] w-4' />
            <span>{t('How It Works')}</span>
            <span className='bg-warning inline-block h-[2px] w-4' />
          </div>
          <h2 className='text-2xl font-bold tracking-tight sm:text-3xl md:text-4xl'>
            {t('Three steps to get started')}
          </h2>
        </AnimateInView>

        <div className='relative grid gap-6 md:grid-cols-3'>
          {/* Desktop Connecting Rail */}
          <div
            aria-hidden
            className='pointer-events-none absolute top-10 right-[16%] left-[16%] hidden h-[2px] md:block'
            style={{
              background:
                'linear-gradient(90deg, rgba(24,56,153,0.35), rgba(59,130,246,0.55), rgba(245,158,11,0.55))',
            }}
          />

          {steps.map((step, i) => (
            <AnimateInView
              key={step.num}
              delay={i * 120}
              animation='fade-up'
              className='border-border bg-card hover:border-primary/45 relative flex flex-col rounded-[8px] border p-6 shadow-xs transition-all duration-200 hover:-translate-y-0.5'
            >
              <div className='mb-5 flex items-center justify-between'>
                <div className='border-border bg-background flex size-11 items-center justify-center rounded-[7px] border shadow-xs'>
                  {step.icon}
                </div>
                <span className='rounded bg-[#0B1A45] px-2.5 py-1 font-mono text-xs font-bold text-amber-300'>
                  STEP {step.num}
                </span>
              </div>
              <h3 className='text-base font-semibold tracking-tight'>
                {step.title}
              </h3>
              <p className='text-muted-foreground mt-2 flex-1 text-sm leading-relaxed'>
                {step.desc}
              </p>
              <div className='border-border/70 bg-muted/60 text-foreground/80 mt-5 rounded-[6px] border px-3 py-2 font-mono text-[11px]'>
                {step.snippet}
              </div>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
