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
import { ArrowRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { Button } from '@/components/ui/button'

interface CTAProps {
  className?: string
  isAuthenticated?: boolean
}

export function CTA(props: CTAProps) {
  const { t } = useTranslation()

  return (
    <section className='relative z-10 px-4 py-16 sm:px-6 md:py-24'>
      <AnimateInView animation='scale-in' className='mx-auto max-w-7xl'>
        <div
          className='stander-cobalt-grid relative overflow-hidden rounded-[10px] border border-blue-400/25 px-6 py-14 text-center text-white shadow-[0_24px_60px_-20px_rgba(8,19,48,0.55)] sm:px-12 md:py-20'
          style={{
            background:
              'linear-gradient(125deg, #07122e 0%, #0f245d 52%, #183899 100%)',
          }}
        >
          <div
            aria-hidden
            className='pointer-events-none absolute inset-0'
            style={{
              background:
                'radial-gradient(circle at 20% 20%, rgba(59,130,246,0.32), transparent 46%), radial-gradient(circle at 82% 82%, rgba(245,158,11,0.24), transparent 44%)',
            }}
          />
          <div
            aria-hidden
            className='absolute inset-x-0 top-0 h-[2px]'
            style={{
              background:
                'linear-gradient(90deg, transparent, #38BDF8 35%, #F59E0B 65%, transparent)',
            }}
          />

          <div className='relative z-10 mx-auto max-w-2xl'>
            <div className='mb-4 inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-3 py-1 font-mono text-[11px] font-semibold tracking-wider text-amber-300 uppercase'>
              <span className='size-1.5 rounded-full bg-amber-400' />
              <span>READY FOR PRODUCTION SCALE</span>
            </div>

            <h2 className='text-2xl leading-tight font-bold tracking-tight text-white sm:text-3xl md:text-4xl'>
              {t('Ready to simplify')}{' '}
              <span className='bg-gradient-to-r from-sky-300 via-blue-200 to-amber-300 bg-clip-text text-transparent'>
                {t('your AI integration?')}
              </span>
            </h2>
            <p className='mx-auto mt-4 max-w-lg text-sm leading-relaxed text-blue-100/80 md:text-base'>
              {t(
                'Deploy your own gateway and start routing requests through your configured upstream services.'
              )}
            </p>

            <div className='mt-8 flex flex-wrap items-center justify-center gap-3'>
              {props.isAuthenticated ? (
                <Button
                  className='group h-11 rounded-[7px] bg-white px-6 text-sm font-semibold text-[#0B1A45] shadow-md hover:bg-blue-50'
                  render={<Link to='/dashboard' />}
                >
                  {t('Go to Dashboard')}
                  <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
                </Button>
              ) : (
                <Button
                  className='group h-11 rounded-[7px] bg-white px-6 text-sm font-semibold text-[#0B1A45] shadow-md hover:bg-blue-50'
                  render={<Link to='/sign-up' />}
                >
                  {t('Get Started')}
                  <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
                </Button>
              )}
              <Button
                variant='outline'
                className='h-11 rounded-[7px] border-white/25 bg-white/10 px-6 text-sm font-medium text-white hover:bg-white/15 hover:text-white'
                render={<Link to='/pricing' />}
              >
                {t('View Pricing')}
              </Button>
            </div>
          </div>
        </div>
      </AnimateInView>
    </section>
  )
}
