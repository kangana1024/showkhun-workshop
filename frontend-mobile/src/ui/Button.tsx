import './ui.css'

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost'

interface ButtonProps {
  label: string
  onTap: () => void
  variant?: ButtonVariant
  block?: boolean
  disabled?: boolean
}

/** Button is the primary tappable action element. */
export function Button(props: ButtonProps) {
  const variant = props.variant ?? 'primary'
  const classes = ['Button', `Button--${variant}`]
  if (props.block) classes.push('Button--block')
  if (props.disabled) classes.push('Button--disabled')

  const handleTap = () => {
    if (props.disabled) return
    props.onTap()
  }

  return (
    <view className={classes.join(' ')} bindtap={handleTap}>
      <text className='Button__label'>{props.label}</text>
    </view>
  )
}
