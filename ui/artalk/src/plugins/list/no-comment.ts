import type { ArtalkPlugin } from '@/types'
import * as Utils from '@/lib/utils'
import { sanitize } from '@/lib/sanitizer'

export const NoComment: ArtalkPlugin = (ctx) => {
  const list = ctx.inject('list')
  const conf = ctx.inject('config')

  ctx.on('list-loaded', (comments) => {
    // 无评论
    const isNoComment = comments.length <= 0
    let $noComment = list.getCommentsWrapEl().querySelector<HTMLElement>('.atk-list-no-comment')

    if (isNoComment) {
      if (!$noComment) {
        $noComment = Utils.createElement('<div class="atk-list-no-comment"></div>')

        if (ARTALK_LITE) {
          const noComment = conf.get().noComment
          if (noComment) {
            $noComment.textContent = noComment
          } else {
            $noComment.innerHTML = ctx.$t('noComment')
          }
        } else {
          // sanitize before set innerHTML
          $noComment.innerHTML = sanitize(conf.get().noComment || ctx.$t('noComment'))
        }
        list.getCommentsWrapEl().appendChild($noComment)
      }
    } else {
      $noComment?.remove()
    }
  })
}
