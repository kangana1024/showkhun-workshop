import type { BaseEvent } from '@lynx-js/types'

import './controls.css'

interface InputDetail {
  value: string
}

interface SearchInputProps {
  placeholder?: string
  onChange: (value: string) => void
}

/**
 * SearchInput is a single-line text field used for filtering lists. Lynx inputs
 * are uncontrolled, so the current text is reported through `bindinput` rather
 * than pushed back via a `value` prop.
 */
export function SearchInput(props: SearchInputProps) {
  const handleInput = (e: BaseEvent<'bindinput', InputDetail>) => {
    props.onChange(e.detail.value)
  }
  return (
    <view className='SearchInput'>
      <text className='SearchInput__icon'>🔍</text>
      <input
        className='SearchInput__field'
        placeholder={props.placeholder ?? 'Search'}
        type='text'
        maxlength={128}
        bindinput={handleInput}
      />
    </view>
  )
}
