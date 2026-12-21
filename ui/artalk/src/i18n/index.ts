import * as Utils from '../lib/utils'
import { loadScript } from '../lib/script'
import en, { I18n, I18nKeys } from './en'
import zhCN from './zh-CN'
import { GLOBAL_LOCALES_KEY } from './external'

export type * from './en'

// @note the key of language is followed by `ISO 639`
// https://en.wikipedia.org/wiki/ISO_639
// https://datatracker.ietf.org/doc/html/rfc5646#section-2.1
export const internal: Record<string, I18n> = {
  en,
  'en-US': en,
  'zh-CN': zhCN,
}

/**
 * External locales shipped as `dist/i18n/<locale>.js`.
 */
export const external = ['ar', 'fr', 'ja', 'ko', 'pt-PT', 'ru', 'tr', 'zh-TW'] as const

const SCRIPT_FALLBACKS: Record<string, string> = {
  'zh-Hans': 'zh-CN',
  'zh-Hant': 'zh-TW',
}

const LOCALE_ALIASES: Record<string, string> = {
  pt: 'pt-PT',
  'pt-BR': 'pt-PT',
}

/**
 * Match a BCP 47 language tag against a list of available locale keys.
 * Supports case/underscore normalization, optional script subtags
 * (e.g. `zh-Hans-CN` -> `zh-CN`, `zh-Hant` -> `zh-TW`), language fallback
 * (e.g. `tr-TR` -> `tr`, `en-GB` -> `en`), and explicit regional aliases
 * (e.g. `pt` / `pt-BR` -> `pt-PT`).
 */
export function matchLocale(tag: string, available: readonly string[]): string {
  const m = /^([a-z]{2,3})(?:[-_]([a-z]{4}))?(?:[-_]([a-z]{2}))?$/i.exec(tag.trim())
  if (!m) return ''

  const lang = m[1].toLowerCase()
  const script = m[2] ? m[2][0].toUpperCase() + m[2].slice(1).toLowerCase() : ''
  const region = m[3] ? m[3].toUpperCase() : ''

  if (script) {
    const fallback = SCRIPT_FALLBACKS[`${lang}-${script}`]
    if (fallback && available.includes(fallback)) return fallback
  }

  if (region) {
    const full = `${lang}-${region}`
    if (available.includes(full)) return full
    const alias = LOCALE_ALIASES[full]
    if (alias && available.includes(alias)) return alias
  }

  if (available.includes(lang)) return lang

  const langAlias = LOCALE_ALIASES[lang]
  if (langAlias && available.includes(langAlias)) return langAlias

  return ''
}

function findLoadedLocaleSet(lang: string): I18n | null {
  const trimmed = lang.trim()
  if (!trimmed) return null

  const externals = typeof window !== 'undefined' ? window[GLOBAL_LOCALES_KEY] : undefined
  if (externals && Object.prototype.hasOwnProperty.call(externals, trimmed) && externals[trimmed]) {
    return externals[trimmed]
  }

  if (Object.prototype.hasOwnProperty.call(internal, trimmed)) {
    return internal[trimmed]
  }

  const matchedInternal = matchLocale(trimmed, Object.keys(internal))
  if (matchedInternal) return internal[matchedInternal]

  if (externals) {
    const matchedExternal = matchLocale(trimmed, Object.keys(externals))
    if (matchedExternal && externals[matchedExternal]) return externals[matchedExternal]
  }

  return null
}

/**
 * Check whether a locale dictionary is already available (bundled or registered externally).
 */
export function hasLocaleSet(lang: string): boolean {
  return findLoadedLocaleSet(lang) !== null
}

/**
 * Resolve the external locale bundle name to download (`dist/i18n/<name>.js`),
 * or an empty string if the locale is already available or has no external bundle.
 */
export function resolveExternalLocale(lang: string): string {
  if (hasLocaleSet(lang)) return ''
  return matchLocale(lang, external)
}

/**
 * Ensure the external locale script for a configured locale is loaded.
 */
export async function loadExternalLocale(locale: I18n | string, apiBase: string): Promise<boolean> {
  if (typeof locale !== 'string') return true
  const extLocale = resolveExternalLocale(locale)
  if (!extLocale) return hasLocaleSet(locale)
  const loaded = await loadScript(`dist/i18n/${extLocale}.js`, apiBase)
  return loaded && hasLocaleSet(locale)
}

/**
 * find a locale object by language name
 */
export function findLocaleSet(lang: string): I18n {
  return findLoadedLocaleSet(lang) || internal.en
}

/**
 * System locale setting
 */
let LocaleConf: I18n | string = 'en'
let LocaleDict: I18n = findLocaleSet(LocaleConf) // en by default

/**
 * Set system locale
 */
export function setLocale(locale: I18n | string) {
  if (typeof locale !== 'string' && locale === LocaleConf) return
  LocaleConf = locale
  LocaleDict = typeof locale === 'string' ? findLocaleSet(locale) : locale
}

/**
 * Get an i18n message by key
 */
export function t(key: I18nKeys, args: { [key: string]: string } = {}) {
  let value = LocaleDict?.[key]
  if (LocaleConf && typeof LocaleConf === 'object' && !(key in LocaleConf)) {
    value = en[key]
  }
  const str = typeof value === 'string' && value ? value : key
  return Utils.htmlEncode(str.replace(/\{\s*(\w+?)\s*\}/g, (_, token) => args[token] || ''))
}

export default t
