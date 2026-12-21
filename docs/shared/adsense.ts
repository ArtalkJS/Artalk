import './adsense.css'

let ready: Promise<string | undefined> | undefined

export function loadAdSense() {
  if (!import.meta.env.PROD || location.hostname !== 'artalk.js.org') return

  if (ready) return ready

  const client = document.querySelector<HTMLMetaElement>(
    'meta[name="google-adsense-account"]',
  )?.content
  if (!client) return

  ready = new Promise<string | undefined>((resolve) => {
    const script = document.createElement('script')
    script.async = true
    script.crossOrigin = 'anonymous'
    script.src = 'https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=' + client
    script.onload = () => resolve(client)
    script.onerror = () => resolve(undefined)
    document.head.append(script)
  })
  return ready
}

const ADSENSE_FALLBACK_TIMEOUT = 4000

export function showDisplayAd(container: HTMLElement | null, onFallback?: () => void) {
  if (!container) return
  const task = loadAdSense()
  if (!task) {
    onFallback?.()
    return
  }

  task.then((client) => {
    if (!container.isConnected || container.firstChild) return
    if (!client) {
      onFallback?.()
      return
    }

    const ad = document.createElement('ins')
    ad.className = 'adsbygoogle'
    ad.dataset.adClient = client
    ad.dataset.adSlot = '7948324420'
    container.append(ad)

    if (onFallback) {
      const cleanup = () => {
        observer.disconnect()
        window.clearTimeout(timer)
      }
      const fallback = () => {
        cleanup()
        if (!container.isConnected || ad.dataset.adStatus === 'filled') return
        ad.remove()
        onFallback()
      }
      const observer = new MutationObserver(() => {
        if (ad.dataset.adStatus === 'filled') cleanup()
        else if (ad.dataset.adStatus === 'unfilled') fallback()
      })
      observer.observe(ad, { attributes: true, attributeFilter: ['data-ad-status'] })
      const timer = window.setTimeout(fallback, ADSENSE_FALLBACK_TIMEOUT)
    }

    const host = window as Window & { adsbygoogle?: object[] }
    host.adsbygoogle ??= []
    host.adsbygoogle.push({})
  })
}
