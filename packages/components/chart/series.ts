export interface Series {
  key: string
  label: string
  color: string
  mark: 'bar' | 'line' | 'area'
  values: Array<number | null>
}

export interface Bar {
  label: string
  value: number | null
  detail?: string
  color?: string
}

export interface Trend {
  series: Series
  titles: string[]
  format: (value: number) => string
  partial?: boolean
}

export interface Change {
  text: string
  direction: 'up' | 'down' | 'flat'
  tone: 'good' | 'bad' | 'neutral'
}

export const palette = [1, 2, 3, 4, 5, 6].map((slot) => `var(--chart-${slot})`)

export const ramp = [1, 2, 3, 4, 5].map((step) => `var(--ramp-${step})`)

export const muted = 'var(--chart-muted)'
