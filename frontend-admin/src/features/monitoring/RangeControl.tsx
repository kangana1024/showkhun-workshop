import { cn } from '../../lib/cn'
import { RANGE_OPTIONS, type RangeOption } from './rangeOptions'

export function RangeControl({
  value,
  onChange,
}: {
  value: RangeOption
  onChange: (option: RangeOption) => void
}) {
  return (
    <div
      className="inline-flex rounded-md border border-border bg-surface-raised p-0.5"
      role="group"
      aria-label="Time range"
    >
      {RANGE_OPTIONS.map((opt) => (
        <button
          key={opt.range}
          type="button"
          onClick={() => onChange(opt)}
          aria-pressed={opt.range === value.range}
          className={cn(
            'rounded px-2.5 py-1 text-xs font-medium transition-colors',
            opt.range === value.range
              ? 'bg-brand-strong text-canvas'
              : 'text-muted hover:text-foreground',
          )}
        >
          {opt.label}
        </button>
      ))}
    </div>
  )
}
