import { Modal } from './Modal'
import { Button } from './Button'
import { useConfirmStore } from '../../stores/confirm'

/** Host component rendered once near the app root. Pairs with the imperative
 * `confirm()` helper in stores/confirm.ts. */
export function ConfirmDialogHost() {
  const options = useConfirmStore((s) => s.options)
  const close = useConfirmStore((s) => s.close)

  const open = options !== null

  return (
    <Modal
      open={open}
      onClose={() => close(false)}
      title={options?.title ?? ''}
      footer={
        <>
          <Button variant="secondary" onClick={() => close(false)}>
            Cancel
          </Button>
          <Button
            variant={options?.tone === 'danger' ? 'danger' : 'primary'}
            onClick={() => close(true)}
          >
            {options?.confirmLabel ?? 'Confirm'}
          </Button>
        </>
      }
    >
      <p className="text-sm text-muted">{options?.message}</p>
    </Modal>
  )
}
