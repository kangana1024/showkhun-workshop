import { useForm, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Modal } from '../../components/ui/Modal'
import { Button } from '../../components/ui/Button'
import {
  FormRow,
  Label,
  Input,
  Select,
  Textarea,
  FieldError,
} from '../../components/ui/Field'
import {
  ALERT_OPERATORS,
  ALERT_RULE_TYPES,
  ALERT_SEVERITIES,
  type AlertOperator,
  type AlertRule,
  type AlertRuleType,
  type AlertSeverity,
  type CreateAlertRuleRequest,
} from '../../api/types'
import { humanize } from '../../lib/format'
import { useCreateAlertRule, useUpdateAlertRule } from './queries'
import {
  alertRuleFormSchema,
  type AlertRuleFormValues,
} from './schema'

interface AlertRuleFormProps {
  open: boolean
  onClose: () => void
  rule?: AlertRule
}

function defaults(rule?: AlertRule): AlertRuleFormValues {
  const c = rule?.condition
  return {
    name: rule?.name ?? '',
    description: rule?.description ?? '',
    type: rule?.type ?? 'threshold',
    severity: rule?.severity ?? 'warning',
    device_id: rule?.device_id ?? '',
    cooldown_seconds: rule?.cooldown_seconds ?? 0,
    metric: c?.metric ?? '',
    operator: c?.operator ?? '',
    value: c?.value ?? 0,
    offline_after_seconds: c?.offline_after_seconds ?? 0,
    zscore_threshold: c?.zscore_threshold ?? 0,
  }
}

/** Builds the condition payload carrying only the fields relevant to `type`. */
function buildCondition(
  values: AlertRuleFormValues,
): CreateAlertRuleRequest['condition'] {
  switch (values.type as AlertRuleType) {
    case 'threshold':
      return {
        metric: values.metric,
        operator: values.operator as AlertOperator,
        value: values.value,
      }
    case 'offline':
      return { offline_after_seconds: values.offline_after_seconds }
    case 'anomaly':
      return {
        metric: values.metric,
        zscore_threshold: values.zscore_threshold,
      }
    default:
      return {}
  }
}

export function AlertRuleForm({ open, onClose, rule }: AlertRuleFormProps) {
  const isEdit = Boolean(rule)
  const create = useCreateAlertRule()
  const update = useUpdateAlertRule()

  const {
    register,
    handleSubmit,
    reset,
    control,
    formState: { errors, isSubmitting },
  } = useForm<AlertRuleFormValues>({
    resolver: zodResolver(alertRuleFormSchema),
    values: defaults(rule),
  })

  const type = useWatch({ control, name: 'type' }) as AlertRuleType

  async function onSubmit(values: AlertRuleFormValues) {
    const condition = buildCondition(values)
    try {
      if (isEdit && rule) {
        await update.mutateAsync({
          id: rule.id,
          body: {
            name: values.name,
            description: values.description || undefined,
            type: values.type as AlertRuleType,
            severity: values.severity as AlertSeverity,
            device_id: values.device_id || '',
            cooldown_seconds: values.cooldown_seconds,
            condition,
          },
        })
      } else {
        await create.mutateAsync({
          name: values.name,
          description: values.description || undefined,
          type: values.type as AlertRuleType,
          severity: values.severity as AlertSeverity,
          device_id: values.device_id || undefined,
          cooldown_seconds: values.cooldown_seconds,
          condition,
        })
      }
      reset()
      onClose()
    } catch {
      // Errors surface via the mutation hooks' toasts.
    }
  }

  return (
    <Modal
      open={open}
      onClose={() => {
        reset()
        onClose()
      }}
      title={isEdit ? 'Edit alert rule' : 'New alert rule'}
      description="Rules are evaluated against every incoming reading."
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
          <Button type="submit" form="rule-form" disabled={isSubmitting}>
            {isEdit ? 'Save changes' : 'Create rule'}
          </Button>
        </>
      }
    >
      <form id="rule-form" onSubmit={handleSubmit(onSubmit)} noValidate>
        <FormRow>
          <Label htmlFor="name" required>
            Name
          </Label>
          <Input
            id="name"
            placeholder="High temperature"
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
              {ALERT_RULE_TYPES.map((t) => (
                <option key={t} value={t}>
                  {humanize(t)}
                </option>
              ))}
            </Select>
          </FormRow>

          <FormRow>
            <Label htmlFor="severity" required>
              Severity
            </Label>
            <Select id="severity" {...register('severity')}>
              {ALERT_SEVERITIES.map((s) => (
                <option key={s} value={s}>
                  {humanize(s)}
                </option>
              ))}
            </Select>
          </FormRow>
        </div>

        {/* Threshold + anomaly share the metric input. */}
        {(type === 'threshold' || type === 'anomaly') && (
          <FormRow>
            <Label htmlFor="metric" required>
              Metric
            </Label>
            <Input
              id="metric"
              placeholder="temperature"
              aria-invalid={Boolean(errors.metric)}
              {...register('metric')}
            />
            <FieldError message={errors.metric?.message} />
          </FormRow>
        )}

        {type === 'threshold' && (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <FormRow>
              <Label htmlFor="operator" required>
                Operator
              </Label>
              <Select id="operator" {...register('operator')}>
                <option value="">Select…</option>
                {ALERT_OPERATORS.map((o) => (
                  <option key={o} value={o}>
                    {o}
                  </option>
                ))}
              </Select>
              <FieldError message={errors.operator?.message} />
            </FormRow>
            <FormRow>
              <Label htmlFor="value" required>
                Value
              </Label>
              <Input
                id="value"
                type="number"
                step="any"
                aria-invalid={Boolean(errors.value)}
                {...register('value', { valueAsNumber: true })}
              />
              <FieldError message={errors.value?.message} />
            </FormRow>
          </div>
        )}

        {type === 'offline' && (
          <FormRow>
            <Label htmlFor="offline_after_seconds" required>
              Offline after (seconds)
            </Label>
            <Input
              id="offline_after_seconds"
              type="number"
              min={1}
              aria-invalid={Boolean(errors.offline_after_seconds)}
              {...register('offline_after_seconds', { valueAsNumber: true })}
            />
            <FieldError message={errors.offline_after_seconds?.message} />
          </FormRow>
        )}

        {type === 'anomaly' && (
          <FormRow>
            <Label htmlFor="zscore_threshold" required>
              Z-score threshold
            </Label>
            <Input
              id="zscore_threshold"
              type="number"
              step="any"
              min={0}
              aria-invalid={Boolean(errors.zscore_threshold)}
              {...register('zscore_threshold', { valueAsNumber: true })}
            />
            <FieldError message={errors.zscore_threshold?.message} />
          </FormRow>
        )}

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormRow>
            <Label htmlFor="device_id">Device scope</Label>
            <Input
              id="device_id"
              placeholder="device id, or blank for all"
              aria-invalid={Boolean(errors.device_id)}
              {...register('device_id')}
            />
            <FieldError message={errors.device_id?.message} />
          </FormRow>
          <FormRow>
            <Label htmlFor="cooldown_seconds">Cooldown (seconds)</Label>
            <Input
              id="cooldown_seconds"
              type="number"
              min={0}
              aria-invalid={Boolean(errors.cooldown_seconds)}
              {...register('cooldown_seconds', { valueAsNumber: true })}
            />
            <FieldError message={errors.cooldown_seconds?.message} />
          </FormRow>
        </div>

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

        {isEdit ? (
          <p className="text-xs text-muted">
            Enable/disable a rule from the list’s actions.
          </p>
        ) : null}
      </form>
    </Modal>
  )
}
