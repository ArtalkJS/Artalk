const STORAGE_KEY = 'atk_sidebar_forced_locale'

const SCRIPT_FALLBACKS: Record<string, string> = {
  'zh-Hans': 'zh-CN',
  'zh-Hant': 'zh-TW',
}

const LOCALE_ALIASES: Record<string, string> = {
  pt: 'pt-PT',
  'pt-BR': 'pt-PT',
}

/**
 * Match a language tag against the available locales.
 *
 * e.g. `tr-TR` -> `tr`, `zh-tw` -> `zh-TW`, `zh-Hans-CN` -> `zh-CN`, `pt-BR` -> `pt-PT`
 *
 * @returns The matched locale, or an empty string if there is no match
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

/**
 * Resolve the locale forced by the parent page through the `locale` URL param.
 *
 * The URL params are cleared after boot, so the locale is kept in sessionStorage
 * to survive a reload of the sidebar. An empty, `auto`, or unknown value forces
 * nothing, so the sidebar keeps following the backend locale.
 *
 * @param param - The `locale` URL param, `null` to restore the locale kept in sessionStorage
 * @returns The forced locale, or an empty string if there is none
 */
export function resolveForcedLocale(
  param: string | null,
  available: readonly string[],
  storage: Storage | null = getSessionStorage(),
): string {
  if (param === null) {
    // reloaded after the URL params were cleared
    return matchLocale(safely(() => storage?.getItem(STORAGE_KEY)) || '', available)
  }

  const locale = matchLocale(param, available)
  safely(() => (locale ? storage?.setItem(STORAGE_KEY, locale) : storage?.removeItem(STORAGE_KEY)))
  return locale
}

function getSessionStorage() {
  // throws when the storage is blocked, e.g. third-party iframe storage disabled
  return safely(() => window.sessionStorage) || null
}

function safely<T>(fn: () => T): T | undefined {
  try {
    return fn()
  } catch {
    return undefined
  }
}
