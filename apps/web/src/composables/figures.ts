import type { Change, Series, Trend } from '@tandem/components'
import type { Format } from '@tandem/composables'
import type { Figure, Span } from '@tandem/models/api'
import type { MaybeRefOrGetter } from 'vue'
import { day, midnight } from '@tandem/common'
import { ends, palette } from '@tandem/components'
import { useFormats } from '@tandem/composables'
import { computed, toValue } from 'vue'
import { useCompare } from './compare'
import { useI18n } from 'vue-i18n'

type Name = Figure['name']

const kinds: Record<Name, { format: Format; rate?: true; count?: true; polarity: -1 | 0 | 1 }> = {
  turns: { format: 'integer', count: true, polarity: 1 },
  active_days: { format: 'integer', count: true, polarity: 1 },
  sessions: { format: 'integer', count: true, polarity: 1 },
  tokens: { format: 'tokens', polarity: 0 },
  cost: { format: 'currency', polarity: 0 },
  turns_per_session: { format: 'decimal', polarity: 0 },
  cache_hit_rate: { format: 'ratio', rate: true, polarity: 1 },
  tool_success_rate: { format: 'ratio', rate: true, polarity: 1 },
  interruption_rate: { format: 'ratio', rate: true, polarity: -1 },
  subagents: { format: 'integer', count: true, polarity: 0 },
  input: { format: 'tokens', polarity: 0 },
  output: { format: 'tokens', polarity: 0 },
  cache_read: { format: 'tokens', polarity: 0 },
  cache_write: { format: 'tokens', polarity: 0 },
  users: { format: 'integer', count: true, polarity: 1 },
  new_users: { format: 'integer', count: true, polarity: 1 },
  active_rate: { format: 'ratio', rate: true, polarity: 1 },
  coverage: { format: 'ratio', rate: true, polarity: 1 },
  active_days_per_user: { format: 'decimal', polarity: 1 },
  cost_per_user: { format: 'currency', polarity: 0 },
}

const ticks: Partial<Record<Format, Format>> = { currency: 'dollars', ratio: 'percent' }

export interface Source {
  figures: Figure[]
  weeks: string[]
  range: Span
  timezone: string
}

export function useFigures(source: MaybeRefOrGetter<Source | undefined>) {
  const { t, n, d } = useI18n()
  const formats = useFormats()
  const compare = useCompare()

  const weeks = computed(() => toValue(source)?.weeks ?? [])
  const labels = computed(() => weeks.value.map((week) => d(midnight(week), 'week')))
  const titles = computed(() => weeks.value.map((week) => t('ui.week', { date: d(midnight(week), 'day') })))
  const partial = computed(() => {
    const value = toValue(source)
    return !!value && value.range.to >= day(value.timezone)
  })

  const format = (name: Name) => formats[kinds[name].format]
  const tick = (name: Name) => formats[ticks[kinds[name].format] ?? kinds[name].format]
  const label = (name: Name) => t(`figure.${name}.label`)
  const hint = (name: Name) => t(`figure.${name}.hint`)

  function change(figure: Figure): Change | undefined {
    const { value, previous } = figure
    const kind = kinds[figure.name]
    if (value === null || previous === null) return undefined
    if (!kind.rate) return compare(value, previous, { format: formats[kind.format], polarity: kind.polarity, count: kind.count })
    const step = Math.round((value - previous) * 1000)
    return {
      text: t('ui.points', { n: n(step / 10, 'points') }),
      direction: step > 0 ? 'up' : step < 0 ? 'down' : 'flat',
      tone: !step || !kind.polarity ? 'neutral' : step * kind.polarity > 0 ? 'good' : 'bad',
    }
  }

  const series = (name: Name, values: Array<number | null>, color = palette[0], mark: Series['mark'] = 'line'): Series => ({ key: name, label: label(name), color, mark, values })

  const trend = (figure: Figure): Trend => ({ series: series(figure.name, figure.series), titles: titles.value, format: format(figure.name), partial: partial.value, labels: ends(labels.value) })

  const tiles = computed(() =>
    Object.fromEntries(
      (toValue(source)?.figures ?? []).map((figure) => [
        figure.name,
        {
          label: label(figure.name),
          hint: hint(figure.name),
          value: format(figure.name)(figure.value),
          change: change(figure),
          detail: figure.previous === null ? undefined : t('ui.previous', { value: format(figure.name)(figure.previous) }),
          ...(kinds[figure.name].rate ? { ratio: figure.value } : { trend: trend(figure) }),
        },
      ]),
    ) as Partial<Record<Name, { label: string; hint: string; value: string; change?: Change; detail?: string; trend?: Trend; ratio?: number | null }>>,
  )

  const figure = (name: Name) => toValue(source)?.figures.find((item) => item.name === name)

  const alternate = <T extends { trend?: Trend }>(list: T[]) =>
    list.map((tile, index) => (tile.trend ? { ...tile, trend: { ...tile.trend, series: { ...tile.trend.series, color: palette[index % palette.length] ?? palette[0], mark: index % 2 ? ('bar' as const) : ('line' as const) } } } : tile))

  return { tiles, figure, labels, titles, partial, format, tick, label, hint, change, series, trend, alternate }
}
