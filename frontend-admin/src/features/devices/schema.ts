import { z } from 'zod'
import { DEVICE_STATUSES, DEVICE_TYPES } from '../../api/types'

// Mirrors backend validation (model.CreateDeviceRequest / UpdateDeviceRequest in
// backend/internal/model/device_request.go). Keeping these in lockstep means the
// client rejects the same input the server would, so users get fast feedback and
// the backend stays the source of truth.

// device_id: required, min=3, max=128, alphanumdash ([A-Za-z0-9_-]).
const deviceIdField = z
  .string()
  .min(3, 'must be at least 3 characters')
  .max(128, 'must be at most 128 characters')
  .regex(
    /^[A-Za-z0-9_-]+$/,
    'may contain only letters, digits, hyphens and underscores',
  )

const nameField = z
  .string()
  .min(1, 'is required')
  .max(200, 'must be at most 200 characters')

const descriptionField = z
  .string()
  .max(1000, 'must be at most 1000 characters')

// group_id: omitempty, len=24, hexadecimal (a Mongo ObjectID).
const groupIdField = z
  .string()
  .regex(/^[0-9a-fA-F]{24}$/, 'must be a 24-character hex id')

// A single tag: min=1, max=64.
const tagField = z
  .string()
  .min(1, 'tag must not be empty')
  .max(64, 'tag must be at most 64 characters')

export const deviceTypeSchema = z.enum(
  DEVICE_TYPES as [string, ...string[]],
)
export const deviceStatusSchema = z.enum(
  DEVICE_STATUSES as [string, ...string[]],
)

// The form models tags as a comma-separated string for ergonomics; it is parsed
// into an array on submit.
export const deviceFormSchema = z.object({
  device_id: deviceIdField,
  name: nameField,
  description: descriptionField.or(z.literal('')),
  type: deviceTypeSchema,
  status: deviceStatusSchema,
  group_id: groupIdField.or(z.literal('')),
  tags: z.string(),
  enabled: z.boolean(),
})

export type DeviceFormValues = z.infer<typeof deviceFormSchema>

/** Splits a comma-separated tag string into a validated, trimmed array. */
export function parseTags(raw: string): string[] {
  return raw
    .split(',')
    .map((t) => t.trim())
    .filter((t) => t.length > 0)
}

/** Validates each parsed tag against the backend's per-tag rules. Returns an
 * error message or null. */
export function validateTags(raw: string): string | null {
  for (const tag of parseTags(raw)) {
    const result = tagField.safeParse(tag)
    if (!result.success) {
      return result.error.issues[0]?.message ?? 'invalid tag'
    }
  }
  return null
}
