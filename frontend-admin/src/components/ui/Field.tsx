import {
  forwardRef,
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
} from 'react'
import { cn } from '../../lib/cn'

const baseControl =
  'w-full rounded-md border border-border bg-surface-raised px-3 py-2 text-sm text-foreground ' +
  'placeholder:text-muted focus-visible:outline-2 focus-visible:outline-offset-0 ' +
  'focus-visible:outline-brand disabled:opacity-50 aria-[invalid=true]:border-critical'

export function Label({
  htmlFor,
  children,
  required,
}: {
  htmlFor?: string
  children: ReactNode
  required?: boolean
}) {
  return (
    <label
      htmlFor={htmlFor}
      className="mb-1 block text-sm font-medium text-foreground"
    >
      {children}
      {required ? <span className="ml-0.5 text-critical">*</span> : null}
    </label>
  )
}

export function FieldError({ message }: { message?: string }) {
  if (!message) return null
  return <p className="mt-1 text-xs text-critical">{message}</p>
}

export function FormRow({ children }: { children: ReactNode }) {
  return <div className="mb-4">{children}</div>
}

export const Input = forwardRef<
  HTMLInputElement,
  InputHTMLAttributes<HTMLInputElement>
>(function Input({ className, ...rest }, ref) {
  return <input ref={ref} className={cn(baseControl, className)} {...rest} />
})

export const Select = forwardRef<
  HTMLSelectElement,
  SelectHTMLAttributes<HTMLSelectElement>
>(function Select({ className, children, ...rest }, ref) {
  return (
    <select ref={ref} className={cn(baseControl, className)} {...rest}>
      {children}
    </select>
  )
})

export const Textarea = forwardRef<
  HTMLTextAreaElement,
  TextareaHTMLAttributes<HTMLTextAreaElement>
>(function Textarea({ className, ...rest }, ref) {
  return (
    <textarea ref={ref} className={cn(baseControl, 'min-h-20', className)} {...rest} />
  )
})

export const Checkbox = forwardRef<
  HTMLInputElement,
  InputHTMLAttributes<HTMLInputElement>
>(function Checkbox({ className, ...rest }, ref) {
  return (
    <input
      ref={ref}
      type="checkbox"
      className={cn(
        'size-4 rounded border-border bg-surface-raised text-brand-strong focus-visible:outline-2 focus-visible:outline-brand',
        className,
      )}
      {...rest}
    />
  )
})
