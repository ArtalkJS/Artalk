import type { ArtalkPlugin } from '@/types'
import { requestScope } from '@/lib/scope'

export const Notifies: ArtalkPlugin = (ctx) => {
  let generation = 0
  ctx.on('list-fetch', (params) => {
    if (params.offset !== 0) return
    const current = ++generation
    const api = ctx.getApi()
    const user = api.getUserFields()
    if (!user) {
      ctx.getData().updateNotifies([])
      return
    }
    const snapshot = requestScope(ctx)
    const active = () =>
      current === generation && snapshot === requestScope(ctx) && !ctx.isDestroyed()
    api.notifies
      .getNotifies(user)
      .then(({ data }) => {
        if (active()) ctx.getData().updateNotifies(data.notifies)
      })
      .catch((err) => {
        if (active()) console.error(err)
      })
  })
}
