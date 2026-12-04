import type { MaybeRefOrGetter } from 'vue'
import { shift } from '@tandem/common'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'

export function useHours(source: MaybeRefOrGetter<{ hours: number[][]; weeks: string[] } | undefined>) {
  const { t, d, n } = useI18n()

  return computed(() => {
    const value = toValue(source)
    const monday = value?.weeks[0]
    const clock = (hour: number) => d(new Date(2000, 0, 1, hour), 'hour')
    const weekdays = Array.from({ length: 7 }, (_, index) => (monday ? d(shift(monday, index), 'weekday') : ''))
    const values = (value?.hours ?? []).flat()
    const titles = weekdays.flatMap((weekday) => Array.from({ length: 24 }, (_, hour) => `${weekday} ${clock(hour)}`))
    const peak = values.indexOf(Math.max(...values))
    const total = values.reduce((sum, value) => sum + value, 0)
    const office = (value?.hours ?? []).slice(0, 5).reduce((sum, row) => sum + row.slice(9, 18).reduce((part, count) => part + count, 0), 0)
    return {
      values,
      rows: 7,
      columns: 24,
      layout: 'row' as const,
      rowLabels: weekdays,
      columnLabels: Array.from({ length: 24 }, (_, hour) => (hour % 3 ? '' : clock(hour))),
      titles,
      label: t('figure.turns.label'),
      notes: total ? [t('ui.peak', { time: titles[peak] }), t('ui.office', { rate: n(office / total, 'percent') })] : [],
    }
  })
}
