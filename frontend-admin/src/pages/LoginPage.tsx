import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useNavigate, useLocation, Navigate } from 'react-router'
import { Cpu } from 'lucide-react'
import { useAuthStore, selectIsAuthenticated } from '../stores/auth'
import { signIn } from '../auth/session'
import { ApiError } from '../api/client'
import { Card } from '../components/ui/Card'
import { Button } from '../components/ui/Button'
import { FormRow, Label, Input, FieldError } from '../components/ui/Field'

const loginSchema = z.object({
  email: z.string().min(1, 'Email is required').email('Enter a valid email'),
  password: z.string().min(1, 'Password is required'),
})

type LoginValues = z.infer<typeof loginSchema>

// Login screen: email/password against the backend auth API. On success the
// session (in-memory access + refresh tokens) is established and the user is
// returned to wherever they were headed.
export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const authenticated = useAuthStore(selectIsAuthenticated)
  const initializing = useAuthStore((s) => s.initializing)
  const [formError, setFormError] = useState<string | null>(null)

  const from = (location.state as { from?: string } | null)?.from ?? '/'

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '' },
  })

  // Already signed in: bounce to the intended destination.
  if (!initializing && authenticated) {
    return <Navigate to={from} replace />
  }

  async function onSubmit(values: LoginValues) {
    setFormError(null)
    try {
      await signIn(values.email, values.password)
      navigate(from, { replace: true })
    } catch (err) {
      // The backend returns a single generic message for any credential failure;
      // surface it as-is (no field-level hints, by design).
      if (err instanceof ApiError) {
        setFormError(
          err.status === 429
            ? 'Too many attempts. Please wait a moment and try again.'
            : 'Invalid email or password.',
        )
      } else {
        setFormError('Unable to sign in. Please try again.')
      }
    }
  }

  return (
    <div className="grid min-h-full place-items-center px-6 py-12">
      <Card className="w-full max-w-md">
        <div className="mb-6 flex items-center gap-3">
          <span className="grid size-10 place-items-center rounded-lg bg-brand/15 text-brand">
            <Cpu className="size-6" />
          </span>
          <div>
            <h1 className="text-lg font-semibold text-foreground">
              ShowKhun Admin
            </h1>
            <p className="text-sm text-muted">Sign in to continue</p>
          </div>
        </div>

        {formError ? (
          <p
            role="alert"
            className="mb-4 rounded-md border border-critical/30 bg-critical/10 px-3 py-2 text-sm text-critical"
          >
            {formError}
          </p>
        ) : null}

        <form onSubmit={handleSubmit(onSubmit)} noValidate>
          <FormRow>
            <Label htmlFor="email" required>
              Email
            </Label>
            <Input
              id="email"
              type="email"
              autoComplete="username"
              autoFocus
              aria-invalid={Boolean(errors.email)}
              {...register('email')}
            />
            <FieldError message={errors.email?.message} />
          </FormRow>

          <FormRow>
            <Label htmlFor="password" required>
              Password
            </Label>
            <Input
              id="password"
              type="password"
              autoComplete="current-password"
              aria-invalid={Boolean(errors.password)}
              {...register('password')}
            />
            <FieldError message={errors.password?.message} />
          </FormRow>

          <Button type="submit" className="w-full" disabled={isSubmitting}>
            {isSubmitting ? 'Signing in…' : 'Sign in'}
          </Button>
        </form>
      </Card>
    </div>
  )
}
