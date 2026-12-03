import type { Bar, Series } from '@tandem/components'
import type { Model } from '@tandem/models/api'
import type { MaybeRefOrGetter } from 'vue'
import { muted, palette } from '@tandem/components'
import { compact } from '@tandem/i18n'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'

const total = (values: number[]) => values.reduce((sum, value) => sum + value, 0)

export function useModels(models: MaybeRefOrGetter<Model[] | undefined>) {
  const { t } = useI18n()

  const order = computed(() => [...(toValue(models) ?? [])].sort((a, b) => total(b.series) - total(a.series) || a.model.localeCompare(b.model)))
  const named = computed(() => (order.value.length > palette.length ? order.value.slice(0, palette.length - 1) : order.value))
  const color = (model: string) => palette[named.value.findIndex((item) => item.model === model)] ?? muted

  const mix = computed<Series[]>(() => {
    const rest = order.value.slice(named.value.length)
    const weeks = order.value[0]?.series.length ?? 0
    return [
      ...named.value.map((model, index) => ({ key: `model${index}`, label: model.model, color: color(model.model), mark: 'area' as const, values: model.series })),
      ...(rest.length ? [{ key: 'other', label: t('ui.other'), color: muted, mark: 'area' as const, values: Array.from({ length: weeks }, (_, week) => total(rest.map((model) => model.series[week] ?? 0))) }] : []),
    ]
  })

  const costs = computed<Bar[]>(() =>
    (toValue(models) ?? [])
      .filter((model) => model.tokens > 0)
      .sort((a, b) => (b.cost ?? -1) - (a.cost ?? -1))
      .map((model) => ({
        label: model.model,
        value: model.cost,
        color: color(model.model),
        detail: model.cost === null ? t('ui.unpriced') : t('count.tokens', { n: compact(model.tokens) }, model.tokens),
      })),
  )

  return { mix, costs }
}
