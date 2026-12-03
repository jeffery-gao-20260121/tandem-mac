import { compact } from '@tandem/i18n'
import { useI18n } from 'vue-i18n'

export type Format = keyof ReturnType<typeof useFormats>

export function useFormats() {
  const { n } = useI18n()
  const guard = (format: (value: number) => string) => (value: number | null | undefined) => (value === null || value === undefined ? '—' : format(value))
  return {
    integer: guard((value) => n(value, 'integer')),
    decimal: guard((value) => n(value, 'decimal')),
    ratio: guard((value) => n(value, 'ratio')),
    percent: guard((value) => n(value, 'percent')),
    currency: guard((value) => n(value, 'currency')),
    dollars: guard((value) => n(value, 'dollars')),
    tokens: guard(compact),
    duration: guard((value) => (value < 1000 ? n(value, 'millisecond') : n(value / 1000, 'second'))),
  }
}
