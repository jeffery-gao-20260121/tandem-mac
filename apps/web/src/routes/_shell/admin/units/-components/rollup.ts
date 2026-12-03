import type { Activity } from '@tandem/models/api'
import { within } from '@tandem/common'

const week = 7

const turns = (person: Activity) => person.series.slice(-week).reduce<number>((sum, value) => sum + (value ?? 0), 0)

export function rollup(activity: Activity[], path: string | null) {
  const group = activity.filter((person) => path === null || (person.unit !== null && within(person.unit, path)))
  const members = group.filter((person) => person.status === 'active')
  const seats = members.filter((person) => person.account !== 'none')
  const days = Math.max(0, ...group.map((person) => person.series.length))
  return {
    names: members.map((person) => person.name),
    direct: members.filter((person) => person.unit === path).length,
    users: group.filter((person) => turns(person) > 0).length,
    rate: seats.length ? seats.filter((person) => turns(person) > 0).length / seats.length : null,
    series: Array.from({ length: days }, (_, index) => {
      const values = group.map((person) => person.series[index]).filter((value) => typeof value === 'number')
      return values.length ? values.reduce((sum, value) => sum + value, 0) : null
    }),
  }
}

export type Rollup = ReturnType<typeof rollup>
