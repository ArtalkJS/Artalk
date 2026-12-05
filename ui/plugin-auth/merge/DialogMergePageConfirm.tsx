import { createSignal, createUniqueId } from 'solid-js'
import { DialogFooter } from '../DialogFooter'
import { VerifyButton } from '../VerifyButton'
import type { AuthContext } from '../types'

interface DialogMergePageConfirmProps {
  ctx: AuthContext
  onClose: () => void
}

export const DialogMergePageConfirm = ({ ctx, onClose }: DialogMergePageConfirmProps) => {
  const inputId = createUniqueId()
  const [credential, setCredential] = createSignal('')
  const [busy, setBusy] = createSignal(false)
  const { name, email, is_admin: isAdmin } = ctx.getUser().getData()

  const confirmMerge = async () => {
    setBusy(true)
    try {
      await ctx.getApi().auth.applyDataMerge({
        user_name: name,
        ...(isAdmin ? { password: credential() } : { code: credential().trim() }),
      })
      onClose()
    } catch (error) {
      alert(error instanceof Error ? error.message : String(error))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div class="atk-merge-confirm-page atk-form">
      <div class="atk-text">{ctx.$t(isAdmin ? 'adminCheck' : 'accountMergeNotice')}</div>
      <label for={inputId}>
        {ctx.$t(isAdmin ? 'password' : 'verificationCode')} · {email}
      </label>
      <div class="atk-input-grp">
        <input
          id={inputId}
          name={isAdmin ? 'password' : 'code'}
          type={isAdmin ? 'password' : 'text'}
          inputmode={isAdmin ? undefined : 'numeric'}
          autocomplete={isAdmin ? 'current-password' : 'one-time-code'}
          value={credential()}
          onInput={(e) => setCredential(e.currentTarget.value)}
        />
        {!isAdmin && <VerifyButton ctx={ctx} getEmail={() => email} />}
      </div>
      <DialogFooter
        noText={ctx.$t('dismiss')}
        yesText={ctx.$t('merge')}
        onNo={onClose}
        onYes={confirmMerge}
        yesDisabled={() => !credential() || busy()}
      />
    </div>
  )
}
