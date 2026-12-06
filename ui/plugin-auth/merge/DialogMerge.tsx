import { Dialog } from '../Dialog'
import type { AuthContext } from '../types'
import { DialogMergePageConfirm } from './DialogMergePageConfirm'

interface DialogMergeProps {
  ctx: AuthContext
  onClose: () => void
}

export const DialogMerge = ({ ctx, onClose }: DialogMergeProps) => (
  <Dialog name="merge" onClose={onClose} title={() => ctx.$t('merge')}>
    {() => <DialogMergePageConfirm ctx={ctx} onClose={onClose} />}
  </Dialog>
)
