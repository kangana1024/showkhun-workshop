import { create } from 'zustand'

export interface ConfirmOptions {
  title: string
  message: string
  confirmLabel?: string
  tone?: 'primary' | 'danger'
}

interface ConfirmState {
  options: (ConfirmOptions & { resolve: (ok: boolean) => void }) | null
  open: (options: ConfirmOptions) => Promise<boolean>
  close: (ok: boolean) => void
}

export const useConfirmStore = create<ConfirmState>((set, get) => ({
  options: null,
  open: (options) =>
    new Promise<boolean>((resolve) => {
      set({ options: { ...options, resolve } })
    }),
  close: (ok) => {
    const current = get().options
    current?.resolve(ok)
    set({ options: null })
  },
}))

/** Imperative confirm: `await confirm({ title, message })` resolves to boolean. */
export function confirm(options: ConfirmOptions): Promise<boolean> {
  return useConfirmStore.getState().open(options)
}
