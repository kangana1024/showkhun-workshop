import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Modal } from '../../components/ui/Modal'
import { Button } from '../../components/ui/Button'
import {
  FormRow,
  Label,
  Input,
  Select,
  Checkbox,
  FieldError,
} from '../../components/ui/Field'
import { USER_ROLES, type User, type UserRole } from '../../api/types'
import { humanize } from '../../lib/format'
import { useCreateUser, useUpdateUser } from './queries'

// Validation mirrors backend/internal/model/user_request.go so the client gives
// early feedback; the server re-validates regardless.
const usernameRe = /^[A-Za-z0-9_-]+$/

const baseShape = {
  email: z.string().min(1, 'Email is required').email('Enter a valid email').max(320),
  username: z
    .string()
    .min(3, 'At least 3 characters')
    .max(64, 'At most 64 characters')
    .regex(usernameRe, 'Letters, digits, hyphens and underscores only'),
  role: z.enum(['admin', 'operator', 'viewer']),
  display_name: z.string().max(200).optional().or(z.literal('')),
}

const createSchema = z.object({
  ...baseShape,
  password: z
    .string()
    .min(12, 'At least 12 characters')
    .max(128, 'At most 128 characters'),
})

const editSchema = z.object({
  ...baseShape,
  // On edit the password is optional; if present it must meet the policy.
  password: z
    .union([z.literal(''), z.string().min(12, 'At least 12 characters').max(128)])
    .optional(),
  is_active: z.boolean(),
})

type CreateValues = z.infer<typeof createSchema>
type EditValues = z.infer<typeof editSchema>

interface UserFormProps {
  open: boolean
  onClose: () => void
  /** When provided the form edits this user; otherwise it creates a new one. */
  user?: User
}

export function UserForm({ open, onClose, user }: UserFormProps) {
  const isEdit = Boolean(user)
  const create = useCreateUser()
  const update = useUpdateUser()

  const createForm = useForm<CreateValues>({
    resolver: zodResolver(createSchema),
    values: {
      email: '',
      username: '',
      role: 'viewer',
      display_name: '',
      password: '',
    },
  })

  const editForm = useForm<EditValues>({
    resolver: zodResolver(editSchema),
    values: {
      email: user?.email ?? '',
      username: user?.username ?? '',
      role: (user?.role ?? 'viewer') as UserRole,
      display_name: user?.display_name ?? '',
      password: '',
      is_active: user?.is_active ?? true,
    },
  })

  async function onCreate(values: CreateValues) {
    await create.mutateAsync({
      email: values.email,
      username: values.username,
      password: values.password,
      role: values.role,
      display_name: values.display_name || undefined,
    })
    onClose()
  }

  async function onEdit(values: EditValues) {
    if (!user) return
    await update.mutateAsync({
      id: user.id,
      body: {
        role: values.role,
        display_name: values.display_name || undefined,
        is_active: values.is_active,
        // Only send a password when the admin actually typed a new one.
        ...(values.password ? { password: values.password } : {}),
      },
    })
    onClose()
  }

  // Email and username are immutable after creation (they back unique indexes);
  // the edit form shows them read-only.
  const submitting = isEdit ? editForm.formState.isSubmitting : createForm.formState.isSubmitting

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={isEdit ? 'Edit user' : 'Create user'}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Cancel
          </Button>
          <Button
            type="submit"
            form="user-form"
            disabled={submitting}
          >
            {submitting ? 'Saving…' : isEdit ? 'Save changes' : 'Create user'}
          </Button>
        </>
      }
    >
      {isEdit ? (
        <form
          id="user-form"
          onSubmit={editForm.handleSubmit(onEdit)}
          noValidate
        >
          <FormRow>
            <Label htmlFor="email">Email</Label>
            <Input id="email" value={user?.email ?? ''} readOnly disabled />
          </FormRow>
          <FormRow>
            <Label htmlFor="username">Username</Label>
            <Input id="username" value={user?.username ?? ''} readOnly disabled />
          </FormRow>
          <FormRow>
            <Label htmlFor="display_name">Display name</Label>
            <Input id="display_name" {...editForm.register('display_name')} />
            <FieldError message={editForm.formState.errors.display_name?.message} />
          </FormRow>
          <FormRow>
            <Label htmlFor="role" required>
              Role
            </Label>
            <Select id="role" {...editForm.register('role')}>
              {USER_ROLES.map((r) => (
                <option key={r} value={r}>
                  {humanize(r)}
                </option>
              ))}
            </Select>
            <FieldError message={editForm.formState.errors.role?.message} />
          </FormRow>
          <FormRow>
            <Label htmlFor="password">New password</Label>
            <Input
              id="password"
              type="password"
              autoComplete="new-password"
              placeholder="Leave blank to keep current"
              {...editForm.register('password')}
            />
            <FieldError message={editForm.formState.errors.password?.message} />
          </FormRow>
          <label className="flex items-center gap-2 text-sm text-foreground">
            <Checkbox {...editForm.register('is_active')} />
            Active (can sign in)
          </label>
        </form>
      ) : (
        <form
          id="user-form"
          onSubmit={createForm.handleSubmit(onCreate)}
          noValidate
        >
          <FormRow>
            <Label htmlFor="email" required>
              Email
            </Label>
            <Input id="email" type="email" {...createForm.register('email')} />
            <FieldError message={createForm.formState.errors.email?.message} />
          </FormRow>
          <FormRow>
            <Label htmlFor="username" required>
              Username
            </Label>
            <Input id="username" {...createForm.register('username')} />
            <FieldError message={createForm.formState.errors.username?.message} />
          </FormRow>
          <FormRow>
            <Label htmlFor="display_name">Display name</Label>
            <Input id="display_name" {...createForm.register('display_name')} />
            <FieldError message={createForm.formState.errors.display_name?.message} />
          </FormRow>
          <FormRow>
            <Label htmlFor="role" required>
              Role
            </Label>
            <Select id="role" {...createForm.register('role')}>
              {USER_ROLES.map((r) => (
                <option key={r} value={r}>
                  {humanize(r)}
                </option>
              ))}
            </Select>
            <FieldError message={createForm.formState.errors.role?.message} />
          </FormRow>
          <FormRow>
            <Label htmlFor="password" required>
              Password
            </Label>
            <Input
              id="password"
              type="password"
              autoComplete="new-password"
              {...createForm.register('password')}
            />
            <FieldError message={createForm.formState.errors.password?.message} />
          </FormRow>
        </form>
      )}
    </Modal>
  )
}
