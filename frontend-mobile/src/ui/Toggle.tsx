import './toggle.css'

interface ToggleProps {
  value: boolean
  onChange: (value: boolean) => void
  disabled?: boolean
}

/** Toggle is a simple on/off switch. */
export function Toggle(props: ToggleProps) {
  const classes = ['Toggle']
  if (props.value) classes.push('Toggle--on')
  if (props.disabled) classes.push('Toggle--disabled')

  const handleTap = () => {
    if (props.disabled) return
    props.onChange(!props.value)
  }

  return (
    <view className={classes.join(' ')} bindtap={handleTap}>
      <view className='Toggle__knob' />
    </view>
  )
}
