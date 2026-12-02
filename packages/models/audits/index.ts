import { z } from 'zod'

export const Action = z.enum([
  'namespace',
  'import',
  'update',
  'grant',
  'issue',
  'revoke',
  'configure',
  'price',
  'recompute',
  'delete',
  'view',
  'export',
  'job',
])
export type Action = z.infer<typeof Action>
