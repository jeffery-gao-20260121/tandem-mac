import { z } from 'zod'
import { Account, Count, Day, Email, Path, Ratio, Status, Time, Usage } from '../core'

export const Metric = z.object({
  value: z.number().nullable(),
  previous: z.number().nullable(),
})
export type Metric = z.infer<typeof Metric>

export const Overview = z.object({
  week: Day,
  users: Metric,
  rate: Metric,
  idle: Metric,
  turns: Metric,
  cost: Metric,
  plugins: z.record(Status, Count),
})
export type Overview = z.infer<typeof Overview>

export const Member = z.object({
  email: Email,
  name: z.string(),
  namespace: Path,
  account: Account,
  usage: Usage,
  skills: z.array(z.string()).max(3),
  connectors: z.array(z.string()).max(3),
  last: Time.nullable(),
  status: Status,
})
export type Member = z.infer<typeof Member>

export const Rollup = z.object({
  namespace: Path,
  name: z.string(),
  children: Count,
  headcount: Count,
  users: Count,
  rate: Ratio,
  usage: Usage,
  skill: z.string().nullable(),
})
export type Rollup = z.infer<typeof Rollup>

export const Cohort = z.enum(['heavy', 'low', 'idle'])
export type Cohort = z.infer<typeof Cohort>

export const Entry = z.object({
  email: Email,
  name: z.string(),
  namespace: Path,
  turns: Count,
  last: Time.nullable(),
  installed: z.boolean(),
})
export type Entry = z.infer<typeof Entry>

export const View = z.enum(['people', 'breakdown', 'heavy', 'low', 'idle'])
export type View = z.infer<typeof View>

export const Export = z.object({
  filename: z.string(),
  csv: z.string(),
})
export type Export = z.infer<typeof Export>
