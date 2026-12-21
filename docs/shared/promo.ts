import './promo.css'
import { showDisplayAd } from './adsense'

export type PromoSlot = 'docs-aside' | 'docs-footer' | 'landing-footer'

export type PromoPriority = 'primary' | 'fallback'

export interface PromoItem {
  href: string
  /** Target languages, e.g. ['zh-CN'], ['zh-TW'], ['en']; omit to match all languages */
  langs?: readonly string[]
  /** Target slots; omit to match all slots */
  slots?: readonly PromoSlot[]
  /** 'primary' (default): overrides Google Ads; 'fallback': shown only if Google Ads fails or is unfilled */
  priority?: PromoPriority
  brand: string
  tag?: string
  title: string
  desc: string
  cta: string
  /** Image URL/path (starts with /, http, data:) or short text/emoji mark (e.g. 'W') */
  icon?: string
  /** Dark-mode image URL/path when `icon` is an image */
  iconDark?: string
  accent?: string
}

/**
 * Append a new object here to add a promo — no component or layout changes needed.
 */
export const PROMOS: readonly PromoItem[] = [
  {
    href: 'https://bewild.ai/?code=GKV2HBSP',
    langs: ['zh-CN'],
    priority: 'primary',
    brand: 'WildAI',
    tag: '微信支付',
    title: 'ChatGPT / Gemini 会员订阅',
    desc: '自有账号开通与 Codex 充值，无需密码，失败全额退款',
    cta: '查看方案',
    icon: 'W',
    accent: '#3189ef',
  },
]

function normalizeLang(lang: string | undefined): string {
  const s = (lang ?? '').trim().replace(/_/g, '-').toLowerCase()
  if (s === 'zh' || s.startsWith('zh-')) {
    return /-(tw|hk|mo|hant)\b/.test(s) ? 'zh-tw' : 'zh-cn'
  }
  return s
}

function matchesLang(langs: readonly string[] | undefined, lang: string | undefined): boolean {
  if (!langs?.length) return true
  const current = normalizeLang(lang)
  if (!current) return false
  const base = current.startsWith('zh-') ? '' : current.split('-')[0]
  return langs.some((target) => {
    const normalized = normalizeLang(target)
    return normalized === current || (base !== '' && normalized === base)
  })
}

export function matchPromos(slot: PromoSlot, lang: string | undefined): PromoItem[] {
  return PROMOS.filter(
    (item) => (!item.slots?.length || item.slots.includes(slot)) && matchesLang(item.langs, lang),
  )
}

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className: string,
  text?: string,
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag)
  node.className = className
  if (text) node.textContent = text
  return node
}

function createIcon(item: PromoItem): HTMLElement | null {
  if (!item.icon) return null

  if (/^(https?:|\/|data:)/.test(item.icon)) {
    const wrap = el('span', 'site-promo-mark site-promo-mark--image')
    if (item.iconDark) wrap.dataset.hasDark = 'true'

    const img = el('img', 'site-promo-img site-promo-img--light')
    img.src = item.icon
    img.alt = item.brand
    img.loading = 'lazy'
    img.decoding = 'async'
    wrap.append(img)

    if (item.iconDark) {
      const darkImg = el('img', 'site-promo-img site-promo-img--dark')
      darkImg.src = item.iconDark
      darkImg.alt = item.brand
      darkImg.loading = 'lazy'
      darkImg.decoding = 'async'
      wrap.append(darkImg)
    }
    return wrap
  }

  const mark = el('span', 'site-promo-mark site-promo-mark--text', item.icon)
  mark.setAttribute('aria-hidden', 'true')
  return mark
}

function createCard(item: PromoItem): HTMLAnchorElement {
  const card = el('a', 'site-promo-card')
  card.href = item.href
  card.target = '_blank'
  card.rel = 'noopener noreferrer sponsored'
  if (item.accent) card.style.setProperty('--promo-accent', item.accent)

  const head = el('div', 'site-promo-head')
  const icon = createIcon(item)
  if (icon) head.append(icon)
  head.append(el('span', 'site-promo-brand', item.brand))
  if (item.tag) head.append(el('span', 'site-promo-tag', item.tag))

  const body = el('div', 'site-promo-body')
  body.append(
    head,
    el('div', 'site-promo-title', item.title),
    el('div', 'site-promo-desc', item.desc),
  )

  const cta = el('span', 'site-promo-cta', item.cta)
  const arrow = el('span', 'site-promo-arrow', '→')
  arrow.setAttribute('aria-hidden', 'true')
  cta.append(arrow)

  card.append(body, cta)
  return card
}

function renderPromos(container: HTMLElement, slot: PromoSlot, items: PromoItem[]) {
  if (!container.isConnected || container.firstChild) return
  const list = el('div', 'site-promo-list')
  list.dataset.variant = slot === 'docs-aside' ? 'aside' : 'banner'
  list.dataset.layout = items.length > 1 ? 'multi' : 'single'
  list.append(...items.map(createCard))
  container.append(list)
}

export function showPromoOrAd(
  container: HTMLElement | null,
  slot: PromoSlot,
  lang: string | undefined,
) {
  if (!container || container.firstChild) return

  const items = matchPromos(slot, lang)
  const primary = items.filter((item) => item.priority !== 'fallback')
  if (primary.length) {
    renderPromos(container, slot, primary)
    return
  }

  const fallback = items.filter((item) => item.priority === 'fallback')
  showDisplayAd(
    container,
    fallback.length ? () => renderPromos(container, slot, fallback) : undefined,
  )
}
