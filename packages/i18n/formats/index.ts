const numbers = {
  integer: { maximumFractionDigits: 0 },
  decimal: { minimumFractionDigits: 1, maximumFractionDigits: 1 },
  currency: { style: 'currency', currency: 'USD', currencyDisplay: 'narrowSymbol' },
  price: { style: 'currency', currency: 'USD', currencyDisplay: 'narrowSymbol', maximumFractionDigits: 4 },
  dollars: { style: 'currency', currency: 'USD', currencyDisplay: 'narrowSymbol', notation: 'compact', maximumFractionDigits: 1 },
  percent: { style: 'percent', maximumFractionDigits: 0 },
  ratio: { style: 'percent', maximumFractionDigits: 1 },
  delta: { style: 'percent', maximumFractionDigits: 1, signDisplay: 'exceptZero' },
  points: { maximumFractionDigits: 1, signDisplay: 'exceptZero' },
  millisecond: { style: 'unit', unit: 'millisecond', maximumFractionDigits: 0 },
  second: { style: 'unit', unit: 'second', maximumFractionDigits: 1 },
  minute: { style: 'unit', unit: 'minute', maximumFractionDigits: 1 },
  hour: { style: 'unit', unit: 'hour', maximumFractionDigits: 1 },
} as const

const dates = {
  date: { year: 'numeric', month: 'short', day: 'numeric' },
  day: { month: 'short', day: 'numeric' },
  week: { month: 'numeric', day: 'numeric' },
  month: { month: 'short' },
  weekday: { weekday: 'short' },
  time: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false },
} as const

const abbreviation = new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 })

export const compact = (value: number) => abbreviation.format(value)

export const numberFormats = { 'zh-CN': numbers, 'en-US': numbers }

export const datetimeFormats = {
  'zh-CN': { ...dates, hour: { hour: '2-digit', minute: '2-digit', hour12: false }, clock: { hour: '2-digit', minute: '2-digit', hour12: false } },
  'en-US': { ...dates, hour: { hour: 'numeric' }, clock: { hour: 'numeric', minute: '2-digit' } },
} as const
