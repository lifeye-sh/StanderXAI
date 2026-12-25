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
import { useTranslation } from 'react-i18next'

import { Skeleton } from '@/components/ui/skeleton'
import { useSystemConfig } from '@/hooks/use-system-config'

type AuthLayoutProps = {
  children: React.ReactNode
}

export function AuthLayout({ children }: AuthLayoutProps) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()

  return (
    <div className='bg-background relative grid min-h-svh max-w-none lg:grid-cols-12'>
      {/* Left Royal Navy Command Showcase (Scheme C) */}
      <div
        className='stander-cobalt-grid relative hidden flex-col justify-between overflow-hidden p-10 text-white lg:col-span-5 lg:flex xl:p-12'
        style={{
          background:
            'linear-gradient(155deg, #07122e 0%, #0f245d 52%, #183899 100%)',
        }}
      >
        <div
          aria-hidden='true'
          className='pointer-events-none absolute inset-0'
          style={{
            background:
              'radial-gradient(circle at 18% 18%, rgba(59,130,246,0.28), transparent 46%), radial-gradient(circle at 86% 84%, rgba(245,158,11,0.22), transparent 42%)',
          }}
        />
        <Link
          to='/'
          className='relative z-10 inline-flex w-fit items-center gap-3 transition-opacity hover:opacity-90'
        >
          <div className='flex size-9 items-center justify-center rounded-lg bg-white p-1.5 shadow-lg'>
            {loading ? (
              <Skeleton className='size-6' />
            ) : (
              <img
                src={logo}
                alt={systemName}
                className='size-full object-contain'
              />
            )}
          </div>
          {loading ? (
            <Skeleton className='h-6 w-28 bg-white/20' />
          ) : (
            <span className='text-xl font-bold tracking-tight text-white'>
              {systemName}
            </span>
          )}
        </Link>

        <div className='relative z-10 max-w-md space-y-5'>
          <div className='inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-3 py-1 font-mono text-xs text-amber-300'>
            <span className='size-1.5 rounded-full bg-amber-400' />
            <span>GLOBAL MULTI-LLM GATEWAY</span>
          </div>
          <h2 className='text-3xl leading-tight font-bold tracking-tight text-white'>
            {t('AI Application Infrastructure Foundation')}
          </h2>
          <p className='text-sm leading-relaxed text-blue-100/80'>
            {t(
              'Access a vast selection of models via a standard, unified API protocol. Power AI applications, manage digital assets, and connect the Future.'
            )}
          </p>
          <div className='grid grid-cols-3 gap-3 pt-2'>
            <div className='rounded-md border border-white/15 bg-white/8 px-3 py-2.5'>
              <div className='font-mono text-base font-bold text-white'>
                99.95%
              </div>
              <div className='text-[11px] text-blue-200/80'>Routing SLA</div>
            </div>
            <div className='rounded-md border border-white/15 bg-white/8 px-3 py-2.5'>
              <div className='font-mono text-base font-bold text-amber-300'>
                AES-256
              </div>
              <div className='text-[11px] text-blue-200/80'>Key Vault</div>
            </div>
            <div className='rounded-md border border-white/15 bg-white/8 px-3 py-2.5'>
              <div className='font-mono text-base font-bold text-sky-300'>
                Dual
              </div>
              <div className='text-[11px] text-blue-200/80'>Ledger Billing</div>
            </div>
          </div>
        </div>

        <div className='relative z-10 flex items-center justify-between border-t border-white/15 pt-4 font-mono text-xs text-blue-200/70'>
          <span>OpenAI · Anthropic · Gemini</span>
          <span>Stripe · Mode B Seats</span>
        </div>
      </div>

      {/* Right Workspace Form Panel */}
      <div className='relative flex flex-col justify-center px-4 py-8 sm:px-8 lg:col-span-7'>
        <Link
          to='/'
          className='absolute top-5 left-5 z-10 flex items-center gap-2.5 transition-opacity hover:opacity-85 lg:hidden'
        >
          <div className='flex size-8 items-center justify-center rounded-md dark:bg-white/95 dark:p-1'>
            {loading ? (
              <Skeleton className='size-7 rounded-md' />
            ) : (
              <img
                src={logo}
                alt={systemName}
                className='size-full object-contain'
              />
            )}
          </div>
          {loading ? (
            <Skeleton className='h-5 w-24' />
          ) : (
            <h1 className='text-lg font-semibold'>{systemName}</h1>
          )}
        </Link>

        <div className='mx-auto flex w-full max-w-[440px] flex-col justify-center space-y-2 pt-12 lg:pt-0'>
          {children}
        </div>
      </div>
    </div>
  )
}
