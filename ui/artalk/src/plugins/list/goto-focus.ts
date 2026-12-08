import type { ArtalkPlugin } from '@/types'
import { userScope } from '@/lib/scope'

export const GotoFocus: ArtalkPlugin = (ctx) => {
  const list = ctx.inject('list')
  let request: AbortController | undefined
  const cancel = () => {
    request?.abort()
    request = undefined
  }
  ctx.watchConf(['server', 'site', 'pageKey'], cancel)
  ctx.on('unmounted', cancel)

  ctx.on('list-goto', async (commentID) => {
    cancel()
    const controller = (request = new AbortController())
    const viewer = userScope(ctx.getUser().getData())
    const active = () =>
      !controller.signal.aborted &&
      !ctx.isDestroyed() &&
      userScope(ctx.getUser().getData()) === viewer
    try {
      let comment = ctx.getCommentNodes().find((c) => c.getID() === commentID)
      if (!comment) {
        const { data } = await ctx
          .getApi()
          .comments.getComment(commentID, { signal: controller.signal })
        if (!active()) return
        list.getLayout({ forceFlatMode: true }).insert(data.comment, data.reply_comment)
        comment = ctx.getCommentNodes().find((c) => c.getID() === commentID)
      }
      if (active()) comment?.focus()
    } catch (error) {
      if (active()) console.error(error)
    } finally {
      if (request === controller) request = undefined
    }
  })
}
