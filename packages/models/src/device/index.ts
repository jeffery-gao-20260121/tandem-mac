import { z } from 'zod'
import { Email, Status, Time } from '../core'

export const Device = z.object({
  id: z.uuid(),
  email: Email,
  name: z.string(),
  hint: z.string().length(4),
  created: Time,
  seen: Time.nullable(),
  ip: z.string().nullable(),
  plugin: z.string().nullable(),
  client: z.string().nullable(),
  status: Status,
})
export type Device = z.infer<typeof Device>

export const Code = z.object({
  code: z.string().regex(/^[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}$/),
  command: z.string(),
  expires: Time,
  checksum: z.string().regex(/^[0-9a-f]{64}$/),
})
export type Code = z.infer<typeof Code>

export const Resolution = z.enum(['pending', 'done', 'rejected'])
export type Resolution = z.infer<typeof Resolution>

export const Deletion = z.object({
  id: z.uuid(),
  email: Email,
  name: z.string(),
  status: Resolution,
  requested: Time,
  handled: Time.nullable(),
  handler: Email.nullable(),
  note: z.string().nullable(),
})
export type Deletion = z.infer<typeof Deletion>

export const Plugin = z.object({
  upload: z.boolean(),
  deletion: Deletion.nullable(),
})
export type Plugin = z.infer<typeof Plugin>
