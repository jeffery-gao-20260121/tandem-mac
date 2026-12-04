import type { Change } from '@tandem/components'
import { useI18n } from 'vue-i18n'

export interface Comparison {
  format: (value: number) => string
  polarity: -1 | 0 | 1
  count?: boolean
}

export function useCompare() {
  const { t, n } = useI18n()

  return (value: number, previous: number, { format, polarity, count = false }: Comparison): Change | undefined => {
    if (!previous) return value ? { text: t('ui.new'), direction: 'up', tone: 'neutral' } : undefined
    const delta = value - previous
    const relative = value / previous - 1
    const step = Math.round(relative * 1000)
    const direction = step > 0 ? 'up' : step < 0 ? 'down' : 'flat'
    const tone = !step || !polarity ? 'neutral' : step * polarity > 0 ? 'good' : 'bad'
    const thin = delta !== 0 && (value > previous * 4 || (count && previous < 5))
    return { text: thin ? `${delta < 0 ? '-' : '+'}${format(Math.abs(delta))}` : n(relative, 'delta'), direction, tone }
  }
}
