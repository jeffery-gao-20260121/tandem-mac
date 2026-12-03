export const midnight = (date: string) => new Date(`${date}T00:00:00`)

export const today = (moment: string) => new Date(moment).toDateString() === new Date().toDateString()

export const day = (zone: string) => new Intl.DateTimeFormat('en-CA', { timeZone: zone }).format(new Date())

export const shift = (date: string, days: number) => {
  const moment = midnight(date)
  moment.setDate(moment.getDate() + days)
  return moment
}

export const elapsed = (moment: string) => Math.floor((Date.now() - new Date(moment).getTime()) / 86_400_000)

export const recent = (moment: string) => Date.now() - new Date(moment).getTime() < 72 * 3_600_000
