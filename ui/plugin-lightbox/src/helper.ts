import type lightGallery from 'lightgallery'
import type PhotoSwipeLightbox from 'photoswipe'
import type { ArtalkLightboxPluginOptions } from './main'

export interface FancyboxUI {
  bind: (
    container: Element | string,
    delegate?: string | Record<string, any>,
    options?: Record<string, any>,
  ) => void
  unbind?: (container?: Element | string, delegate?: string) => void
}

export interface LightboxDeps {
  lightGallery?: typeof lightGallery
  lightBox?: any
  fancyBox?: any
  photoSwipe?: typeof PhotoSwipeLightbox
}

const winKeys = {
  lightGallery: 'lightGallery',
  lightBox: 'lightbox',
  fancyBox: 'Fancybox',
  photoSwipe: 'PhotoSwipeLightbox',
} as const

type DepKey = keyof typeof winKeys

export function resolveFancyboxUI(mod: any): FancyboxUI | null {
  const candidate = mod?.Fancybox ?? mod
  if (!candidate) return null

  // Every JS function inherits Function.prototype.bind, so check for an own `bind`
  // property or `unbind` method to distinguish @fancyapps/ui from legacy jQuery fancybox.
  const hasOwnBind =
    typeof candidate.bind === 'function' && Object.prototype.hasOwnProperty.call(candidate, 'bind')
  const hasUnbind = typeof candidate.unbind === 'function'
  return hasOwnBind || hasUnbind ? candidate : null
}

export async function getDeps(opts?: ArtalkLightboxPluginOptions): Promise<LightboxDeps> {
  const deps: LightboxDeps = {}
  const keys = Object.keys(winKeys) as DepKey[]

  for (const key of keys) {
    try {
      const libLoader = opts?.[key]?.lib
      let loaded = libLoader ? await libLoader() : undefined
      if (!loaded && typeof window !== 'undefined' && window[winKeys[key]]) {
        loaded = window[winKeys[key]]
      }
      if (loaded?.default) loaded = loaded.default
      if (loaded) {
        deps[key] = loaded
        return deps
      }
    } catch {
      void 0
    }
  }

  return deps
}
