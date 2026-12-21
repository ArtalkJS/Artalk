import * as I18n from '@/i18n'
import type { ArtalkPlugin } from '@/types'

export const I18nService: ArtalkPlugin = (ctx) => {
  let mounted = false

  ctx.watchConf(['locale'], (conf) => {
    const isUpdate = mounted
    mounted = true

    I18n.setLocale(conf.locale)

    // Initial mount already attempted loading the resolved external locale.
    // On runtime updates, fetch any missing external locale bundle on demand.
    if (!isUpdate || typeof conf.locale !== 'string' || !I18n.resolveExternalLocale(conf.locale)) {
      return
    }

    const targetLocale = conf.locale
    const server = ctx.getConf().server
    if (!server) return

    I18n.loadExternalLocale(targetLocale, server).then((loaded) => {
      if (!loaded || ctx.isDestroyed() || ctx.getConf().locale !== targetLocale) return
      I18n.setLocale(targetLocale)
      ctx.trigger('locale-loaded', targetLocale)
    })
  })
}
