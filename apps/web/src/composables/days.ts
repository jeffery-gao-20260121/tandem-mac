import type { Span } from '@tandem/models/api'
import type { MaybeRefOrGetter } from 'vue'
import { midnight, shift } from '@tandem/common'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'

export function useDays(source: MaybeRefOrGetter<Span | undefined>) {
  const { d } = useI18n()
  return computed(() => {
    const span = toValue(source)
    if (!span) return []
    const days = Math.round((midnight(span.to).getTime() - midnight(span.from).getTime()) / 86_400_000) + 1
    return Array.from({ length: days }, (_, index) => `${d(shift(span.from, index), 'day')} ${d(shift(span.from, index), 'weekday')}`)
  })
}
