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
import i18next from 'i18next'
import { describe, expect, test, vi } from 'vitest'

import {
  createLazyLocaleBackend,
  LOCALE_LOADERS,
  resolveLocaleLoaderKey,
} from '../loaders'
import type { InterfaceLanguageCode } from '../languages'

function createSpiedLoaders() {
  const calls: InterfaceLanguageCode[] = []
  const loaders = Object.fromEntries(
    (Object.keys(LOCALE_LOADERS) as InterfaceLanguageCode[]).map((code) => [
      code,
      vi.fn(async () => {
        calls.push(code)
        return {
          default: {
            translation: {
              Greeting: `hello-${code}`,
            },
          },
        }
      }),
    ])
  ) as Record<
    InterfaceLanguageCode,
    ReturnType<
      typeof vi.fn<
        () => Promise<{ default: { translation: Record<string, string> } }>
      >
    >
  >
  return { calls, loaders }
}

describe('lazy i18n locale loading', () => {
  test('loads only the active locale when initialized with zhCN', async () => {
    const { calls, loaders } = createSpiedLoaders()
    const instance = i18next.createInstance()

    await instance.use(createLazyLocaleBackend(loaders)).init({
      lng: 'zhCN',
      fallbackLng: (code) =>
        resolveLocaleLoaderKey(code) ? [] : ['en'],
      supportedLngs: Object.keys(loaders),
      load: 'currentOnly',
    })

    expect(calls).toEqual(['zhCN'])
    expect(instance.t('Greeting')).toBe('hello-zhCN')
  })

  test('loads target locale on demand when switching languages', async () => {
    const { calls, loaders } = createSpiedLoaders()
    const instance = i18next.createInstance()

    await instance.use(createLazyLocaleBackend(loaders)).init({
      lng: 'en',
      fallbackLng: (code) =>
        resolveLocaleLoaderKey(code) ? [] : ['en'],
      supportedLngs: Object.keys(loaders),
      load: 'currentOnly',
    })

    expect(calls).toEqual(['en'])
    await instance.changeLanguage('ja')
    expect(calls).toEqual(['en', 'ja'])
    expect(instance.t('Greeting')).toBe('hello-ja')
  })

  test('falls back to en for unsupported language codes', async () => {
    const { calls, loaders } = createSpiedLoaders()
    const instance = i18next.createInstance()

    await instance.use(createLazyLocaleBackend(loaders)).init({
      lng: 'de-DE',
      fallbackLng: (code) =>
        resolveLocaleLoaderKey(code) ? [] : ['en'],
      supportedLngs: Object.keys(loaders),
      load: 'currentOnly',
    })

    expect(calls).toEqual(['en'])
    expect(instance.t('Greeting')).toBe('hello-en')
  })
})
