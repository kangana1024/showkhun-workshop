import { z } from 'zod'
import {
  ALERT_OPERATORS,
  ALERT_RULE_TYPES,
  ALERT_SEVERITIES,
} from '../../api/types'

// Mirrors backend validation (model.CreateAlertRuleRequest +
// service.validateCondition in backend/internal/service/alert_rule.go). Struct
// tags cover the shape; the superRefine below reproduces the per-type semantic
// rules the backend applies after struct validation.

const metricField = z
  .string()
  .min(1, 'must be at least 1 character')
  .max(64, 'must be at most 64 characters')
  .regex(
    /^[A-Za-z0-9_-]+$/,
    'may contain only letters, digits, hyphens and underscores',
  )

// device_id scope: omitempty, min=3, max=128, alphanumdash.
const deviceIdField = z
  .string()
  .min(3, 'must be at least 3 characters')
  .max(128, 'must be at most 128 characters')
  .regex(
    /^[A-Za-z0-9_-]+$/,
    'may contain only letters, digits, hyphens and underscores',
  )

export const ruleTypeSchema = z.enum(
  ALERT_RULE_TYPES as [string, ...string[]],
)
export const severitySchema = z.enum(
  ALERT_SEVERITIES as [string, ...string[]],
)
export const operatorSchema = z.enum(
  ALERT_OPERATORS as [string, ...string[]],
)

export const alertRuleFormSchema = z
  .object({
    name: z
      .string()
      .min(1, 'is required')
      .max(200, 'must be at most 200 characters'),
    description: z
      .string()
      .max(1000, 'must be at most 1000 characters')
      .or(z.literal('')),
    type: ruleTypeSchema,
    severity: severitySchema,
    device_id: deviceIdField.or(z.literal('')),
    cooldown_seconds: z
      .number({ message: 'must be a number' })
      .int('must be a whole number')
      .min(0, 'must be at least 0')
      .max(86400, 'must be at most 86400'),
    // Condition fields. Only the ones relevant to `type` are required (enforced
    // in superRefine), but all are kept so switching type preserves input.
    metric: z.string().max(64).or(z.literal('')),
    operator: operatorSchema.or(z.literal('')),
    value: z.number({ message: 'must be a number' }),
    offline_after_seconds: z
      .number({ message: 'must be a number' })
      .int('must be a whole number')
      .min(0, 'must be at least 0')
      .max(604800, 'must be at most 604800'),
    zscore_threshold: z
      .number({ message: 'must be a number' })
      .min(0, 'must be at least 0')
      .max(100, 'must be at most 100'),
  })
  .superRefine((data, ctx) => {
    // threshold: requires metric + valid operator (backend validateCondition).
    if (data.type === 'threshold') {
      const m = metricField.safeParse(data.metric)
      if (!m.success) {
        ctx.addIssue({
          code: 'custom',
          path: ['metric'],
          message: 'threshold rules require a metric',
        })
      }
      if (data.operator === '') {
        ctx.addIssue({
          code: 'custom',
          path: ['operator'],
          message: 'threshold rules require an operator',
        })
      }
    }
    // offline: requires a positive offline_after_seconds.
    if (data.type === 'offline' && data.offline_after_seconds <= 0) {
      ctx.addIssue({
        code: 'custom',
        path: ['offline_after_seconds'],
        message: 'offline rules require a positive window',
      })
    }
    // anomaly: requires metric + positive zscore_threshold.
    if (data.type === 'anomaly') {
      const m = metricField.safeParse(data.metric)
      if (!m.success) {
        ctx.addIssue({
          code: 'custom',
          path: ['metric'],
          message: 'anomaly rules require a metric',
        })
      }
      if (data.zscore_threshold <= 0) {
        ctx.addIssue({
          code: 'custom',
          path: ['zscore_threshold'],
          message: 'anomaly rules require a positive z-score threshold',
        })
      }
    }
  })

export type AlertRuleFormValues = z.infer<typeof alertRuleFormSchema>
