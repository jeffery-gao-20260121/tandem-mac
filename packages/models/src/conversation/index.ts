import { z } from 'zod'
import { Count, Email, Time } from '../core'

export const State = z.enum(['done', 'interrupted', 'failed'])
export type State = z.infer<typeof State>

export const Call = z.object({
  tool: z.string(),
  input: z.string(),
  ok: z.boolean(),
})
export type Call = z.infer<typeof Call>

export const Turn = z.object({
  turn: Count,
  started: Time,
  ended: Time,
  state: State,
  prompt: z.string(),
  answer: z.string(),
  calls: z.array(Call),
})
export type Turn = z.infer<typeof Turn>

export const Conversation = z.object({
  session: z.string(),
  project: z.string().nullable(),
  started: Time,
  ended: Time,
  turns: Count,
  tokens: Count,
})
export type Conversation = z.infer<typeof Conversation>

export const Transcript = z.object({
  email: Email,
  name: z.string(),
  session: z.string(),
  project: z.string().nullable(),
  turns: z.array(Turn),
})
export type Transcript = z.infer<typeof Transcript>
