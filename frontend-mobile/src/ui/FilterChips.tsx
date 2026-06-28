import './controls.css'

export interface ChipOption<T extends string> {
  value: T
  label: string
}

interface FilterChipsProps<T extends string> {
  options: ChipOption<T>[]
  active: T
  onSelect: (value: T) => void
}

/** FilterChips is a horizontal single-select row of filter pills. */
export function FilterChips<T extends string>(props: FilterChipsProps<T>) {
  return (
    <scroll-view className='FilterChips' scroll-orientation='horizontal'>
      <view className='FilterChips__row'>
        {props.options.map((opt) => {
          const isActive = opt.value === props.active
          return (
            <view
              key={opt.value}
              className={isActive ? 'Chip Chip--active' : 'Chip'}
              bindtap={() => props.onSelect(opt.value)}
            >
              <text className={isActive ? 'Chip__label Chip__label--active' : 'Chip__label'}>
                {opt.label}
              </text>
            </view>
          )
        })}
      </view>
    </scroll-view>
  )
}
