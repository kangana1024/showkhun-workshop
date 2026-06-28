import { CheckCircle2, XCircle, Info, X } from 'lucide-react'
import { useToastStore, type ToastTone } from '../../stores/toast'
import { cn } from '../../lib/cn'

const TONE_STYLES: Record<ToastTone, string> = {
  success: 'border-success/40 bg-success/10 text-success',
  error: 'border-critical/40 bg-critical/10 text-critical',
  info: 'border-info/40 bg-info/10 text-info',
}

const TONE_ICON = {
  success: CheckCircle2,
  error: XCircle,
  info: Info,
}

/** Fixed-position toast stack rendered once near the app root. */
export function Toaster() {
  const toasts = useToastStore((s) => s.toasts)
  const dismiss = useToastStore((s) => s.dismiss)

  return (
    <div
      className="pointer-events-none fixed bottom-4 right-4 z-50 flex w-80 flex-col gap-2"
      role="region"
      aria-label="Notifications"
    >
      {toasts.map((t) => {
        const Icon = TONE_ICON[t.tone]
        return (
          <div
            key={t.id}
            role="status"
            className={cn(
              'pointer-events-auto flex items-start gap-2 rounded-md border px-3 py-2.5 text-sm shadow-lg backdrop-blur',
              TONE_STYLES[t.tone],
            )}
          >
            <Icon className="mt-0.5 size-4 shrink-0" />
            <span className="flex-1 text-foreground">{t.message}</span>
            <button
              type="button"
              aria-label="Dismiss"
              onClick={() => dismiss(t.id)}
              className="text-muted transition-colors hover:text-foreground"
            >
              <X className="size-4" />
            </button>
          </div>
        )
      })}
    </div>
  )
}
