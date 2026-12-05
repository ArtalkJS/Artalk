import { createComponent } from 'solid-js'
import { render } from 'solid-js/web'
import { expect, it, vi } from 'vitest'
import { DialogMerge } from '../merge/DialogMerge'
import type { AuthContext } from '../types'

it('sends the code to the signed-in mailbox and requires it to claim guest data', async () => {
  const user = { name: 'Reader', email: 'reader@example.org' }
  const auth = {
    sendVerifyEmail: vi.fn().mockResolvedValue({}),
    applyDataMerge: vi.fn().mockResolvedValue({}),
  }
  const ctx = {
    getUser: () => ({ getData: () => user }),
    getApi: () => ({ auth }),
    $t: (key: string) => key,
  } as unknown as AuthContext
  const onClose = vi.fn()
  const message = vi.spyOn(window, 'alert').mockImplementation(() => {})
  const root = document.createElement('div')
  document.body.append(root)
  const dispose = render(() => createComponent(DialogMerge, { ctx, onClose }), root)
  vi.useFakeTimers()
  try {
    const submit = root.querySelector<HTMLElement>('.atk-btn-yes')!
    submit.click()
    expect(auth.applyDataMerge).not.toHaveBeenCalled()

    root.querySelector<HTMLElement>('.atk-send-verify-btn')!.click()
    expect(auth.sendVerifyEmail).toHaveBeenCalledWith({ email: user.email })
    const input = root.querySelector<HTMLInputElement>('input[name="code"]')!
    auth.applyDataMerge.mockRejectedValueOnce(new Error('Code expired'))
    input.value = '000000'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    submit.click()
    await Promise.resolve()
    expect(message).toHaveBeenCalledWith('Code expired')
    expect(onClose).not.toHaveBeenCalled()

    input.value = '123456'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    submit.click()
    await Promise.resolve()
    expect(auth.applyDataMerge).toHaveBeenCalledWith({ user_name: user.name, code: '123456' })
    expect(onClose).toHaveBeenCalledOnce()
  } finally {
    dispose()
    root.remove()
    message.mockRestore()
    vi.clearAllTimers()
    vi.useRealTimers()
  }
})

it('confirms an administrator merge using only the current password', async () => {
  const auth = { applyDataMerge: vi.fn().mockResolvedValue({}) }
  const ctx = {
    getUser: () => ({
      getData: () => ({ name: 'Admin', email: 'admin@example.org', is_admin: true }),
    }),
    getApi: () => ({ auth }),
    $t: (key: string) => key,
  } as unknown as AuthContext
  const root = document.createElement('div')
  document.body.append(root)
  const onClose = vi.fn()
  const dispose = render(() => createComponent(DialogMerge, { ctx, onClose }), root)
  try {
    expect(root.querySelector('.atk-send-verify-btn')).toBeNull()
    const input = root.querySelector<HTMLInputElement>('input[type=password]')!
    expect(input.autocomplete).toBe('current-password')
    input.value = ' password with spaces '
    input.dispatchEvent(new Event('input', { bubbles: true }))
    root.querySelector<HTMLElement>('.atk-btn-yes')!.click()
    await Promise.resolve()
    expect(auth.applyDataMerge).toHaveBeenCalledWith({ user_name: 'Admin', password: input.value })
    expect(onClose).toHaveBeenCalledOnce()
  } finally {
    dispose()
    root.remove()
  }
})
