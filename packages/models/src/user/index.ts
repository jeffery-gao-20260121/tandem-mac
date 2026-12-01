import { z } from 'zod'
import { Grant } from '../admin'
import { Email, Path } from '../core'

export const User = z.object({
  email: Email,
  name: z.string(),
  namespace: Path,
  timezone: z.string(),
  grants: z.array(Grant),
  inbox: z.boolean(),
})
export type User = z.infer<typeof User>
