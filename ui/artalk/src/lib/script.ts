const scriptLoads = new WeakMap<HTMLScriptElement, Promise<boolean>>()

/**
 * Load a script by absolute or API-relative URL, sharing in-flight loads
 * across instances and removing failed tags so later attempts can retry.
 */
export function loadScript(url: string, apiBase: string): Promise<boolean> {
  if (typeof document === 'undefined') return Promise.resolve(false)

  const resolved = /^(http|https):\/\//.test(url)
    ? url
    : `${apiBase.replace(/\/$/, '')}/${url.replace(/^\//, '')}`

  const src = new URL(resolved, document.baseURI).href
  const existing = Array.from(document.scripts).find((script) => script.src === src)
  // Share in-flight loads; externally supplied scripts keep their legacy behavior.
  if (existing) return scriptLoads.get(existing) ?? Promise.resolve(true)

  const script = document.createElement('script')
  script.src = src
  const task = new Promise<boolean>((resolve) => {
    const done = (ok: boolean) => {
      script.onload = script.onerror = null
      resolve(ok)
    }
    script.onload = () => done(true)
    script.onerror = (err) => {
      console.error('[artalk] Failed to load script', src, err)
      script.remove() // Allow a later initialization to retry a failed download.
      done(false)
    }
  })
  scriptLoads.set(script, task)
  document.head.appendChild(script)
  return task
}
