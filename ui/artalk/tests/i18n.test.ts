// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest'
import en from '@/i18n/en'
import { defineLocaleExternal } from '@/i18n/external'
import {
  external,
  findLocaleSet,
  hasLocaleSet,
  matchLocale,
  resolveExternalLocale,
  setLocale,
} from '@/i18n'
import zhCN from '@/i18n/zh-CN'

const available = ['en', 'zh-CN', ...external]
const win: Window & { ArtalkI18n?: Record<string, typeof en> } = window

afterEach(() => {
  delete win.ArtalkI18n
  setLocale('en')
})

describe('matchLocale', () => {
  it.each([
    ['en', 'en'],
    ['EN-us', 'en'],
    ['en-GB', 'en'],
    ['zh-CN', 'zh-CN'],
    ['zh_cn', 'zh-CN'],
    ['zh-Hans', 'zh-CN'],
    ['zh-Hans-CN', 'zh-CN'],
    ['zh-Hans-SG', 'zh-CN'],
    ['zh-TW', 'zh-TW'],
    ['zh_tw', 'zh-TW'],
    ['zh-Hant', 'zh-TW'],
    ['zh-Hant-TW', 'zh-TW'],
    ['zh-Hant-HK', 'zh-TW'],
    ['tr', 'tr'],
    ['tr-TR', 'tr'],
    ['tr_tr', 'tr'],
    ['ar-EG', 'ar'],
    ['ja-JP', 'ja'],
    ['pt', 'pt-PT'],
    ['pt-BR', 'pt-PT'],
    ['pt_PT', 'pt-PT'],
    ['zh', ''],
    ['de', ''],
    ['auto', ''],
    ['', ''],
    ['../en', ''],
    ['toString', ''],
  ])('%j -> %j', (tag, expected) => {
    expect(matchLocale(tag, available)).toBe(expected)
  })
})

describe('locale lookup and external bundle resolution', () => {
  it('recognizes bundled locales and BCP 47 variants without requesting external bundles', () => {
    for (const tag of ['en', 'en-US', 'en-GB', 'zh-CN', 'zh_cn', 'zh-Hans-CN', 'zh-Hans']) {
      expect(hasLocaleSet(tag)).toBe(true)
      expect(resolveExternalLocale(tag)).toBe('')
    }

    expect(findLocaleSet('zh-Hans-SG')).toBe(zhCN)
    expect(findLocaleSet('en-GB')).toBe(en)
  })

  it('resolves unloaded external bundles and stops resolving once registered', () => {
    expect(hasLocaleSet('tr-TR')).toBe(false)
    expect(resolveExternalLocale('tr-TR')).toBe('tr')
    expect(resolveExternalLocale('zh-Hant-HK')).toBe('zh-TW')
    expect(resolveExternalLocale('pt-BR')).toBe('pt-PT')
    expect(resolveExternalLocale('ar-EG')).toBe('ar')
    expect(resolveExternalLocale('de')).toBe('')
    expect(resolveExternalLocale('../en')).toBe('')

    const trLocale = { ...en, send: 'Gönder' }
    defineLocaleExternal('tr', trLocale, ['tr-TR'])

    expect(hasLocaleSet('tr')).toBe(true)
    expect(hasLocaleSet('tr-TR')).toBe(true)
    expect(resolveExternalLocale('tr-TR')).toBe('')
    expect(findLocaleSet('tr-TR')).toBe(trLocale)
    expect(findLocaleSet('tr_tr')).toBe(trLocale)
  })

  it('supports arbitrary custom external locale keys without prototype lookup hazards', () => {
    const custom = { ...en, send: 'Custom Send' }
    defineLocaleExternal('custom-lang', custom)

    expect(hasLocaleSet('custom-lang')).toBe(true)
    expect(resolveExternalLocale('custom-lang')).toBe('')
    expect(findLocaleSet('custom-lang')).toBe(custom)

    expect(hasLocaleSet('toString')).toBe(false)
    expect(hasLocaleSet('constructor')).toBe(false)
    expect(findLocaleSet('toString')).toBe(en)
  })

  it('handles SSR environments where window is undefined', () => {
    const originalWindow = globalThis.window
    Object.defineProperty(globalThis, 'window', { value: undefined, configurable: true })

    try {
      expect(findLocaleSet('en')).toBe(en)
      expect(findLocaleSet('zh-CN')).toBe(zhCN)
      expect(hasLocaleSet('en')).toBe(true)
      expect(hasLocaleSet('tr')).toBe(false)
      expect(resolveExternalLocale('tr')).toBe('tr')
    } finally {
      Object.defineProperty(globalThis, 'window', { value: originalWindow, configurable: true })
    }
  })
})
