import type { ReactNode } from '@lynx-js/react'
import type { CSSProperties } from '@lynx-js/types'

import './ui.css'

interface CardProps {
  children: ReactNode
  flat?: boolean
  className?: string
  style?: CSSProperties
  bindtap?: () => void
}

/** Card is the standard surface container used to group related content. */
export function Card(props: CardProps) {
  const classes = ['Card']
  if (props.flat) classes.push('Card--flat')
  if (props.className) classes.push(props.className)
  return (
    <view className={classes.join(' ')} style={props.style} bindtap={props.bindtap}>
      {props.children}
    </view>
  )
}
