import { Button } from './Button.js'

import './dialog.css'

interface DialogProps {
  visible: boolean
  title: string
  message?: string
  confirmLabel?: string
  cancelLabel?: string
  destructive?: boolean
  busy?: boolean
  onConfirm: () => void
  onCancel: () => void
}

/**
 * Dialog is a modal confirmation overlay. It renders nothing when hidden so it
 * stays out of the layout entirely.
 */
export function Dialog(props: DialogProps) {
  if (!props.visible) return null
  return (
    <view className='Dialog__backdrop'>
      <view className='Dialog__card'>
        <text className='Dialog__title'>{props.title}</text>
        {props.message ? (
          <text className='Dialog__message'>{props.message}</text>
        ) : null}
        <view className='Dialog__actions'>
          <Button
            label={props.cancelLabel ?? 'Cancel'}
            variant='secondary'
            onTap={props.onCancel}
            disabled={props.busy}
          />
          <view className='Dialog__spacer' />
          <Button
            label={props.busy ? 'Working…' : props.confirmLabel ?? 'Confirm'}
            variant={props.destructive ? 'danger' : 'primary'}
            onTap={props.onConfirm}
            disabled={props.busy}
          />
        </view>
      </view>
    </view>
  )
}
