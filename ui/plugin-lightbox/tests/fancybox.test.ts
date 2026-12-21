import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ContextApi } from 'artalk'
import { ArtalkLightboxPlugin } from '../src/main'

function createMockContext(html: string) {
  const handlers: Record<string, Array<() => any>> = {}
  const $root = document.createElement('div')
  $root.className = 'artalk'
  const $list = document.createElement('div')
  $list.className = 'atk-list'
  const $content = document.createElement('div')
  $content.className = 'atk-content'
  $content.innerHTML = html
  $list.append($content)
  $root.append($list)
  document.body.append($root)

  const ctx = {
    getEl: () => $root,
    getCommentNodes: () => [
      {
        getRender: () => ({ $content }),
      },
    ],
    on: (name: string, fn: () => any) => {
      handlers[name] = handlers[name] || []
      handlers[name].push(fn)
    },
  } as unknown as ContextApi

  const emit = async (name: string) => {
    for (const fn of handlers[name] || []) {
      await fn()
    }
  }

  return { ctx, $root, $content, emit }
}

afterEach(() => {
  document.body.innerHTML = ''
  delete window.Fancybox
  delete window.$
  delete window.ATK_LIGHTBOX_CONF
})

describe('@artalk/plugin-lightbox Fancybox integration', () => {
  it('supports @fancyapps/ui module import, captions, re-binding, and scoped destroy', async () => {
    const bind = vi.fn()
    const unbind = vi.fn()
    const destroy = vi.fn()
    const { ctx, $root, $content, emit } = createMockContext(
      '<img src="https://example.com/a.png" alt="First image" />' +
        '<img src="https://example.com/b.png" />' +
        '<img src="https://example.com/emoji.png" atk-emoticon="smile" />',
    )

    ArtalkLightboxPlugin(ctx, {
      fancyBox: {
        lib: async () => ({ Fancybox: { bind, unbind, destroy } }),
      },
      config: { Hash: false },
    })

    await emit('list-loaded')

    const links = $content.querySelectorAll<HTMLAnchorElement>('a.atk-lightbox-img')
    expect(links).toHaveLength(2)
    expect(links[0].getAttribute('href')).toBe('https://example.com/a.png')
    expect(links[0].getAttribute('data-fancybox')).toBe('artalk-gallery')
    expect(links[0].getAttribute('data-caption')).toBe('First image')
    expect(links[1].getAttribute('data-fancybox')).toBe('artalk-gallery')
    expect(links[1].hasAttribute('data-caption')).toBe(false)
    expect($content.querySelector('img[atk-emoticon]')?.closest('a')).toBeNull()

    expect(unbind).toHaveBeenCalledTimes(1)
    expect(unbind).toHaveBeenCalledWith($root)
    expect(bind).toHaveBeenCalledTimes(1)
    expect(bind).toHaveBeenCalledWith($root, '.atk-lightbox-img', { Hash: false })

    // Re-emitting list-loaded unbinds before re-binding and does not double-wrap images
    await emit('list-loaded')
    expect($content.querySelectorAll('a.atk-lightbox-img')).toHaveLength(2)
    expect(unbind).toHaveBeenCalledTimes(2)
    expect(bind).toHaveBeenCalledTimes(2)

    // Unmount only unbinds this Artalk container without calling global destroy()
    await emit('unmounted')
    expect(unbind).toHaveBeenCalledTimes(3)
    expect(unbind).toHaveBeenLastCalledWith($root)
    expect(destroy).not.toHaveBeenCalled()
  })

  it('auto-detects browser global window.Fancybox without requiring jQuery', async () => {
    const bind = vi.fn()
    const unbind = vi.fn()
    window.Fancybox = { bind, unbind }
    window.ATK_LIGHTBOX_CONF = { Thumbs: false }

    const { ctx, $root, emit } = createMockContext('<img src="https://example.com/global.png" />')

    ArtalkLightboxPlugin(ctx)
    await emit('list-loaded')

    expect(bind).toHaveBeenCalledWith($root, '.atk-lightbox-img', { Thumbs: false })
  })

  it('remains backwards-compatible with legacy jQuery fancybox v3', async () => {
    const jqFancybox = vi.fn()
    const jq = vi.fn(() => ({ fancybox: jqFancybox })) as any
    window.$ = jq

    const legacyFactory = vi.fn(($: any) => {
      $.fancybox = true
    })

    const { ctx, $content, emit } = createMockContext(
      '<img src="https://example.com/legacy.png" />',
    )

    ArtalkLightboxPlugin(ctx, {
      fancyBox: {
        lib: async () => ({ default: legacyFactory }),
      },
      config: { loop: true },
    })

    await emit('list-loaded')

    expect(legacyFactory).toHaveBeenCalledWith(jq)
    expect(jq).toHaveBeenCalledWith('.artalk .atk-list .atk-lightbox-img')
    expect(jqFancybox).toHaveBeenCalledWith({ loop: true })
    expect($content.querySelector('a.atk-lightbox-img')?.hasAttribute('data-fancybox')).toBe(false)
  })
})
