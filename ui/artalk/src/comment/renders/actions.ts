import ActionBtn, { type ActionBtnOptions } from '../../components/action-btn'
import type Render from '../render'
import $t from '@/i18n'

/** Append an action button and register it for timer cleanup on rerender/removal. */
function addAction(r: Render, opts: ActionBtnOptions, onClick: (btn: ActionBtn) => void) {
  const btn = new ActionBtn(opts).appendTo(r.$actions)
  btn.setClick(() => onClick(btn))
  r.actionBtns.push(btn)
  return btn
}

/**
 * Render comment action buttons
 */
export default function renderActions(r: Render) {
  r.actionBtns.splice(0).forEach((btn) => btn.dispose())
  r.voteBtnUp = undefined
  r.voteBtnDown = undefined

  // Action: Vote (when enabled in config)
  if (r.opts.vote) {
    // Upvote button
    r.voteBtnUp = addAction(r, { text: () => `${$t('voteUp')} (${r.data.vote_up || 0})` }, () =>
      r.comment.getActions().vote('up'),
    )
    // Downvote button
    if (r.opts.voteDown) {
      r.voteBtnDown = addAction(
        r,
        { text: () => `${$t('voteDown')} (${r.data.vote_down || 0})` },
        () => r.comment.getActions().vote('down'),
      )
    }
  }

  // Action: Reply (only when replies are allowed on this comment)
  if (r.data.is_allow_reply) {
    addAction(r, { text: $t('reply') }, () => r.opts.replyComment(r.data, r.$el))
  }

  // Admin action: Collapse / Expand
  addAction(
    r,
    { text: () => (r.data.is_collapsed ? $t('expand') : $t('collapse')), adminOnly: true },
    (btn) => r.comment.getActions().adminEdit('collapsed', btn),
  )

  // Admin action: Moderate (Pending / Approved)
  addAction(
    r,
    { text: () => (r.data.is_pending ? $t('pending') : $t('approved')), adminOnly: true },
    (btn) => r.comment.getActions().adminEdit('pending', btn),
  )

  // Admin action: Pin / Unpin
  addAction(
    r,
    { text: () => (r.data.is_pinned ? $t('unpin') : $t('pin')), adminOnly: true },
    (btn) => r.comment.getActions().adminEdit('pinned', btn),
  )

  // Admin action: Edit
  addAction(r, { text: $t('edit'), adminOnly: true }, () => r.opts.editComment(r.data, r.$el))

  // Admin action: Delete (with two-step confirmation)
  addAction(
    r,
    { text: $t('delete'), confirm: true, confirmText: $t('deleteConfirm'), adminOnly: true },
    (btn) => r.comment.getActions().adminDelete(btn),
  )
}
