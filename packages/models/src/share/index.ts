import { z } from 'zod'
import { Day, Email, Time } from '../core'

export const Share = z.object({
  id: z.uuid(),
  author: z.object({
    email: Email,
    name: z.string(),
  }),
  week: Day,
  created: Time,
  read: Time.nullable(),
  content: z.string().optional(),
})
export type Share = z.infer<typeof Share>
