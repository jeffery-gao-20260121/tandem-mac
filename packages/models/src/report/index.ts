import { z } from 'zod'
import { Count, Day, Email, Item, Money, page, Path, Range, Status, Time, Tool, Usage } from '../core'

export const Summary = z.object({
  range: Range,
  from: Day,
  to: Day,
  current: Usage,
  previous: Usage,
})
export type Summary = z.infer<typeof Summary>

export const Point = z.object({
  week: Day,
  users: Count.optional(),
  sessions: Count,
  turns: Count,
  tokens: Count,
  cost: Money,
})
export type Point = z.infer<typeof Point>

export const Trend = z.array(Point)

export const Daily = z.object({
  day: Day,
  turns: Count,
})
export type Daily = z.infer<typeof Daily>

export const Ranking = z.array(Item)

export const Tops = z.object({
  skills: Ranking,
  connectors: Ranking,
  projects: Ranking,
})
export type Tops = z.infer<typeof Tops>

export const Activity = z.object({
  tool: Tool,
  calls: Count,
  failures: Count,
})
export type Activity = z.infer<typeof Activity>

export const Session = z.object({
  id: z.string(),
  project: z.string().nullable(),
  started: Time,
  turns: Count,
  tokens: Count,
  cost: Money,
})
export type Session = z.infer<typeof Session>

export const Sessions = page(Session)
export type Sessions = z.infer<typeof Sessions>

export const Report = z.object({
  member: z.object({
    email: Email,
    name: z.string(),
    namespace: Path,
    status: Status,
  }),
  summary: Summary,
  calendar: z.array(Daily),
  tops: Tops,
  models: Ranking,
  clients: Ranking,
  activity: z.array(Activity),
  sessions: z.array(Session),
})
export type Report = z.infer<typeof Report>
