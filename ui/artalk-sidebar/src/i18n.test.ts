// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'
import { availableLocales, setupI18n } from './i18n'

describe('availableLocales', () => {
  it('lists the bundled and the on-demand locales', () => {
    expect(availableLocales[0]).toBe('en')
    expect(availableLocales).toEqual(expect.arrayContaining(['tr', 'zh-CN', 'zh-TW']))
    expect(availableLocales.every((l) => /^[a-z]+(-[A-Z]+)?$/.test(l))).toBe(true)
  })
})

describe('setupI18n', () => {
  it('normalizes BCP 47 locale tags and falls back to en for unsupported tags', async () => {
    const { i18n, setLocale } = setupI18n()

    await setLocale('tr-TR')
    expect(i18n.global.locale.value).toBe('tr')
    expect(document.documentElement.lang).toBe('tr')

    await setLocale('zh-Hans-CN')
    expect(i18n.global.locale.value).toBe('zh-CN')
    expect(document.documentElement.lang).toBe('zh-CN')

    await setLocale('unsupported-tag')
    expect(i18n.global.locale.value).toBe('en')
    expect(document.documentElement.lang).toBe('en')
  })
})
