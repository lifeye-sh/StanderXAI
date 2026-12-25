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
import { Link } from '@tanstack/react-router'
import {
  ArrowRight,
  BookOpen,
  CheckCircle2,
  Cpu,
  Globe2,
  Lock,
  Sparkles,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { useStatus } from '@/hooks/use-status'

import { HeroTerminalDemo } from '../hero-terminal-demo'

interface HeroProps {
  className?: string
  isAuthenticated?: boolean
}

const MODEL_FAMILIES = [
  { name: 'OpenAI', tag: 'GPT-4.1 · o3' },
  { name: 'Anthropic', tag: 'Claude 4' },
  { name: 'Google', tag: 'Gemini 2.5' },
  { name: 'DeepSeek', tag: 'R1 · V3' },
]

const COMPATIBLE_CLIENTS = [
  'OpenAI SDK',
  'Anthropic SDK',
  'Cursor',
  'Cherry Studio',
  'Cline',
]

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const docsUrl =
    (status?.docs_link as string | undefined) || 'https://docs.newapi.pro'

  const renderDocsButton = () => {
    const isExternal = docsUrl.startsWith('http')
    if (isExternal) {
      return (
        <Button
          variant='outline'
          className='group border-border bg-card/80 hover:border-primary/50 hover:bg-card inline-flex h-11 items-center gap-2 rounded-[7px] px-5 text-sm font-medium shadow-xs'
          render={
            <a href={docsUrl} target='_blank' rel='noopener noreferrer' />
          }
        >
          <BookOpen className='text-muted-foreground group-hover:text-primary size-4 transition-colors duration-200' />
          <span>{t('Docs')}</span>
        </Button>
      )
    }
    return (
      <Button
        variant='outline'
        className='group border-border bg-card/80 hover:border-primary/50 hover:bg-card inline-flex h-11 items-center gap-2 rounded-[7px] px-5 text-sm font-medium shadow-xs'
        render={<Link to={docsUrl} />}
      >
        <BookOpen className='text-muted-foreground group-hover:text-primary size-4 transition-colors duration-200' />
        <span>{t('Docs')}</span>
      </Button>
    )
  }

  return (
    <section className='relative z-10 overflow-hidden px-4 pt-24 pb-16 sm:px-6 md:pt-32 md:pb-24 lg:pt-36 lg:pb-28'>
      {/* Architectural Blueprint Grid */}
      <div
        aria-hidden
        className='pointer-events-none absolute inset-0 -z-10 bg-[linear-gradient(to_right,var(--border)_1px,transparent_1px),linear-gradient(to_bottom,var(--border)_1px,transparent_1px)] [mask-image:radial-gradient(ellipse_75%_65%_at_50%_20%,black_30%,transparent_100%)] bg-[size:44px_44px] opacity-45 dark:opacity-20'
      />
      {/* STANDER Cobalt & Signal Amber Atmospheric Glows */}
      <div
        aria-hidden
        className='pointer-events-none absolute inset-0 -z-10 opacity-35 dark:opacity-25'
        style={{
          background: [
            'radial-gradient(ellipse 52% 45% at 15% 18%, oklch(0.39 0.155 264 / 38%) 0%, transparent 72%)',
            'radial-gradient(ellipse 46% 42% at 84% 16%, oklch(0.67 0.155 234 / 30%) 0%, transparent 70%)',
            'radial-gradient(ellipse 38% 34% at 62% 85%, oklch(0.755 0.172 72 / 26%) 0%, transparent 72%)',
          ].join(', '),
        }}
      />

      <div className='mx-auto grid max-w-7xl grid-cols-1 items-center gap-12 lg:grid-cols-12 lg:gap-10'>
        {/* Left Column: Positioning, CTAs & Ecosystem */}
        <div className='flex flex-col items-start text-left lg:col-span-6'>
          {/* Telemetry Eyebrow Pill */}
          <div
            className='landing-animate-fade-up border-primary/20 bg-card/90 text-primary mb-6 inline-flex items-center gap-2 rounded-full border px-3.5 py-1.5 text-xs font-medium opacity-0 shadow-xs backdrop-blur-sm'
            style={{ animationDelay: '0ms' }}
          >
            <span className='relative flex size-2'>
              <span className='bg-warning absolute inline-flex h-full w-full animate-ping rounded-full opacity-75' />
              <span className='bg-warning relative inline-flex size-2 rounded-full' />
            </span>
            <span className='font-mono text-[11px] font-semibold tracking-wider uppercase'>
              GLOBAL LLM INFRASTRUCTURE
            </span>
            <span className='text-border'>|</span>
            <span className='text-muted-foreground text-[11px]'>
              {t('AI Application Infrastructure Foundation')}
            </span>
          </div>

          <h1
            className='landing-animate-fade-up text-[clamp(2.35rem,4.6vw,3.6rem)] leading-[1.1] font-bold tracking-tight opacity-0'
            style={{ animationDelay: '60ms' }}
          >
            {t('Unified API Gateway for')}
            <br />
            <span className='bg-gradient-to-r from-[#15338E] via-[#2563EB] to-[#F59E0B] bg-clip-text text-transparent dark:from-[#60A5FA] dark:via-[#38BDF8] dark:to-[#FBBF24]'>
              {t('Vast Range of AI Models')}
            </span>
          </h1>

          <p
            className='landing-animate-fade-up text-muted-foreground mt-5 max-w-xl text-base leading-relaxed opacity-0'
            style={{ animationDelay: '120ms' }}
          >
            {t(
              'Access a vast selection of models via a standard, unified API protocol. Power AI applications, manage digital assets, and connect the Future.'
            )}
          </p>

          {/* Primary Actions */}
          <div
            className='landing-animate-fade-up mt-8 flex flex-wrap items-center gap-3 opacity-0'
            style={{ animationDelay: '180ms' }}
          >
            {props.isAuthenticated ? (
              <>
                <Button
                  className='group h-11 rounded-[7px] px-6 text-sm font-semibold shadow-[0_6px_20px_-6px_rgba(24,56,153,0.55)]'
                  render={<Link to='/dashboard' />}
                >
                  {t('Go to Dashboard')}
                  <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
                </Button>
                <Button
                  variant='outline'
                  className='border-border bg-card/80 hover:border-primary/50 hover:bg-card h-11 rounded-[7px] px-5 text-sm font-medium shadow-xs'
                  render={<Link to='/pricing' />}
                >
                  {t('View Pricing')}
                </Button>
                {renderDocsButton()}
              </>
            ) : (
              <>
                <Button
                  className='group h-11 rounded-[7px] px-6 text-sm font-semibold shadow-[0_6px_20px_-6px_rgba(24,56,153,0.55)]'
                  render={<Link to='/sign-up' />}
                >
                  {t('Get Started')}
                  <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
                </Button>
                <Button
                  variant='outline'
                  className='border-border bg-card/80 hover:border-primary/50 hover:bg-card h-11 rounded-[7px] px-5 text-sm font-medium shadow-xs'
                  render={<Link to='/pricing' />}
                >
                  {t('View Pricing')}
                </Button>
                {renderDocsButton()}
              </>
            )}
          </div>

          {/* Enterprise Trust Micro-Signals */}
          <div
            className='landing-animate-fade-up text-muted-foreground mt-6 flex flex-wrap items-center gap-x-5 gap-y-2 text-xs opacity-0'
            style={{ animationDelay: '220ms' }}
          >
            <span className='inline-flex items-center gap-1.5'>
              <CheckCircle2 className='text-success size-3.5' />
              <span>OpenAI · Claude · Gemini</span>
            </span>
            <span className='inline-flex items-center gap-1.5'>
              <Lock className='text-primary size-3.5' />
              <span>AES-256-GCM Key Vault</span>
            </span>
            <span className='inline-flex items-center gap-1.5'>
              <Globe2 className='text-warning size-3.5' />
              <span>Stripe Billing &amp; Teams</span>
            </span>
          </div>

          {/* Model Providers & Compatible SDKs Grid */}
          <div
            className='landing-animate-fade-up border-border/80 bg-card/75 mt-8 w-full max-w-xl rounded-[8px] border p-4 opacity-0 shadow-xs backdrop-blur-sm'
            style={{ animationDelay: '260ms' }}
          >
            <div className='mb-3 flex items-center justify-between'>
              <span className='text-muted-foreground inline-flex items-center gap-1.5 font-mono text-[11px] font-semibold tracking-wider uppercase'>
                <Cpu className='text-primary size-3.5' />
                {t('Multi-protocol Compatible')}
              </span>
              <span className='text-success font-mono text-[11px] font-medium'>
                ● 4 Protocols Ready
              </span>
            </div>
            <div className='grid grid-cols-2 gap-2 sm:grid-cols-4'>
              {MODEL_FAMILIES.map((item) => (
                <div
                  key={item.name}
                  className='border-border/70 bg-background/80 hover:border-primary/40 rounded-[6px] border px-2.5 py-2 transition-colors'
                >
                  <div className='text-foreground text-xs font-semibold'>
                    {item.name}
                  </div>
                  <div className='text-muted-foreground mt-0.5 font-mono text-[10px]'>
                    {item.tag}
                  </div>
                </div>
              ))}
            </div>
            <div className='border-border/60 text-muted-foreground mt-3 flex flex-wrap items-center gap-1.5 border-t pt-2.5 text-[11px]'>
              <Sparkles className='text-warning size-3 shrink-0' />
              <span className='mr-1 font-medium'>
                {t('Supported Applications')}:
              </span>
              {COMPATIBLE_CLIENTS.map((client) => (
                <span
                  key={client}
                  className='bg-muted/80 text-foreground/80 rounded px-1.5 py-0.5 font-mono text-[10px]'
                >
                  {client}
                </span>
              ))}
            </div>
          </div>
        </div>

        {/* Right Column: Scheme C Royal Navy Command Console Frame */}
        <div
          className='landing-animate-fade-up flex w-full flex-col opacity-0 lg:col-span-6'
          style={{ animationDelay: '300ms' }}
        >
          <div
            className='stander-cobalt-grid relative overflow-hidden rounded-[10px] border border-blue-400/25 p-3 shadow-[0_24px_60px_-18px_rgba(8,19,48,0.55)] sm:p-4'
            style={{
              background:
                'linear-gradient(150deg, #07122e 0%, #0d2057 55%, #142f7a 100%)',
            }}
          >
            {/* Cobalt-to-Amber Signature Top Glow Hairline */}
            <div
              aria-hidden
              className='absolute inset-x-0 top-0 h-[2px]'
              style={{
                background:
                  'linear-gradient(90deg, #15338E 0%, #38BDF8 55%, #F59E0B 100%)',
              }}
            />

            {/* Live Edge Telemetry Strip */}
            <div className='mb-3 flex flex-wrap items-center justify-between gap-2 px-1 text-[11px] font-mono text-blue-100/80'>
              <div className='flex items-center gap-2'>
                <span className='inline-flex items-center gap-1.5 rounded bg-emerald-500/15 px-2 py-0.5 text-emerald-300'>
                  <span className='size-1.5 rounded-full bg-emerald-400' />
                  EDGE LIVE
                </span>
                <span className='text-blue-200/75'>US-E · EU-W · AP-SG</span>
              </div>
              <div className='flex items-center gap-3 text-blue-200/75'>
                <span>SLA 99.95%</span>
                <span className='text-amber-300'>TTFT ~240ms</span>
              </div>
            </div>

            {/* Interactive Multi-Protocol Terminal Demo */}
            <HeroTerminalDemo className='w-full max-w-none' />

            {/* Bottom Protocol Status Footer */}
            <div className='mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-white/10 px-1 pt-2.5 font-mono text-[10px] text-blue-200/70'>
              <span>AUTO FAILOVER · PROMPT CACHE · RPM/TPM GUARD</span>
              <span className='text-amber-300/90'>STANDER XAI ROUTER v2</span>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
