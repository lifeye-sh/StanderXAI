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
import type { BackendModule } from 'i18next'

import {
  convertDetectedLanguage,
  type InterfaceLanguageCode,
} from './languages'

export type LocaleResource = { translation: Record<string, string> }
export type LocaleModule = { default: LocaleResource }

export const LOCALE_LOADERS: Record<
  InterfaceLanguageCode,
  () => Promise<LocaleModule>
> = {
  en: () => import(/* webpackChunkName: "locale-en" */ './locales/en.json'),
  zhCN: () => import(/* webpackChunkName: "locale-zhCN" */ './locales/zh.json'),
  fr: () => import(/* webpackChunkName: "locale-fr" */ './locales/fr.json'),
  ru: () => import(/* webpackChunkName: "locale-ru" */ './locales/ru.json'),
  ja: () => import(/* webpackChunkName: "locale-ja" */ './locales/ja.json'),
  vi: () => import(/* webpackChunkName: "locale-vi" */ './locales/vi.json'),
  zhTW: () =>
    import(/* webpackChunkName: "locale-zhTW" */ './locales/zh-TW.json'),
}

export const SUPPORTED_LANGUAGES = Object.keys(
  LOCALE_LOADERS
) as InterfaceLanguageCode[]

export function resolveLocaleLoaderKey(
  code?: string
): InterfaceLanguageCode | null {
  if (!code) return null
  if (code in LOCALE_LOADERS) return code as InterfaceLanguageCode
  const mapped = convertDetectedLanguage(code)
  if (mapped in LOCALE_LOADERS) return mapped as InterfaceLanguageCode
  const base = mapped.split('-')[0]
  if (base in LOCALE_LOADERS) return base as InterfaceLanguageCode
  return null
}

/**
 * Custom i18next backend that dynamically imports each locale JSON as its own
 * async chunk so the initial `index.js` bundle does not ship all 7 languages.
 */
export function createLazyLocaleBackend(
  loaders: Record<InterfaceLanguageCode, () => Promise<LocaleModule>> = LOCALE_LOADERS
): BackendModule {
  return {
    type: 'backend',
    init() {
      // No runtime configuration required.
    },
    read(language, namespace, callback) {
      const key = resolveLocaleLoaderKey(language) ?? 'en'
      void (async () => {
        try {
          const mod = await loaders[key]()
          const bundle = mod.default as Record<string, Record<string, string>>
          callback(null, bundle[namespace] ?? bundle.translation ?? {})
        } catch (error: unknown) {
          callback(
            error instanceof Error ? error : new Error(String(error)),
            null
          )
        }
      })()
    },
  }
}
