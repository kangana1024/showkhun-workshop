import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Modal } from '../../components/ui/Modal'
import { Button } from '../../components/ui/Button'
import {
  FormRow,
  Label,
  Input,
  Select,
  Textarea,
  Checkbox,
  FieldError,
} from '../../components/ui/Field'
import {
  DEVICE_STATUSES,
  DEVICE_TYPES,
  type Device,
  type DeviceStatus,
  type DeviceType,
} from '../../api/types'
import { humanize } from '../../lib/format'
import { useCreateDevice, useUpdateDevice } from './queries'
import {
  deviceFormSchema,
  parseTags,
  validateTags,
  type DeviceFormValues,
} from './schema'

interface DeviceFormProps {
  open: boolean
  onClose: () => void
  /** When provided the form edits this device; otherwise it creates a new one. */
  device?: Device
}

function defaults(device?: Device): DeviceFormValues {
  return {
    device_id: device?.device_id ?? '',
    name: device?.name ?? '',
    description: device?.description ?? '',
    type: device?.type ?? 'temperature_humidity',
    status: device?.status ?? 'offline',
    group_id: device?.group_id ?? '',
    tags: device?.tags?.join(', ') ?? '',
    enabled: device?.enabled ?? true,
  }
}

export function DeviceForm({ open, onClose, device }: DeviceFormProps) {
  const isEdit = Boolean(device)
  const create = useCreateDevice()
  const update = useUpdateDevice()

  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<DeviceFormValues>({
    resolver: zodResolver(deviceFormSchema),
    values: defaults(device),
  })

  async function onSubmit(values: DeviceFormValues) {
    // Per-tag validation (the schema only types tags as a string).
    const tagError = validateTags(values.tags)
    if (tagError) {
      setError('tags', { message: tagError })
      return
    }
    const tags = parseTags(values.tags)

    try {
      if (isEdit && device) {
        await update.mutateAsync({
          id: device.id,
          body: {
            name: values.name,
            description: values.description || undefined,
            type: values.type as DeviceType,
            status: values.status as DeviceStatus,
            group_id: values.group_id || '',
            tags,
            enabled: values.enabled,
          },
        })
      } else {
        await create.mutateAsync({
          device_id: values.device_id,
          name: values.name,
          description: values.description || undefined,
          type: values.type as DeviceType,
          group_id: values.group_id || undefined,
          tags: tags.length > 0 ? tags : undefined,
          enabled: values.enabled,
        })
      }
      reset()
      onClose()
    } catch {
      // The mutation hooks already surface the error via a toast.
    }
  }

  return (
    <Modal
      open={open}
      onClose={() => {
        reset()
        onClose()
      }}
      title={isEdit ? 'Edit device' : 'New device'}
      description={
        isEdit
          ? `Update ${device?.device_id}`
          : 'Register a device in the platform registry.'
      }
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => {
              reset()
              onClose()
            }}
          >
            Cancel
          </Button>
          <Button
            type="submit"
            form="device-form"
            disabled={isSubmitting}
          >
            {isEdit ? 'Save changes' : 'Create device'}
          </Button>
        </>
      }
    >
      <form id="device-form" onSubmit={handleSubmit(onSubmit)} noValidate>
        <FormRow>
          <Label htmlFor="device_id" required>
            Device ID
          </Label>
          <Input
            id="device_id"
            placeholder="sensor-temp-001"
            disabled={isEdit}
            aria-invalid={Boolean(errors.device_id)}
            {...register('device_id')}
          />
          <FieldError message={errors.device_id?.message} />
          {isEdit ? (
            <p className="mt-1 text-xs text-muted">
              The device ID is immutable after creation.
            </p>
          ) : null}
        </FormRow>

        <FormRow>
          <Label htmlFor="name" required>
            Name
          </Label>
          <Input
            id="name"
            placeholder="Temperature sensor"
            aria-invalid={Boolean(errors.name)}
            {...register('name')}
          />
          <FieldError message={errors.name?.message} />
        </FormRow>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormRow>
            <Label htmlFor="type" required>
              Type
            </Label>
            <Select id="type" {...register('type')}>
              {DEVICE_TYPES.map((t) => (
                <option key={t} value={t}>
                  {humanize(t)}
                </option>
              ))}
            </Select>
            <FieldError message={errors.type?.message} />
          </FormRow>

          <FormRow>
            <Label htmlFor="status">Status</Label>
            <Select id="status" disabled={!isEdit} {...register('status')}>
              {DEVICE_STATUSES.map((s) => (
                <option key={s} value={s}>
                  {humanize(s)}
                </option>
              ))}
            </Select>
            {!isEdit ? (
              <p className="mt-1 text-xs text-muted">
                New devices start offline.
              </p>
            ) : null}
          </FormRow>
        </div>

        <FormRow>
          <Label htmlFor="group_id">Group ID</Label>
          <Input
            id="group_id"
            placeholder="24-character hex id (optional)"
            aria-invalid={Boolean(errors.group_id)}
            {...register('group_id')}
          />
          <FieldError message={errors.group_id?.message} />
        </FormRow>

        <FormRow>
          <Label htmlFor="tags">Tags</Label>
          <Input
            id="tags"
            placeholder="critical, room-a (comma separated)"
            aria-invalid={Boolean(errors.tags)}
            {...register('tags')}
          />
          <FieldError message={errors.tags?.message} />
        </FormRow>

        <FormRow>
          <Label htmlFor="description">Description</Label>
          <Textarea
            id="description"
            placeholder="Optional notes"
            aria-invalid={Boolean(errors.description)}
            {...register('description')}
          />
          <FieldError message={errors.description?.message} />
        </FormRow>

        <label className="flex items-center gap-2 text-sm text-foreground">
          <Checkbox {...register('enabled')} />
          Enabled (accepts ingestion)
        </label>
      </form>
    </Modal>
  )
}
