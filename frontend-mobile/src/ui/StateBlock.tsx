import { Button } from './Button.js'

import '../screens/dashboard.css'

interface StateBlockProps {
  title: string
  text?: string
  action?: { label: string; onTap: () => void }
}

/** StateBlock renders a centered message for loading / empty / error states. */
export function StateBlock(props: StateBlockProps) {
  return (
    <view className='StateBlock'>
      <text className='StateBlock__title'>{props.title}</text>
      {props.text ? <text className='StateBlock__text'>{props.text}</text> : null}
      {props.action ? (
        <Button
          label={props.action.label}
          variant='secondary'
          onTap={props.action.onTap}
        />
      ) : null}
    </view>
  )
}
