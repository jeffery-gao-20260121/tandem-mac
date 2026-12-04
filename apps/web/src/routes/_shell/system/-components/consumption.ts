import type { Change } from '@tandem/components'
import type { Consumption, GetSystemOverviewParams } from '@tandem/models/api'
import { useFormats } from '@tandem/composables'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCompare } from '../../../../composables'

export type Days = NonNullable<GetSystemOverviewParams['days']>
export type Measure = keyof Consumption

const periods: Record<Days, 'week' | 'month' | 'quarter'> = { 7: 'week', 30: 'month', 90: 'quarter' }

export function useConsumption() {
  const { t } = useI18n()
  const formats = useFormats()
  const compare = useCompare()

  const kinds: Record<Measure, { format: (value: number) => string; tick: (value: number) => string; polarity: -1 | 0 | 1; count: boolean }> = {
    turns: { format: formats.integer, tick: formats.integer, polarity: 1, count: true },
    tokens: { format: formats.tokens, tick: formats.tokens, polarity: 0, count: false },
    cost: { format: formats.currency, tick: formats.dollars, polarity: 0, count: false },
    users: { format: formats.integer, tick: formats.integer, polarity: 1, count: true },
  }
  const label = (measure: Measure) => (measure === 'users' ? t('platform.users.label') : t(`figure.${measure}.label`))
  const hint = (measure: Measure) => (measure === 'users' ? t('platform.users.hint') : t(`figure.${measure}.hint`))
  const period = (days: Days) => t(`period.${periods[days]}`)
  const choices = computed(() => (Object.keys(periods) as `${Days}`[]).map((value) => ({ value, label: period(Number(value) as Days) })))

  const change = (measure: Measure, usage: Consumption, previous: Consumption): Change | undefined => compare(usage[measure], previous[measure], kinds[measure])

  return { kinds, label, hint, period, choices, change }
}
